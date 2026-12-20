package museacp

import (
	"context"
	"errors"
	"reflect"
	"testing"

	acpsdk "github.com/coder/acp-go-sdk"

	acpdriver "github.com/aoagents/agent-orchestrator/backend/internal/adapters/chatdriver/acp"
	"github.com/aoagents/agent-orchestrator/backend/internal/domain"
	"github.com/aoagents/agent-orchestrator/backend/internal/ports"
)

type stubPlugin struct {
	bin string
}

func (p stubPlugin) ResolveBinary(context.Context) (string, error) { return p.bin, nil }
func (p stubPlugin) AuthStatus(context.Context) (ports.AgentAuthStatus, error) {
	return ports.AgentAuthStatusAuthorized, nil
}

func TestConfigureLaunchArgsAndDisableTools(t *testing.T) {
	if _, _, err := configure(context.Background(), acpdriver.LaunchConfig{DisableTools: true}); !errors.Is(err, ports.ErrChatCapabilityUnavailable) {
		t.Fatalf("DisableTools err = %v, want ErrChatCapabilityUnavailable", err)
	}

	args, env, err := configure(context.Background(), acpdriver.LaunchConfig{})
	if err != nil {
		t.Fatalf("configure() error = %v", err)
	}
	if !reflect.DeepEqual(args, []string{"acp", "--trust-workspace"}) {
		t.Fatalf("args = %v, want [acp --trust-workspace]", args)
	}
	if env != nil {
		t.Fatalf("env = %v, want nil", env)
	}

	args, _, err = configure(context.Background(), acpdriver.LaunchConfig{Model: " muse-ember-1.1 "})
	if err != nil {
		t.Fatalf("configure(model) error = %v", err)
	}
	if !reflect.DeepEqual(args, []string{"acp", "--trust-workspace", "--model", "muse-ember-1.1"}) {
		t.Fatalf("args = %v, want model flag", args)
	}
}

func TestSessionPreamble(t *testing.T) {
	if got := sessionPreamble(acpdriver.LaunchConfig{SystemPrompt: "   "}); got != nil {
		t.Fatalf("empty system prompt returned %v, want nil", got)
	}
	got := sessionPreamble(acpdriver.LaunchConfig{SystemPrompt: "  Follow repo rules.  "})
	want := []acpsdk.ContentBlock{acpdriver.StandingInstructionsBlock("Follow repo rules.")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("preamble = %#v, want %#v", got, want)
	}
}

func TestPermissionPolicy(t *testing.T) {
	edit := acpsdk.ToolKindEdit
	exec := acpsdk.ToolKindExecute
	allOptions := []acpsdk.PermissionOption{
		{OptionId: "allow-always", Kind: acpsdk.PermissionOptionKindAllowAlways},
		{OptionId: "allow-once", Kind: acpsdk.PermissionOptionKindAllowOnce},
		{OptionId: "reject-once", Kind: acpsdk.PermissionOptionKindRejectOnce},
	}
	persistentOnly := []acpsdk.PermissionOption{
		{OptionId: "allow-always", Kind: acpsdk.PermissionOptionKindAllowAlways},
		{OptionId: "reject-once", Kind: acpsdk.PermissionOptionKindRejectOnce},
	}

	tests := []struct {
		name        string
		mode        ports.PermissionMode
		kind        *acpsdk.ToolKind
		options     []acpsdk.PermissionOption
		wantID      acpsdk.PermissionOptionId
		wantHandled bool
	}{
		{"default parks edit", ports.PermissionModeDefault, &edit, allOptions, "", false},
		{"accept-edits allows file edit once", ports.PermissionModeAcceptEdits, &edit, allOptions, "allow-once", true},
		{"accept-edits parks shell exec", ports.PermissionModeAcceptEdits, &exec, allOptions, "", false},
		{"accept-edits parks unknown kind", ports.PermissionModeAcceptEdits, nil, allOptions, "", false},
		{"auto allows exec once", ports.PermissionModeAuto, &exec, allOptions, "allow-once", true},
		{"bypass allows exec once", ports.PermissionModeBypassPermissions, &exec, allOptions, "allow-once", true},
		{"never auto-grants persistent allow-always", ports.PermissionModeBypassPermissions, &exec, persistentOnly, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := acpsdk.RequestPermissionRequest{
				ToolCall: acpsdk.ToolCallUpdate{Kind: tt.kind},
				Options:  tt.options,
			}
			gotID, gotHandled := permissionPolicy(tt.mode, req)
			if gotID != tt.wantID || gotHandled != tt.wantHandled {
				t.Fatalf("permissionPolicy(%q) = (%q, %v), want (%q, %v)", tt.mode, gotID, gotHandled, tt.wantID, tt.wantHandled)
			}
		})
	}
}

func TestNewHarnessAndProbe(t *testing.T) {
	driver := New(stubPlugin{bin: "/usr/local/bin/muse"}, nil)
	if got := driver.Harness(); got != domain.HarnessMuse {
		t.Fatalf("Harness() = %q, want %q", got, domain.HarnessMuse)
	}
	caps, err := driver.Probe(context.Background())
	if err != nil {
		t.Fatalf("Probe() error = %v", err)
	}
	for _, cap := range []ports.ChatCapability{
		ports.ChatCapabilityStreaming,
		ports.ChatCapabilityTools,
		ports.ChatCapabilityApprovals,
		ports.ChatCapabilityInterrupt,
		ports.ChatCapabilityResume,
	} {
		if !caps[cap] {
			t.Fatalf("Probe() missing capability %q: %v", cap, caps)
		}
	}
}
