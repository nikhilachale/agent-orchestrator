package pi

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/aoagents/agent-orchestrator/backend/internal/ports"
)

var _ ports.AgentAuthChecker = (*Plugin)(nil)

// AuthStatus returns the plugin's local authentication status.
func (p *Plugin) AuthStatus(ctx context.Context) (ports.AgentAuthStatus, error) {
	if status, ok, err := piLocalAuthStatus(ctx); err != nil {
		return ports.AgentAuthStatusUnknown, err
	} else if ok {
		return status, nil
	}
	return ports.AgentAuthStatusUnknown, nil
}

func piLocalAuthStatus(ctx context.Context) (ports.AgentAuthStatus, bool, error) {
	if err := ctx.Err(); err != nil {
		return ports.AgentAuthStatusUnknown, false, err
	}
	for _, name := range []string{
		"ANTHROPIC_API_KEY", "OPENAI_API_KEY", "GEMINI_API_KEY", "GOOGLE_API_KEY",
		"MISTRAL_API_KEY", "GROQ_API_KEY", "XAI_API_KEY", "OPENROUTER_API_KEY",
		"DEEPSEEK_API_KEY", "ZAI_API_KEY", "CEREBRAS_API_KEY", "KIMI_API_KEY",
	} {
		if strings.TrimSpace(os.Getenv(name)) != "" {
			return ports.AgentAuthStatusAuthorized, true, nil
		}
	}
	configDir, ok := piConfigDir()
	if !ok {
		return ports.AgentAuthStatusUnknown, false, nil
	}
	return piAuthJSONStatus(filepath.Join(configDir, "auth.json"))
}

func piConfigDir() (string, bool) {
	if configDir := strings.TrimSpace(os.Getenv("PI_CODING_AGENT_DIR")); configDir != "" {
		return configDir, true
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", false
	}
	return filepath.Join(home, ".pi", "agent"), true
}

// piAuthEntry is one provider credential in Pi's auth.json. Pi stores either
// {"type":"api_key","key":...} or, after a "Sign in with ..." login (for
// example the Google AI Ultra plan, provider "google-ai-ultra"),
// {"type":"oauth","access":...,"refresh":...,"expires":<ms>,...}. OAuth fields
// are decoded loosely so an unexpected value in one entry cannot fail the probe.
type piAuthEntry struct {
	Type    string `json:"type"`
	Key     string `json:"key"`
	Access  any    `json:"access"`
	Refresh any    `json:"refresh"`
	Expires any    `json:"expires"`
}

func piAuthJSONStatus(path string) (ports.AgentAuthStatus, bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return ports.AgentAuthStatusUnknown, false, nil
	}
	if err != nil {
		return ports.AgentAuthStatusUnknown, false, err
	}
	if strings.TrimSpace(string(data)) == "" {
		return ports.AgentAuthStatusUnknown, false, nil
	}

	var entries map[string]piAuthEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return ports.AgentAuthStatusUnknown, false, err
	}
	if len(entries) == 0 {
		return ports.AgentAuthStatusUnknown, false, nil
	}
	for provider, entry := range entries {
		if strings.TrimSpace(provider) == "" {
			continue
		}
		if entry.Type == "oauth" {
			if piOAuthEntryIsUsable(entry) {
				return ports.AgentAuthStatusAuthorized, true, nil
			}
			continue
		}
		if piAuthKeyIsResolved(entry.Key) {
			return ports.AgentAuthStatusAuthorized, true, nil
		}
	}
	return ports.AgentAuthStatusUnknown, false, nil
}

// piOAuthEntryIsUsable mirrors Pi's own auth.json validation for OAuth
// credentials (string access and refresh tokens, numeric expiry) and also
// requires a refresh token. An expired access token still counts: Pi refreshes
// it on launch, so only the refresh token decides whether the login is usable.
func piOAuthEntryIsUsable(entry piAuthEntry) bool {
	if _, ok := entry.Access.(string); !ok {
		return false
	}
	refresh, ok := entry.Refresh.(string)
	if !ok || strings.TrimSpace(refresh) == "" {
		return false
	}
	_, ok = entry.Expires.(float64)
	return ok
}

func piAuthKeyIsResolved(key string) bool {
	key = strings.TrimSpace(key)
	if key == "" || strings.HasPrefix(key, "!") {
		// Avoid executing configured commands during a global auth probe. Their
		// result remains unknown until Pi resolves them while launching.
		return false
	}

	resolved := true
	expanded := os.Expand(key, func(name string) string {
		switch name {
		case "$", "!":
			// Pi documents $$ and $! as escaped literal prefixes.
			return name
		default:
			value, ok := os.LookupEnv(name)
			if !ok || strings.TrimSpace(value) == "" {
				resolved = false
			}
			return value
		}
	})
	return resolved && strings.TrimSpace(expanded) != ""
}
