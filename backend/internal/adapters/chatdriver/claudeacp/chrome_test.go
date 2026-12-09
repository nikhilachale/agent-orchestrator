package claudeacp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	acpdriver "github.com/aoagents/agent-orchestrator/backend/internal/adapters/chatdriver/acp"
)

// isolateClaudeConfig points the daemon environment at an empty home so tests
// never read the developer's real ~/.claude.json.
func isolateClaudeConfig(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", home)
	}
	for _, key := range []string{claudeInChromeEnv, "CLAUDE_CONFIG_DIR", "CLAUDE_CODE_CUSTOM_OAUTH_URL"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

func writeClaudeConfig(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

var chromeArgs = map[string]any{"chrome": nil}

func TestClaudeInChromeFollowsEnabledByDefaultSetting(t *testing.T) {
	tests := []struct {
		name string
		body string // empty means no config file
		want map[string]any
	}{
		{name: "enabled", body: `{"claudeInChromeDefaultEnabled":true}`, want: chromeArgs},
		{name: "enabled with byte order mark", body: "\xef\xbb\xbf" + `{"claudeInChromeDefaultEnabled":true}`, want: chromeArgs},
		{name: "disabled", body: `{"claudeInChromeDefaultEnabled":false}`},
		{name: "not a boolean", body: `{"claudeInChromeDefaultEnabled":"true"}`},
		{name: "unset", body: `{"numStartups":3}`},
		{name: "corrupt", body: `{"claudeInChromeDefaultEnabled":tru`},
		{name: "missing file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := isolateClaudeConfig(t)
			if tt.body != "" {
				writeClaudeConfig(t, filepath.Join(home, ".claude.json"), tt.body)
			}
			if got := claudeInChromeExtraArgs(nil); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("extraArgs = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestClaudeInChromeExplicitEnvironmentWins(t *testing.T) {
	for _, value := range []string{"1", "0", "false", ""} {
		t.Run("session env "+value, func(t *testing.T) {
			home := isolateClaudeConfig(t)
			writeClaudeConfig(t, filepath.Join(home, ".claude.json"), `{"claudeInChromeDefaultEnabled":true}`)
			if got := claudeInChromeExtraArgs(map[string]string{claudeInChromeEnv: value}); got != nil {
				t.Fatalf("extraArgs = %#v, want none when %s is chosen explicitly", got, claudeInChromeEnv)
			}
		})
	}
	t.Run("daemon env", func(t *testing.T) {
		home := isolateClaudeConfig(t)
		writeClaudeConfig(t, filepath.Join(home, ".claude.json"), `{"claudeInChromeDefaultEnabled":true}`)
		t.Setenv(claudeInChromeEnv, "0")
		if got := claudeInChromeExtraArgs(nil); got != nil {
			t.Fatalf("extraArgs = %#v, want none when the daemon sets %s", got, claudeInChromeEnv)
		}
	})
}

func TestClaudeInChromeReadsTheConfigTheLaunchedClaudeReads(t *testing.T) {
	t.Run("session CLAUDE_CONFIG_DIR", func(t *testing.T) {
		home := isolateClaudeConfig(t)
		writeClaudeConfig(t, filepath.Join(home, ".claude.json"), `{"claudeInChromeDefaultEnabled":false}`)
		dir := t.TempDir()
		writeClaudeConfig(t, filepath.Join(dir, ".claude.json"), `{"claudeInChromeDefaultEnabled":true}`)
		if got := claudeInChromeExtraArgs(map[string]string{"CLAUDE_CONFIG_DIR": dir}); !reflect.DeepEqual(got, chromeArgs) {
			t.Fatalf("extraArgs = %#v, want %#v", got, chromeArgs)
		}
	})
	t.Run("session overlay wins over daemon CLAUDE_CONFIG_DIR", func(t *testing.T) {
		isolateClaudeConfig(t)
		daemonDir, sessionDir := t.TempDir(), t.TempDir()
		writeClaudeConfig(t, filepath.Join(daemonDir, ".claude.json"), `{"claudeInChromeDefaultEnabled":true}`)
		writeClaudeConfig(t, filepath.Join(sessionDir, ".claude.json"), `{"claudeInChromeDefaultEnabled":false}`)
		t.Setenv("CLAUDE_CONFIG_DIR", daemonDir)
		if got := claudeInChromeExtraArgs(map[string]string{"CLAUDE_CONFIG_DIR": sessionDir}); got != nil {
			t.Fatalf("extraArgs = %#v, want none from the session's config dir", got)
		}
	})
	t.Run("session HOME", func(t *testing.T) {
		isolateClaudeConfig(t)
		home := t.TempDir()
		writeClaudeConfig(t, filepath.Join(home, ".claude.json"), `{"claudeInChromeDefaultEnabled":true}`)
		key := "HOME"
		if runtime.GOOS == "windows" {
			key = "USERPROFILE"
		}
		if got := claudeInChromeExtraArgs(map[string]string{key: home}); !reflect.DeepEqual(got, chromeArgs) {
			t.Fatalf("extraArgs = %#v, want %#v", got, chromeArgs)
		}
	})
	t.Run("legacy .config.json wins", func(t *testing.T) {
		home := isolateClaudeConfig(t)
		writeClaudeConfig(t, filepath.Join(home, ".claude.json"), `{"claudeInChromeDefaultEnabled":false}`)
		writeClaudeConfig(t, filepath.Join(home, ".claude", ".config.json"), `{"claudeInChromeDefaultEnabled":true}`)
		if got := claudeInChromeExtraArgs(nil); !reflect.DeepEqual(got, chromeArgs) {
			t.Fatalf("extraArgs = %#v, want %#v", got, chromeArgs)
		}
	})
	t.Run("custom OAuth config", func(t *testing.T) {
		home := isolateClaudeConfig(t)
		writeClaudeConfig(t, filepath.Join(home, ".claude.json"), `{"claudeInChromeDefaultEnabled":false}`)
		writeClaudeConfig(t, filepath.Join(home, ".claude-custom-oauth.json"), `{"claudeInChromeDefaultEnabled":true}`)
		env := map[string]string{"CLAUDE_CODE_CUSTOM_OAUTH_URL": "https://login.example.test"}
		if got := claudeInChromeExtraArgs(env); !reflect.DeepEqual(got, chromeArgs) {
			t.Fatalf("extraArgs = %#v, want %#v", got, chromeArgs)
		}
	})
}

func TestClaudeSessionMetaCarriesClaudeInChromeFlag(t *testing.T) {
	home := isolateClaudeConfig(t)
	writeClaudeConfig(t, filepath.Join(home, ".claude.json"), `{"claudeInChromeDefaultEnabled":true}`)

	meta := claudeSessionMeta(acpdriver.LaunchConfig{SystemPrompt: "AO standing instructions"})
	if prompt, ok := meta["systemPrompt"].(map[string]any); !ok || prompt["append"] != "AO standing instructions" {
		t.Fatalf("systemPrompt = %#v", meta["systemPrompt"])
	}
	// The adapter reads _meta.claudeCode.options.extraArgs, and the SDK turns a
	// JSON null into a bare --chrome flag, so the wire shape matters.
	encoded, err := json.Marshal(meta["claudeCode"])
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"options":{"extraArgs":{"chrome":null}}}`; string(encoded) != want {
		t.Fatalf("claudeCode meta = %s, want %s", encoded, want)
	}

	// Without standing instructions the flag still reaches the adapter.
	meta = claudeSessionMeta(acpdriver.LaunchConfig{})
	if _, ok := meta["systemPrompt"]; ok {
		t.Fatalf("unexpected systemPrompt in %#v", meta)
	}
	if _, ok := meta["claudeCode"]; !ok {
		t.Fatalf("meta = %#v, want claudeCode options", meta)
	}
}
