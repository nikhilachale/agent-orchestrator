package claudeacp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	acpdriver "github.com/aoagents/agent-orchestrator/backend/internal/adapters/chatdriver/acp"
)

// claudeInChromeEnv is Claude Code's own switch for Claude in Chrome. When it
// is present the user has chosen explicitly and Claude Code honors it itself.
const claudeInChromeEnv = "CLAUDE_CODE_ENABLE_CFC"

// claudeInChromeExtraArgs mirrors Claude in Chrome's "Enabled by default"
// setting into a Chat session.
//
// The Claude terminal applies claudeInChromeDefaultEnabled itself, but SDK
// sessions (which is what claude-agent-acp runs) ignore it, so a user who turned
// Claude in Chrome on would silently lose the browser tools in Chat. The ACP
// adapter forwards _meta.claudeCode.options.extraArgs to the SDK, which turns a
// null value into a bare flag, so {"chrome": nil} launches Claude with --chrome.
//
// An explicit CLAUDE_CODE_ENABLE_CFC in the launched environment wins. A missing
// or unreadable config means "not enabled"; it never fails the launch.
func claudeInChromeExtraArgs(env map[string]string) map[string]any {
	if _, ok := lookupLaunchEnv(env, claudeInChromeEnv); ok {
		return nil
	}
	config := readClaudeGlobalConfig(env)
	if enabled, _ := config["claudeInChromeDefaultEnabled"].(bool); enabled {
		return map[string]any{"chrome": nil}
	}
	return nil
}

// readClaudeGlobalConfig reads the global config file the launched Claude
// process reads, following Claude Code's own resolution: a legacy
// <config-dir>/.config.json wins when present, otherwise .claude.json lives in
// CLAUDE_CONFIG_DIR or the home directory (with a -custom-oauth suffix when
// CLAUDE_CODE_CUSTOM_OAUTH_URL is set).
func readClaudeGlobalConfig(env map[string]string) map[string]any {
	home := launchHomeDir(env)
	configDir, _ := lookupLaunchEnv(env, "CLAUDE_CONFIG_DIR")
	configDir = strings.TrimSpace(configDir)

	legacyDir := configDir
	if legacyDir == "" {
		if home == "" {
			return nil
		}
		legacyDir = filepath.Join(home, ".claude")
	}
	path := filepath.Join(legacyDir, ".config.json")
	if _, err := os.Stat(path); err != nil {
		root := configDir
		if root == "" {
			root = home
		}
		name := ".claude.json"
		if oauthURL, _ := lookupLaunchEnv(env, "CLAUDE_CODE_CUSTOM_OAUTH_URL"); oauthURL != "" {
			name = ".claude-custom-oauth.json"
		}
		path = filepath.Join(root, name)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	var config map[string]any
	if err := json.Unmarshal(data, &config); err != nil {
		return nil
	}
	return config
}

// lookupLaunchEnv resolves a variable the way the provider process sees it:
// the session's overlay wins over the daemon environment it is merged onto.
func lookupLaunchEnv(env map[string]string, key string) (string, bool) {
	for name, value := range env {
		if name == key || (runtime.GOOS == "windows" && strings.EqualFold(name, key)) {
			return value, true
		}
	}
	return os.LookupEnv(key)
}

func launchHomeDir(env map[string]string) string {
	key := "HOME"
	if runtime.GOOS == "windows" {
		key = "USERPROFILE"
	}
	if home, _ := lookupLaunchEnv(env, key); strings.TrimSpace(home) != "" {
		return home
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

// withClaudeInChrome adds the Claude in Chrome launch flag to session metadata.
func withClaudeInChrome(meta map[string]any, cfg acpdriver.LaunchConfig) map[string]any {
	extraArgs := claudeInChromeExtraArgs(cfg.Env)
	if len(extraArgs) == 0 {
		return meta
	}
	if meta == nil {
		meta = map[string]any{}
	}
	meta["claudeCode"] = map[string]any{
		"options": map[string]any{"extraArgs": extraArgs},
	}
	return meta
}
