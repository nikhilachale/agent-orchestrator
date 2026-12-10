package pi

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aoagents/agent-orchestrator/backend/internal/ports"
)

func TestPiAuthJSONStatusAuthorizedWithProviderKey(t *testing.T) {
	path := writePiAuthJSON(t, `{"zai":{"type":"api_key","key":"test-key"}}`)

	status, ok, err := piAuthJSONStatus(path)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || status != ports.AgentAuthStatusAuthorized {
		t.Fatalf("status = (%q, %v), want (%q, true)", status, ok, ports.AgentAuthStatusAuthorized)
	}
}

func TestPiAuthJSONStatusAuthorizedWithResolvedEnvKey(t *testing.T) {
	t.Setenv("PI_TEST_API_KEY", "resolved-key")
	path := writePiAuthJSON(t, `{"zai":{"type":"api_key","key":"$PI_TEST_API_KEY"}}`)

	status, ok, err := piAuthJSONStatus(path)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || status != ports.AgentAuthStatusAuthorized {
		t.Fatalf("status = (%q, %v), want (%q, true)", status, ok, ports.AgentAuthStatusAuthorized)
	}
}

func TestPiAuthJSONStatusUnknownWithUnresolvedKey(t *testing.T) {
	t.Setenv("PI_MISSING_API_KEY", "")
	tests := map[string]string{
		"missing environment variable":        `{"zai":{"type":"api_key","key":"$PI_MISSING_API_KEY"}}`,
		"missing braced environment variable": `{"zai":{"type":"api_key","key":"${PI_MISSING_API_KEY}"}}`,
		"unverified command":                  `{"zai":{"type":"api_key","key":"!false"}}`,
	}

	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			path := writePiAuthJSON(t, content)

			status, ok, err := piAuthJSONStatus(path)
			if err != nil {
				t.Fatal(err)
			}
			if ok || status != ports.AgentAuthStatusUnknown {
				t.Fatalf("status = (%q, %v), want (%q, false)", status, ok, ports.AgentAuthStatusUnknown)
			}
		})
	}
}

// The entry shape matches what Pi's Google AI Ultra plan sign-in
// (provider "google-ai-ultra") writes to auth.json, including the DPoP key.
// The access token is already expired: Pi refreshes it on launch.
func TestPiAuthJSONStatusAuthorizedWithGoogleAIUltraOAuth(t *testing.T) {
	path := writePiAuthJSON(t, `{"google-ai-ultra":{
		"type":"oauth",
		"access":"ya29.access",
		"refresh":"1//refresh",
		"expires":1700000000000,
		"dpopKey":{"kty":"EC","crv":"P-256","x":"x","y":"y","d":"d"},
		"dpopNonce":"nonce"
	}}`)

	status, ok, err := piAuthJSONStatus(path)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || status != ports.AgentAuthStatusAuthorized {
		t.Fatalf("status = (%q, %v), want (%q, true)", status, ok, ports.AgentAuthStatusAuthorized)
	}
}

func TestPiAuthJSONStatusUnknownWithIncompleteOAuth(t *testing.T) {
	tests := map[string]string{
		"missing refresh token": `{"google-ai-ultra":{"type":"oauth","access":"a","expires":1}}`,
		"empty refresh token":   `{"google-ai-ultra":{"type":"oauth","access":"a","refresh":" ","expires":1}}`,
		"missing access token":  `{"google-ai-ultra":{"type":"oauth","refresh":"r","expires":1}}`,
		"non-numeric expiry":    `{"google-ai-ultra":{"type":"oauth","access":"a","refresh":"r","expires":"soon"}}`,
		"oauth with only a key": `{"google-ai-ultra":{"type":"oauth","key":"not-an-oauth-token"}}`,
	}

	for name, content := range tests {
		t.Run(name, func(t *testing.T) {
			path := writePiAuthJSON(t, content)

			status, ok, err := piAuthJSONStatus(path)
			if err != nil {
				t.Fatal(err)
			}
			if ok || status != ports.AgentAuthStatusUnknown {
				t.Fatalf("status = (%q, %v), want (%q, false)", status, ok, ports.AgentAuthStatusUnknown)
			}
		})
	}
}

func TestPiAuthJSONStatusUnknownWhenEmpty(t *testing.T) {
	path := writePiAuthJSON(t, `{}`)

	status, ok, err := piAuthJSONStatus(path)
	if err != nil {
		t.Fatal(err)
	}
	if ok || status != ports.AgentAuthStatusUnknown {
		t.Fatalf("status = (%q, %v), want (%q, false)", status, ok, ports.AgentAuthStatusUnknown)
	}
}

func writePiAuthJSON(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "auth.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
