package keycloak

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurityFeatureContractAndCredentialSanitization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/realms/test/protocol/openid-connect/token" {
			r.ParseForm()
			if r.Form.Get("grant_type") != "client_credentials" {
				t.Fatal("wrong grant")
			}
			w.Write([]byte(`{"access_token":"fixture","expires_in":60}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer fixture" {
			t.Fatal("missing service authorization")
		}
		switch r.URL.Path {
		case "/admin/realms/test":
			w.Write([]byte(`{"browserFlow":"teman-belajar-browser-security","smtpServer":{},"resetPasswordAllowed":false}`))
		case "/admin/realms/test/authentication/required-actions":
			w.Write([]byte(`[{"alias":"CONFIGURE_TOTP","enabled":true},{"alias":"webauthn-register","enabled":true}]`))
		case "/admin/realms/test/users/fixture/credentials":
			w.Write([]byte(`[{"type":"password","secretData":"never-expose"},{"type":"otp","userLabel":"Phone","secretData":"never-expose"}]`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	client := NewAccountClient(server.URL, "test", "fixture-client", "fixture-secret")
	features, err := client.Features(context.Background())
	if err != nil || !features.OTP || !features.Passkey || features.Email || features.ResetPassword {
		t.Fatal("incorrect configured capability state")
	}
	credentials, err := client.Credentials(context.Background(), "fixture")
	if err != nil || len(credentials) != 1 || credentials[0].Type != "otp" || credentials[0].Label != "Phone" {
		t.Fatal("credentials were not sanitized")
	}
}
