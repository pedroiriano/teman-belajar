package keycloak

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	as "teman-belajar-api/internal/domain/accountsecurity"
	"time"
)

type AccountClient struct {
	base, realm, clientID, secret string
	http                          *http.Client
	mu                            sync.Mutex
	token                         string
	expires                       time.Time
}

func NewAccountClient(base, realm, id, secret string) *AccountClient {
	return &AccountClient{base: strings.TrimRight(base, "/"), realm: realm, clientID: id, secret: secret, http: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (c *AccountClient) accessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Now().Before(c.expires.Add(-30 * time.Second)) {
		return c.token, nil
	}
	if c.secret == "" {
		return "", as.ErrUnavailable
	}
	form := url.Values{"grant_type": {"client_credentials"}, "client_id": {c.clientID}, "client_secret": {c.secret}}
	req, err := http.NewRequestWithContext(ctx, "POST", c.base+"/realms/"+c.realm+"/protocol/openid-connect/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", as.ErrUnavailable
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.http.Do(req)
	if err != nil {
		return "", as.ErrUnavailable
	}
	defer res.Body.Close()
	var data struct {
		Token   string `json:"access_token"`
		Expires int    `json:"expires_in"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&data) != nil || data.Token == "" {
		return "", as.ErrUnavailable
	}
	c.token = data.Token
	c.expires = time.Now().Add(time.Duration(data.Expires) * time.Second)
	return c.token, nil
}
func (c *AccountClient) request(ctx context.Context, method, path string, body any, out any) error {
	token, err := c.accessToken(ctx)
	if err != nil {
		return err
	}
	var input []byte
	if body != nil {
		input, err = json.Marshal(body)
		if err != nil {
			return as.ErrInvalid
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+"/admin/realms/"+c.realm+path, bytes.NewReader(input))
	if err != nil {
		return as.ErrUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return as.ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return as.ErrConflict
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return as.ErrUnavailable
	}
	if out != nil && json.NewDecoder(io.LimitReader(res.Body, 1048576)).Decode(out) != nil {
		return as.ErrUnavailable
	}
	return nil
}
func (c *AccountClient) User(ctx context.Context, id string) (as.User, error) {
	var data struct {
		ID, Username    string
		Enabled         bool
		EmailVerified   bool
		RequiredActions []string
	}
	if err := c.request(ctx, "GET", "/users/"+id, nil, &data); err != nil {
		return as.User{}, err
	}
	var roles []struct{ Name string }
	if err := c.request(ctx, "GET", "/users/"+id+"/role-mappings/realm/composite", nil, &roles); err != nil {
		return as.User{}, err
	}
	names := []string{}
	for _, r := range roles {
		names = append(names, r.Name)
	}
	var direct []struct{ Name string }
	if err := c.request(ctx, "GET", "/users/"+id+"/role-mappings/realm", nil, &direct); err != nil {
		return as.User{}, err
	}
	directNames := []string{}
	for _, role := range direct {
		directNames = append(directNames, role.Name)
	}
	return as.User{DirectRoles: directNames, ID: data.ID, Username: data.Username, Enabled: data.Enabled, EmailVerified: data.EmailVerified, RequiredActions: data.RequiredActions, Roles: names}, nil
}
func (c *AccountClient) Credentials(ctx context.Context, id string) ([]as.Credential, error) {
	var data []struct {
		Type      string
		UserLabel string
	}
	if err := c.request(ctx, "GET", "/users/"+id+"/credentials", nil, &data); err != nil {
		return nil, err
	}
	out := []as.Credential{}
	for _, v := range data {
		if v.Type == "otp" || v.Type == "webauthn" || v.Type == "webauthn-passwordless" {
			out = append(out, as.Credential{Type: v.Type, Label: v.UserLabel})
		}
	}
	return out, nil
}
func (c *AccountClient) Features(ctx context.Context) (as.Features, error) {
	var realm struct {
		BrowserFlow          string
		ResetPasswordAllowed bool
		SMTPServer           map[string]string
	}
	if err := c.request(ctx, "GET", "", nil, &realm); err != nil {
		return as.Features{}, err
	}
	var actions []struct {
		Alias   string
		Enabled bool
	}
	if err := c.request(ctx, "GET", "/authentication/required-actions", nil, &actions); err != nil {
		return as.Features{}, err
	}
	features := as.Features{Email: realm.SMTPServer["host"] != "" && realm.SMTPServer["from"] != "", ResetPassword: realm.ResetPasswordAllowed}
	for _, v := range actions {
		if v.Alias == "CONFIGURE_TOTP" {
			features.OTP = v.Enabled
		}
		if v.Alias == "webauthn-register" {
			features.Passkey = v.Enabled && realm.BrowserFlow == "teman-belajar-browser-security"
		}
	}
	return features, nil
}
func (c *AccountClient) SetEnabled(ctx context.Context, id string, enabled bool) error {
	return c.request(ctx, "PUT", "/users/"+id, map[string]bool{"enabled": enabled}, nil)
}
func (c *AccountClient) Logout(ctx context.Context, id string) error {
	return c.request(ctx, "POST", "/users/"+id+"/logout", nil, nil)
}
func (c *AccountClient) RequiredAction(ctx context.Context, id, action string) error {
	user, err := c.User(ctx, id)
	if err != nil {
		return err
	}
	for _, v := range user.RequiredActions {
		if v == action {
			return nil
		}
	}
	return c.request(ctx, "PUT", "/users/"+id, map[string]any{"requiredActions": append(user.RequiredActions, action)}, nil)
}
func (c *AccountClient) SendEmail(ctx context.Context, id, action string) error {
	if action == "verify_email" {
		return c.request(ctx, "PUT", "/users/"+id+"/send-verify-email?lifespan=900", nil, nil)
	}
	return c.request(ctx, "PUT", "/users/"+id+"/execute-actions-email?lifespan=900", []string{"UPDATE_PASSWORD"}, nil)
}
func (c *AccountClient) ChangeRole(ctx context.Context, id, role string, add bool) error {
	var data struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := c.request(ctx, "GET", "/roles/"+url.PathEscape(role), nil, &data); err != nil {
		return err
	}
	method := "DELETE"
	if add {
		method = "POST"
	}
	return c.request(ctx, method, "/users/"+id+"/role-mappings/realm", []any{data}, nil)
}
