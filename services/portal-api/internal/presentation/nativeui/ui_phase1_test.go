package nativeui

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPhase1PastelTokensContrastZIndexAndLayoutGuards(t *testing.T) {
	uiBytes, err := fs.ReadFile(files, "assets/ui.css")
	if err != nil {
		t.Fatalf("read ui.css: %v", err)
	}
	uiCSS := string(uiBytes)

	visBytes, err := fs.ReadFile(files, "assets/visual.css")
	if err != nil {
		t.Fatalf("read visual.css: %v", err)
	}
	visCSS := string(visBytes)

	themeBytes, err := fs.ReadFile(files, "assets/theme.js")
	if err != nil {
		t.Fatalf("read theme.js: %v", err)
	}
	themeJS := string(themeBytes)

	// 1. Canonical Z-Index hierarchy tokens & sticky table header in ui.css
	for _, token := range []string{
		"--z-table-sticky: 20",
		"--z-progress: 38",
		"--z-header: 45",
		"--z-modal: 100",
		"--z-dropdown: 99999",
		"--z-toast: 100000",
		"--z-skip: 100001",
		".table-scroll thead th",
		"h1, h2, h3, h4, h5, h6, p { margin: 0;",
		"pointer-events: auto;",
	} {
		if !strings.Contains(uiCSS, token) {
			t.Errorf("ui.css missing expected Fase 1 token/rule %q", token)
		}
	}

	// 2. Pastel Non-Partisan Semantic Tokens exist in visual.css
	for _, token := range []string{
		"--tone-ok-ink:",
		"--tone-warn-ink:",
		"--tone-err-ink:",
		"--tone-info-ink:",
		"--tone-plum-solid:",
		".gsearch-input-wrap",
		".aside-head h2",
		".active-filter-chips",
		`.header-actions > .button:not(.button-primary)`,
		`.header-actions > .button-primary`,
	} {
		if !strings.Contains(visCSS, token) {
			t.Errorf("visual.css missing expected Fase 1 token/rule %q", token)
		}
	}

	// 3. Zero harsh political-party primary hexes or broken selectors in visual.css
	for _, forbidden := range []string{
		"#dc2626", "#f59e0b", "#d97706", "#b42318", "#2563eb", "#7c3aed", "#10b981", "#b45309",
		`[data-theme="dark"]`, "var(--accent-ink)", "var(--ink-soft)",
	} {
		if strings.Contains(visCSS, forbidden) {
			t.Errorf("visual.css still contains forbidden vivid hex or broken selector %q", forbidden)
		}
	}

	// 4. theme.js sets data-resolved-mode for OS System mode consistency
	if !strings.Contains(themeJS, "data-resolved-mode") && !strings.Contains(themeJS, "resolvedMode") {
		t.Errorf("theme.js must set data-resolved-mode for OS System mode")
	}

	// 5. Training catalog active filter chips render cleanly when filter is active
	h, err := New("", "http://127.0.0.1:3100", "http://127.0.0.1:3101")
	if err != nil {
		t.Fatalf("New preview: %v", err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/training-programs?delivery_mode=online", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `class="active-filter-chips"`) {
		t.Errorf("expected active-filter-chips bar when delivery_mode filter is active")
	}
}
