package acpfront_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/coder/acp-go-sdk"

	"github.com/Djarvur/zcode-acp/internal/acpfront"
	"github.com/Djarvur/zcode-acp/internal/acpport"
	"github.com/Djarvur/zcode-acp/internal/zcode"
)

// availableCommand is the client-side reading of one catalog item: its name
// and its optional input hint.
type availableCommand struct {
	Name  string `json:"name"`
	Input *struct {
		Hint string `json:"hint"`
	} `json:"input"`
}

// TestSessionResumeEmitsCommandCatalog — the resume-arm counterpart of
// TestSessionNewEmitsCommandCatalog (CAT-01/CAT-03). The wrapper advertises
// sessionCapabilities.resume, so a client restores a previously started chat
// through session/resume, and that path must deliver the slash-command
// catalog too: exactly ONE available_commands_update addressed to the
// resumed id after each successful resume, none after a refused one. The
// v0.21.0 locks drive session/new only, which is what they miss.
//
// Frames are counted the way the client's reader counts them (as read in its
// source): only frames that arrive after its first session/resume request and
// whose decoded sessionId equals the resumed id. The session/new emission
// predates that request, so it never counts.
func TestSessionResumeEmitsCommandCatalog(t *testing.T) {
	h := newResumeCatalogFront(t)

	ctx, cancel := h.ExchangeCtx()
	defer cancel()

	sessionID := openResumableCatalogSession(ctx, t, h)

	frames := resumeCatalogFrames(ctx, t, h, sessionID)
	if len(frames) != 1 {
		t.Fatalf("after one resume the client collected %d catalog frames addressed to %s, want exactly ONE",
			len(frames), sessionID)
	}

	assertResumeCatalogItems(t, frames[0])

	// A resume the front refuses (a relative cwd) emits no catalog frame:
	// the count stays at exactly one.
	if _, err := h.client.ResumeSession(ctx, acp.ResumeSessionRequest{
		SessionId: acp.SessionId(sessionID),
		Cwd:       "relative/resume-cwd",
	}); err == nil {
		t.Fatal("a relative-cwd session/resume must be refused, got success")
	}

	frames = catalogFramesSinceFirstResume(t, h.ACPLines(), sessionID)
	if len(frames) != 1 {
		t.Fatalf("after a refused resume the client collected %d catalog frames, want the count unchanged at exactly 1",
			len(frames))
	}

	// A second successful resume emits exactly one more frame.
	frames = resumeCatalogFrames(ctx, t, h, sessionID)
	if len(frames) != 2 {
		t.Fatalf("after two resumes the client collected %d catalog frames, want exactly 2 (one per successful resume)",
			len(frames))
	}
}

// newResumeCatalogFront composes the loop the resume arm rides: the
// session-lifecycle corpus row (its session/create and session/resume rules
// answer the same id, sess_fix1) behind a front bound to the catalog fixture,
// wrapped through the adapter exactly as the session/new catalog lock does.
func newResumeCatalogFront(t *testing.T) *FrontHarness {
	t.Helper()

	sc := mustLoadScenario(t, "session-lifecycle")

	return ComposeFront(t, sc, func(conn *zcode.Conn) acp.Agent {
		front := acpfront.New(conn,
			acpfront.WithVersion("0.0.0-dev"),
			acpfront.WithCatalogRoots("testdata/catalog"),
		)

		return acpport.NewAgent(front)
	})
}

// openResumableCatalogSession performs the client's setup up to its first
// open: initialize — failing when the resume opt-in is not advertised, since
// only a client that observes it restores through session/resume — then
// session/new on a temp cwd. It returns the opened id.
func openResumableCatalogSession(ctx context.Context, t *testing.T, h *FrontHarness) string {
	t.Helper()

	initResp, err := h.client.Initialize(ctx, acp.InitializeRequest{ProtocolVersion: 1})
	if err != nil {
		t.Fatalf("initialize: %v", err)
	}

	if initResp.AgentCapabilities.SessionCapabilities.Resume == nil {
		t.Fatal("sessionCapabilities.resume is not advertised: the client would not restore through session/resume")
	}

	return newLifecycleSession(ctx, t, h)
}

// resumeCatalogFrames resumes the session once on a temp cwd and returns the
// catalog frames the client's reader counts since its first session/resume
// request.
func resumeCatalogFrames(ctx context.Context, t *testing.T, h *FrontHarness, sessionID string) []string {
	t.Helper()

	if _, err := h.client.ResumeSession(ctx, acp.ResumeSessionRequest{
		SessionId: acp.SessionId(sessionID),
		Cwd:       t.TempDir(),
	}); err != nil {
		t.Fatalf("session/resume %s: %v", sessionID, err)
	}

	return catalogFramesSinceFirstResume(t, h.ACPLines(), sessionID)
}

// catalogFramesSinceFirstResume models the client's reader on the raw ACP
// tee: it takes the FIRST outbound session/resume request as the boundary and
// returns every inbound catalog frame recorded after it whose decoded
// params.sessionId equals the resumed id. The session/new emission predates
// the request, so it never counts.
func catalogFramesSinceFirstResume(t *testing.T, lines []TeeLine, sessionID string) []string {
	t.Helper()

	firstResume := teeLineIndex(t, lines, "out", `"method":"session/resume"`, "session/resume request")

	candidates := catalogUpdateLines(lines[firstResume+1:], "")
	frames := make([]string, 0, len(candidates))
	for _, line := range candidates {
		if catalogFrameSessionID(t, line) == sessionID {
			frames = append(frames, line)
		}
	}

	return frames
}

// catalogFrameSessionID decodes the session id a session/update line is
// addressed to — the field the client matches a frame by.
func catalogFrameSessionID(t *testing.T, line string) string {
	t.Helper()

	var frame struct {
		Params struct {
			SessionID string `json:"sessionId"`
		} `json:"params"`
	}

	if err := json.Unmarshal([]byte(line), &frame); err != nil {
		t.Fatalf("decode the catalog frame's session id: %v (%s)", err, line)
	}

	return frame.Params.SessionID
}

// assertResumeCatalogItems decodes one resume catalog frame's update and
// requires it to carry the scanned catalog: the available_commands_update
// variant, at least one skill (a name ending in -tools) and the /model entry
// whose input hint is the selector placeholder.
func assertResumeCatalogItems(t *testing.T, frame string) {
	t.Helper()

	// The expected values sit in ONE const block: goconst is package-wide,
	// and a repeated literal here would flag the neighbouring test files.
	const (
		wantUpdate = "available_commands_update"
		wantModel  = "model"
		wantHint   = "<selector>"
	)

	var decoded struct {
		Params struct {
			Update struct {
				SessionUpdate     string             `json:"sessionUpdate"`
				AvailableCommands []availableCommand `json:"availableCommands"`
			} `json:"update"`
		} `json:"params"`
	}

	if err := json.Unmarshal([]byte(frame), &decoded); err != nil {
		t.Fatalf("decode the resume catalog frame: %v (%s)", err, frame)
	}

	update := decoded.Params.Update
	if update.SessionUpdate != wantUpdate {
		t.Fatalf("the resume catalog frame's sessionUpdate = %q, want %q", update.SessionUpdate, wantUpdate)
	}

	hasSkill := slices.ContainsFunc(update.AvailableCommands, func(cmd availableCommand) bool {
		return strings.HasSuffix(cmd.Name, "-tools")
	})
	if !hasSkill {
		t.Fatalf("the resume catalog frame carries no skill whose name ends in -tools: %s", frame)
	}

	model, ok := findCommand(update.AvailableCommands, wantModel)
	if !ok || model.Input == nil || model.Input.Hint != wantHint {
		t.Fatalf("the resume catalog frame's %q entry = %+v, want the hint %q", wantModel, model, wantHint)
	}
}

// findCommand returns the catalog item with the given name.
func findCommand(commands []availableCommand, name string) (availableCommand, bool) {
	for _, cmd := range commands {
		if cmd.Name == name {
			return cmd, true
		}
	}

	return availableCommand{}, false
}
