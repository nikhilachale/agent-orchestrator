// Package museacp binds the user's own Muse Code installation to AO's reusable ACP Chat transport.
package museacp

import (
	"context"
	"log/slog"
	"strings"

	acpsdk "github.com/coder/acp-go-sdk"

	acpdriver "github.com/aoagents/agent-orchestrator/backend/internal/adapters/chatdriver/acp"
	"github.com/aoagents/agent-orchestrator/backend/internal/adapters/chatdriver/nativeacp"
	"github.com/aoagents/agent-orchestrator/backend/internal/domain"
	"github.com/aoagents/agent-orchestrator/backend/internal/errors"
	"github.com/aoagents/agent-orchestrator/backend/internal/ports"
)

// New launches `muse acp --trust-workspace` for structured Chat sessions.
func New(plugin nativeacp.Plugin, log *slog.Logger) ports.ChatDriver {
	return nativeacp.New(plugin, nativeacp.Config{
		Harness:          domain.HarnessMuse,
		Configure:        configure,
		SessionPreamble:  sessionPreamble,
		PermissionPolicy: permissionPolicy,
	}, log)
}

func configure(_ context.Context, cfg acpdriver.LaunchConfig) ([]string, map[string]string, error) {
	if cfg.DisableTools {
		return nil, nil, errors.Errorf("%w: Muse ACP cannot disable native tools", ports.ErrChatCapabilityUnavailable)
	}
	args := []string{"acp", "--trust-workspace"}
	if model := strings.TrimSpace(cfg.Model); model != "" {
		args = append(args, "--model", model)
	}
	return args, nil, nil
}

func sessionPreamble(cfg acpdriver.LaunchConfig) []acpsdk.ContentBlock {
	standing := strings.TrimSpace(cfg.SystemPrompt)
	if standing == "" {
		return nil
	}
	return []acpsdk.ContentBlock{acpdriver.StandingInstructionsBlock(standing)}
}

func permissionPolicy(
	mode ports.PermissionMode,
	params acpsdk.RequestPermissionRequest,
) (acpsdk.PermissionOptionId, bool) {
	switch ports.NormalizePermissionMode(mode) {
	case ports.PermissionModeAcceptEdits:
		if !changesFiles(params.ToolCall.Kind) {
			return "", false
		}
		return permissionOption(params.Options, acpsdk.PermissionOptionKindAllowOnce)
	case ports.PermissionModeAuto, ports.PermissionModeBypassPermissions:
		return permissionOption(params.Options, acpsdk.PermissionOptionKindAllowOnce)
	default:
		return "", false
	}
}

func changesFiles(kind *acpsdk.ToolKind) bool {
	if kind == nil {
		return false
	}
	switch *kind {
	case acpsdk.ToolKindEdit, acpsdk.ToolKindDelete, acpsdk.ToolKindMove:
		return true
	default:
		return false
	}
}

func permissionOption(
	options []acpsdk.PermissionOption,
	kind acpsdk.PermissionOptionKind,
) (acpsdk.PermissionOptionId, bool) {
	for _, option := range options {
		if option.Kind == kind {
			return option.OptionId, true
		}
	}
	return "", false
}
