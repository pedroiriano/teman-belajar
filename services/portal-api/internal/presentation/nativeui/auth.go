package nativeui

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	sessionCookieName = "tb_native_sid"
	oidcCookieName    = "tb_native_oidc"
	flashCookieName   = "tb_native_flash"
	maxSessions       = 4096
	sessionIdleTTL    = 8 * time.Hour
	oidcPendingTTL    = 10 * time.Minute
)

// AuthConfig configures optional Keycloak OIDC BFF authentication for Native UI (ADR-023 Phase 2 & 3).
type AuthConfig struct {
	PublicOrigin      string
	IssuerBrowserURL  string
	IssuerInternalURL string
	ClientID          string
	ClientSecret      string
	MoodleURL         string
	AdminMode         bool
}

func (c AuthConfig) sessionCookie() string {
	if c.AdminMode {
		return "tb_native_admin_sid"
	}
	return sessionCookieName
}

func (c AuthConfig) oidcCookie() string {
	if c.AdminMode {
		return "tb_native_admin_oidc"
	}
	return oidcCookieName
}

func (c AuthConfig) flashCookie() string {
	if c.AdminMode {
		return "tb_native_admin_flash"
	}
	return flashCookieName
}

func (c AuthConfig) Enabled() bool {
	return strings.TrimSpace(c.PublicOrigin) != "" &&
		strings.TrimSpace(c.IssuerBrowserURL) != "" &&
		strings.TrimSpace(c.IssuerInternalURL) != "" &&
		strings.TrimSpace(c.ClientID) != ""
}

func (c AuthConfig) SecureCookie() bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(c.PublicOrigin)), "https://")
}

type authSession struct {
	ID           string
	CSRFToken    string
	Subject      string
	Username     string
	Name         string
	Email        string
	Roles        []string
	AccessToken  string
	RefreshToken string
	IDToken      string
	ExpiresAt    time.Time
	UpdatedAt    time.Time
}

type userView struct {
	Authenticated bool
	Subject       string
	Username      string
	Name          string
	Initials      string
	Email         string
	Roles         []string
	IsAdminRole   bool
	UnreadCount   int
}

type oidcPending struct {
	State        string
	Nonce        string
	CodeVerifier string
	Next         string
	ExpiresAt    time.Time
}

type sessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*authSession
	pending  map[string]oidcPending
}

func newSessionStore() *sessionStore {
	return &sessionStore{
		sessions: make(map[string]*authSession),
		pending:  make(map[string]oidcPending),
	}
}

func randomToken(bytesLen int) string {
	buf := make([]byte, bytesLen)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func randomBase64URL(bytesLen int) string {
	buf := make([]byte, bytesLen)
	_, _ = rand.Read(buf)
	return base64.RawURLEncoding.EncodeToString(buf)
}

func pkceChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (st *sessionStore) putPending(p oidcPending) {
	st.mu.Lock()
	defer st.mu.Unlock()
	now := time.Now()
	for k, v := range st.pending {
		if now.After(v.ExpiresAt) {
			delete(st.pending, k)
		}
	}
	st.pending[p.State] = p
}

func (st *sessionStore) takePending(state string) (oidcPending, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	p, ok := st.pending[state]
	delete(st.pending, state)
	if !ok || time.Now().After(p.ExpiresAt) {
		return oidcPending{}, false
	}
	return p, true
}

func (st *sessionStore) putSession(sess *authSession) {
	st.mu.Lock()
	defer st.mu.Unlock()
	now := time.Now()
	if len(st.sessions) >= maxSessions {
		for k, v := range st.sessions {
			if now.Sub(v.UpdatedAt) > sessionIdleTTL {
				delete(st.sessions, k)
			}
		}
	}
	sess.UpdatedAt = now
	st.sessions[sess.ID] = sess
}

func (st *sessionStore) getSession(id string) (*authSession, bool) {
	if id == "" {
		return nil, false
	}
	st.mu.RLock()
	sess, ok := st.sessions[id]
	st.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Since(sess.UpdatedAt) > sessionIdleTTL {
		st.deleteSession(id)
		return nil, false
	}
	cp := *sess
	cp.Roles = append([]string(nil), sess.Roles...)
	return &cp, true
}

func (st *sessionStore) deleteSession(id string) {
	if id == "" {
		return
	}
	st.mu.Lock()
	delete(st.sessions, id)
	st.mu.Unlock()
}

func safeLocalRedirect(raw, fallback string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.ContainsAny(raw, "\r\n\\") {
		return fallback
	}
	return raw
}

func (s *site) currentSession(r *http.Request) *authSession {
	if s.sessions == nil {
		return nil
	}
	cookie, err := r.Cookie(s.auth.sessionCookie())
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return nil
	}
	sess, ok := s.sessions.getSession(cookie.Value)
	if !ok {
		return nil
	}
	if !sess.ExpiresAt.IsZero() && time.Until(sess.ExpiresAt) < 30*time.Second && sess.RefreshToken != "" && s.auth.Enabled() {
		refreshed, err := s.refreshOIDCToken(r.Context(), sess)
		if err != nil {
			s.sessions.deleteSession(sess.ID)
			return nil
		}
		s.sessions.putSession(refreshed)
		return refreshed
	}
	return sess
}

func (s *site) toUserView(sess *authSession) *userView {
	if sess == nil {
		return nil
	}
	display := strings.TrimSpace(sess.Name)
	if display == "" {
		display = strings.TrimSpace(sess.Username)
	}
	if display == "" {
		display = "Pembelajar"
	}
	initials := "TB"
	parts := strings.Fields(display)
	if len(parts) >= 2 {
		r1, r2 := []rune(parts[0]), []rune(parts[1])
		initials = strings.ToUpper(string(r1[:1]) + string(r2[:1]))
	} else if len(parts) == 1 {
		r1 := []rune(parts[0])
		if len(r1) >= 2 {
			initials = strings.ToUpper(string(r1[:2]))
		} else if len(r1) == 1 {
			initials = strings.ToUpper(string(r1[:1]))
		}
	}
	isAdmin := false
	for _, role := range sess.Roles {
		switch role {
		case "Super Administrator", "Portal Administrator", "Content Editor", "Reviewer", "Course Manager", "LMS Administrator", "Auditor":
			isAdmin = true
		}
	}
	return &userView{
		Authenticated: true,
		Subject:       sess.Subject,
		Username:      sess.Username,
		Name:          display,
		Initials:      initials,
		Email:         sess.Email,
		Roles:         sess.Roles,
		IsAdminRole:   isAdmin,
	}
}

func (s *site) setFlash(w http.ResponseWriter, kind, message string) {
	payload, _ := json.Marshal(map[string]string{"kind": kind, "message": message})
	// #nosec G124 -- Secure flag dynamically enforced via SecureCookie() for HTTPS origins
	http.SetCookie(w, &http.Cookie{
		Name:     s.auth.flashCookie(),
		Value:    base64.RawURLEncoding.EncodeToString(payload),
		Path:     "/",
		MaxAge:   60,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.auth.SecureCookie(),
	})
}

func (s *site) popFlash(w http.ResponseWriter, r *http.Request) (string, string) {
	cookie, err := r.Cookie(s.auth.flashCookie())
	if err != nil || cookie.Value == "" {
		return "", ""
	}
	// #nosec G124 -- Secure flag dynamically enforced via SecureCookie() for HTTPS origins
	http.SetCookie(w, &http.Cookie{
		Name:     s.auth.flashCookie(),
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.auth.SecureCookie(),
	})
	raw, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return "", ""
	}
	var out struct {
		Kind    string `json:"kind"`
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &out) != nil {
		return "", ""
	}
	return out.Kind, out.Message
}

func (s *site) requestOrigin(r *http.Request) string {
	base := strings.TrimRight(s.auth.PublicOrigin, "/")
	if r == nil || strings.TrimSpace(r.Host) == "" {
		return base
	}
	u, err := url.Parse(base)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return base
	}
	baseHost, basePort := u.Hostname(), u.Port()
	reqHost := r.Host
	reqHostname, reqPort := reqHost, ""
	if h, p, splitErr := strings.Cut(reqHost, ":"); splitErr {
		reqHostname, reqPort = h, p
	}
	if reqPort == basePort && (reqHostname == "localhost" || reqHostname == "127.0.0.1") && (baseHost == "localhost" || baseHost == "127.0.0.1") {
		return u.Scheme + "://" + reqHost
	}
	return base
}

func (s *site) authLogin(w http.ResponseWriter, r *http.Request) {
	defaultNext := "/my-learning"
	if s.auth.AdminMode {
		defaultNext = "/admin"
	}
	next := safeLocalRedirect(r.URL.Query().Get("next"), defaultNext)
	if !s.auth.Enabled() {
		http.Redirect(w, r, s.portal+next, http.StatusFound) // #nosec G710 -- next validated by safeLocalRedirect
		return
	}
	origin := s.requestOrigin(r)
	state := randomToken(16)
	nonce := randomToken(16)
	verifier := randomBase64URL(32)
	s.sessions.putPending(oidcPending{
		State:        state,
		Nonce:        nonce,
		CodeVerifier: verifier,
		Next:         next,
		ExpiresAt:    time.Now().Add(oidcPendingTTL),
	})
	// #nosec G124 -- Secure flag dynamically enforced via SecureCookie() for HTTPS origins
	http.SetCookie(w, &http.Cookie{
		Name:     s.auth.oidcCookie(),
		Value:    state,
		Path:     "/auth",
		MaxAge:   int(oidcPendingTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.auth.SecureCookie(),
	})
	params := url.Values{
		"client_id":             {s.auth.ClientID},
		"redirect_uri":          {origin + "/auth/callback"},
		"response_type":         {"code"},
		"scope":                 {"openid profile email"},
		"state":                 {state},
		"nonce":                 {nonce},
		"code_challenge":        {pkceChallenge(verifier)},
		"code_challenge_method": {"S256"},
	}
	authURL := strings.TrimRight(s.auth.IssuerBrowserURL, "/") + "/protocol/openid-connect/auth?" + params.Encode()
	http.Redirect(w, r, authURL, http.StatusFound)
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	ExpiresIn    int    `json:"expires_in"`
}

type jwtClaimsPayload struct {
	Sub               string `json:"sub"`
	Nonce             string `json:"nonce"`
	PreferredUsername string `json:"preferred_username"`
	Name              string `json:"name"`
	Email             string `json:"email"`
	RealmAccess       struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
}

func decodeJWTPayload(raw string) (jwtClaimsPayload, error) {
	parts := strings.Split(raw, ".")
	if len(parts) < 2 {
		return jwtClaimsPayload{}, errors.New("invalid jwt format")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return jwtClaimsPayload{}, err
	}
	var claims jwtClaimsPayload
	if err := json.Unmarshal(decoded, &claims); err != nil {
		return jwtClaimsPayload{}, err
	}
	return claims, nil
}

func (s *site) authCallback(w http.ResponseWriter, r *http.Request) {
	if !s.auth.Enabled() {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	fallbackPath := "/my-learning"
	if s.auth.AdminMode {
		fallbackPath = "/admin"
	}
	if errParam := r.URL.Query().Get("error"); errParam != "" {
		s.setFlash(w, "error", "Autentikasi dibatalkan atau gagal di penyedia identitas. Silakan coba masuk kembali.")
		http.Redirect(w, r, fallbackPath, http.StatusFound)
		return
	}
	state := r.URL.Query().Get("state")
	code := r.URL.Query().Get("code")
	stateCookie, err := r.Cookie(s.auth.oidcCookie())
	// #nosec G124 -- Secure flag dynamically enforced via SecureCookie() for HTTPS origins
	http.SetCookie(w, &http.Cookie{Name: s.auth.oidcCookie(), Value: "", Path: "/auth", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.auth.SecureCookie()})
	if err != nil || state == "" || code == "" || subtle.ConstantTimeCompare([]byte(state), []byte(stateCookie.Value)) != 1 {
		s.setFlash(w, "error", "Sesi masuk telah kedaluwarsa atau tidak valid. Silakan ulangi proses masuk.")
		http.Redirect(w, r, fallbackPath, http.StatusFound)
		return
	}
	pending, ok := s.sessions.takePending(state)
	if !ok {
		s.setFlash(w, "error", "Permintaan masuk sudah digunakan atau kedaluwarsa.")
		http.Redirect(w, r, fallbackPath, http.StatusFound)
		return
	}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {s.auth.ClientID},
		"code":          {code},
		"redirect_uri":  {s.requestOrigin(r) + "/auth/callback"},
		"code_verifier": {pending.CodeVerifier},
	}
	if s.auth.ClientSecret != "" {
		form.Set("client_secret", s.auth.ClientSecret)
	}
	tok, err := s.exchangeToken(r.Context(), form)
	if err != nil || tok.AccessToken == "" {
		s.setFlash(w, "error", "Gagal menukar kode autentikasi dengan penyedia identitas.")
		http.Redirect(w, r, "/my-learning", http.StatusFound)
		return
	}
	idClaims, _ := decodeJWTPayload(tok.IDToken)
	if idClaims.Nonce != "" && subtle.ConstantTimeCompare([]byte(idClaims.Nonce), []byte(pending.Nonce)) != 1 {
		s.setFlash(w, "error", "Validasi nonce keamanan gagal. Silakan masuk kembali.")
		http.Redirect(w, r, "/my-learning", http.StatusFound)
		return
	}
	accessClaims, _ := decodeJWTPayload(tok.AccessToken)
	subject := accessClaims.Sub
	if subject == "" {
		subject = idClaims.Sub
	}
	name := accessClaims.Name
	if name == "" {
		name = idClaims.Name
	}
	username := accessClaims.PreferredUsername
	if username == "" {
		username = idClaims.PreferredUsername
	}
	email := accessClaims.Email
	if email == "" {
		email = idClaims.Email
	}
	if subject == "" {
		s.setFlash(w, "error", "Identitas akun tidak lengkap dari penyedia autentikasi.")
		http.Redirect(w, r, "/my-learning", http.StatusFound)
		return
	}
	expiresIn := tok.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 300
	}
	sess := &authSession{
		ID:           randomToken(32),
		CSRFToken:    randomToken(24),
		Subject:      subject,
		Username:     username,
		Name:         name,
		Email:        email,
		Roles:        accessClaims.RealmAccess.Roles,
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		IDToken:      tok.IDToken,
		ExpiresAt:    time.Now().Add(time.Duration(expiresIn) * time.Second),
	}
	s.sessions.putSession(sess)
	// #nosec G124 -- Secure flag dynamically enforced via SecureCookie() for HTTPS origins
	http.SetCookie(w, &http.Cookie{
		Name:     s.auth.sessionCookie(),
		Value:    sess.ID,
		Path:     "/",
		MaxAge:   int(sessionIdleTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.auth.SecureCookie(),
	})
	s.setFlash(w, "success", "Selamat datang kembali di Teman Belajar.")
	http.Redirect(w, r, safeLocalRedirect(pending.Next, fallbackPath), http.StatusFound)
}

func (s *site) authLogout(w http.ResponseWriter, r *http.Request) {
	sess := s.currentSession(r)
	if r.Method == http.MethodPost {
		if !s.verifyCSRF(r, sess) {
			http.Error(w, "Permintaan keluar tidak valid", http.StatusForbidden)
			return
		}
	}
	idToken := ""
	if sess != nil {
		idToken = sess.IDToken
		s.sessions.deleteSession(sess.ID)
	}
	// #nosec G124 -- Secure flag dynamically enforced via SecureCookie() for HTTPS origins
	http.SetCookie(w, &http.Cookie{
		Name:     s.auth.sessionCookie(),
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.auth.SecureCookie(),
	})
	if s.auth.Enabled() && idToken != "" {
		params := url.Values{
			"client_id":                {s.auth.ClientID},
			"id_token_hint":            {idToken},
			"post_logout_redirect_uri": {s.requestOrigin(r) + "/"},
		}
		logoutURL := strings.TrimRight(s.auth.IssuerBrowserURL, "/") + "/protocol/openid-connect/logout?" + params.Encode()
		http.Redirect(w, r, logoutURL, http.StatusFound)
		return
	}
	s.setFlash(w, "success", "Anda telah keluar dari sesi Teman Belajar.")
	http.Redirect(w, r, "/", http.StatusFound)
}

func (s *site) exchangeToken(ctx context.Context, form url.Values) (tokenResponse, error) {
	tokenURL := strings.TrimRight(s.auth.IssuerInternalURL, "/") + "/protocol/openid-connect/token"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return tokenResponse{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return tokenResponse{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return tokenResponse{}, errors.New("token exchange rejected")
	}
	var out tokenResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out); err != nil {
		return tokenResponse{}, err
	}
	return out, nil
}

func (s *site) refreshOIDCToken(ctx context.Context, sess *authSession) (*authSession, error) {
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {s.auth.ClientID},
		"refresh_token": {sess.RefreshToken},
	}
	if s.auth.ClientSecret != "" {
		form.Set("client_secret", s.auth.ClientSecret)
	}
	tok, err := s.exchangeToken(ctx, form)
	if err != nil || tok.AccessToken == "" {
		return nil, errors.New("refresh failed")
	}
	next := *sess
	next.AccessToken = tok.AccessToken
	if tok.RefreshToken != "" {
		next.RefreshToken = tok.RefreshToken
	}
	if tok.IDToken != "" {
		next.IDToken = tok.IDToken
	}
	expiresIn := tok.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 300
	}
	next.ExpiresAt = time.Now().Add(time.Duration(expiresIn) * time.Second)
	if claims, err := decodeJWTPayload(tok.AccessToken); err == nil && len(claims.RealmAccess.Roles) > 0 {
		next.Roles = claims.RealmAccess.Roles
	}
	return &next, nil
}

func (s *site) verifyCSRF(r *http.Request, sess *authSession) bool {
	if fetchSite := r.Header.Get("Sec-Fetch-Site"); fetchSite != "" && fetchSite != "same-origin" && fetchSite != "same-site" && fetchSite != "none" {
		return false
	}
	if sess == nil || sess.CSRFToken == "" {
		return false
	}
	_ = r.ParseForm()
	provided := strings.TrimSpace(r.PostFormValue("csrf_token"))
	return provided != "" && subtle.ConstantTimeCompare([]byte(provided), []byte(sess.CSRFToken)) == 1
}

type apiProblem struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Error  string `json:"error"`
}

func (s *site) fetchAuth(ctx context.Context, sess *authSession, method, path string, payload any, dest any) (int, string, error) {
	if s.api == "" || sess == nil || sess.AccessToken == "" {
		return http.StatusUnauthorized, "Sesi belum aktif", errors.New("unauthenticated")
	}
	var bodyReader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return 0, "", err
		}
		bodyReader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.api+path, bodyReader) // #nosec G704 -- fixed internal s.api origin configured at startup
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Authorization", "Bearer "+sess.AccessToken)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method == http.MethodPost || method == http.MethodPut || method == http.MethodDelete {
		req.Header.Set("Idempotency-Key", randomToken(12))
	}
	res, err := s.client.Do(req) // #nosec G704 -- fixed internal s.api origin configured at startup
	if err != nil {
		return 0, "Layanan API sedang tidak dapat dijangkau.", err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var prob apiProblem
		_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&prob)
		msg := strings.TrimSpace(prob.Detail)
		if msg == "" {
			msg = strings.TrimSpace(prob.Error)
		}
		if msg == "" {
			msg = strings.TrimSpace(prob.Title)
		}
		return res.StatusCode, msg, errors.New("upstream error")
	}
	if dest != nil && res.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(dest); err != nil {
			return res.StatusCode, "", err
		}
	}
	return res.StatusCode, "", nil
}
