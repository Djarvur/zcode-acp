package acpfront_test

// The composed reproduction of the lost late answer (quick task 261128-sux,
// Task 1): an ordinary AskUserQuestion ask rendered as ONE form elicitation,
// answered LONG after the backend's auto-continue window, must still reach
// the backend with the picked option under the question text — and the
// bridge's reply to session/requestRuntimePreferences must be the reply that
// makes that possible (askUserQuestionAutoResolutionEnabled false), because
// the backend's window is on by default and the host's answer is where the
// host switches it off.
//
// Modeled numbers: 300 ms stands for the backend's 300 000 ms auto-continue
// window, and the 900 ms held answer stands for the 977 seconds the recorded
// 2026-11-28 incident card stayed open. The scripted Orca reply shape is read
// from the Orca source (orcaPickResponse's comment). Production stall
// budgets keep the no-progress watchdog out of the way here; the watchdog
// hold is Task 2's subject.

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/coder/acp-go-sdk"

	"github.com/Djarvur/zcode-acp/internal/acpfront"
	"github.com/Djarvur/zcode-acp/internal/acpport"
	"github.com/Djarvur/zcode-acp/internal/interact"
	"github.com/Djarvur/zcode-acp/internal/zcode"
	"github.com/Djarvur/zcode-acp/internal/zcode/fake"
)

// The ask wire scenario's fixed synthetic ids: sess_ask1 is the backend
// session, turn_ask1 the turn, tc_ask the AskUserQuestion tool call, and
// perm-ask-1 the broker's requestId (re-announced envelopes carry NEW wire
// ids — fake-N — while keeping this requestId).
const (
	askWireSessionID  = "sess_ask1"
	askWireTurnID     = "turn_ask1"
	askWireToolCallID = "tc_ask"
	askWireRequestID  = "perm-ask-1"
	askWirePrompt     = "Pick a release option"
	askWireQuestion   = "Ship the release?"
	askWirePicked     = "Ship it"
	askWireHeld       = "Hold"
	askWireToolName   = "AskUserQuestion"

	// askPrefsReverseID and askReverseID are the fake's deterministic wire
	// ids for the runtime-preferences reverse (create) and the ask reverse
	// (send) — the two reverse requests the transcript assertions read back.
	askPrefsReverseID = "fake-1"
	askReverseID      = "fake-2"

	// askAutoContinueMs models the backend's 300 000 ms auto-continue
	// window; askReverseTimeoutMs bounds the scripted reverse well past the
	// held answer; askLateAnswerHold models the 977 s the incident card
	// stayed open before the person picked an option.
	askAutoContinueMs  = 300
	askReverseTimeoutMs = 5000
	askLateAnswerHold  = 900 * time.Millisecond
)

// askFront is the composed loop plus the captured Front — the tests need the
// front's methods (NoteHumanWait in Task 2) beside the harness surfaces.
type askFront struct {
	*FrontHarness

	front *acpfront.Front
}

// askWireScenario builds the late-answer exchange in Go (the golden corpus
// enumerates the scenario directory, so composed scenarios are never
// fixture files): the create rule's runtime-preferences reverse carries the
// three-field expectation when expectPrefs is set, the send rule arms the
// ask reverse after the scheduled tool event, and turn.completed ends the
// scripted backend turn.
func askWireScenario(t *testing.T, toolName string, reverse *fake.Reverse, expectPrefs bool) *fake.Scenario {
	t.Helper()

	prefsExpectation := func() *fake.Reply {
		if !expectPrefs {
			return nil
		}

		return &fake.Reply{Result: json.RawMessage(
			`{"nativeSearchEnhancementsEnabled":false,"memoryEnabled":false,` +
				`"askUserQuestionAutoResolutionEnabled":false}`)}
	}

	create := fake.RequestRule{
		Method: zcode.MethodSessionCreate,
		Reply: &fake.Reply{Result: json.RawMessage(
			`{"session":{"sessionId":"` + askWireSessionID + `"},` +
				`"protocol":{"name":"ZCode Protocol","version":1}}`)},
		SideEffects: []fake.SideEffect{{
			Reverse: &fake.Reverse{
				Method:       zcode.MethodRequestRuntimePreferences,
				Params:       json.RawMessage(`{"sessionId":"` + askWireSessionID + `","scope":"runtime-materialization"}`),
				TimeoutMs:    askReverseTimeoutMs,
				ExpectAnswer: prefsExpectation(),
			},
		}},
	}

	subscribe := fake.RequestRule{
		Method: zcode.MethodSessionSubscribe,
		Reply: &fake.Reply{Result: json.RawMessage(
			`{"sessionId":"` + askWireSessionID + `","eventSeq":0,"events":[]}`)},
	}

	stop := fake.RequestRule{
		Method: zcode.MethodSessionStop,
		Reply:  &fake.Reply{Result: json.RawMessage(`{}`)},
	}

	toolEvent, err := json.Marshal(map[string]any{
		"type":    "tool.updated",
		"seq":     1,
		"turnId":  askWireTurnID,
		"payload": map[string]any{"kind": "scheduled", "toolCallId": askWireToolCallID, "toolName": toolName},
	})
	if err != nil {
		t.Fatalf("encode tool event: %v", err)
	}

	completed, err := json.Marshal(map[string]any{
		"type":         "turn.completed",
		"seq":          2,
		"turnId":       askWireTurnID,
		"deliveryKind": "desktop-continuous",
	})
	if err != nil {
		t.Fatalf("encode turn.completed: %v", err)
	}

	patch, err := json.Marshal(map[string]any{
		"patch":     map[string]any{"status": "running"},
		"reason":    "prompt_started",
		"revision":  1,
		"scope":     "session",
		"sessionId": askWireSessionID,
		"type":      "state.updated",
	})
	if err != nil {
		t.Fatalf("encode state patch: %v", err)
	}

	send := fake.RequestRule{
		Method: zcode.MethodSessionSend,
		Reply: &fake.Reply{Result: json.RawMessage(
			`{"accepted":true,"sessionId":"` + askWireSessionID + `","stateRevision":1}`)},
		SideEffects: []fake.SideEffect{
			{Emit: &fake.Emit{Method: zcode.MethodStateUpdated, Params: patch}},
			{Emit: &fake.Emit{Method: zcode.MethodSessionEvent, Params: toolEvent}},
			{Reverse: reverse},
			{Emit: &fake.Emit{Method: zcode.MethodSessionEvent, Params: completed}},
		},
	}

	messages := fake.RequestRule{
		Method: zcode.MethodSessionMessages,
		Reply: &fake.Reply{Result: json.RawMessage(`{"messages":[{"info":{` +
			`"role":"assistant","messageId":"msg_ask1","sessionId":"` + askWireSessionID + `"},` +
			`"parts":[{"messageId":"msg_ask1","partId":"part_ask1","sessionId":"` +
			askWireSessionID + `","type":"text","content":{"type":"text","text":"ok"}}]}],` +
			`"sessionId":"` + askWireSessionID + `"}`)},
	}

	return &fake.Scenario{
		Name:      "ask-late-answer",
		OnRequest: []fake.RequestRule{create, subscribe, stop, send, messages},
		UnknownMethod: &fake.Reply{Error: &zcode.WireError{
			Code:    zcode.CodeMethodNotFound,
			Message: "MethodNotFound",
		}},
		EOFDrainMs: 50,
	}
}

// askWireReverse builds the ordinary AskUserQuestion ask the backend's
// broker sends: one question with two equal value/label options, the
// auto-continue model armed at the modeled window, the broker's re-announce
// schedule, and the expected late accept keyed by the question text.
func askWireReverse(t *testing.T) *fake.Reverse {
	t.Helper()

	params, err := json.Marshal(map[string]any{
		"requestId":  askWireRequestID,
		"sessionId":  askWireSessionID,
		"turnId":     askWireTurnID,
		"toolCallId": askWireToolCallID,
		"toolName":   askWireToolName,
		"prompt":     askWirePrompt,
		"questions": []map[string]any{{
			"question": askWireQuestion,
			"header":   "Release",
			"options": []map[string]string{
				{"value": askWirePicked, "label": askWirePicked},
				{"value": askWireHeld, "label": askWireHeld},
			},
		}},
		"schema": map[string]any{"toolName": askWireToolName},
	})
	if err != nil {
		t.Fatalf("encode ask params: %v", err)
	}

	return &fake.Reverse{
		Method:              "interaction/requestUserInput",
		Params:              params,
		TimeoutMs:           askReverseTimeoutMs,
		AskAutoResolutionMs: askAutoContinueMs,
		Reannounce:          &fake.Reannounce{Count: 20, IntervalMs: 50},
		ExpectAnswer: &fake.Reply{Result: json.RawMessage(`{"action":"accept","content":{` +
			`"answers":{"` + askWireQuestion + `":"` + askWirePicked + `"}}}`)},
	}
}

// orcaPickResponse builds the reply the installed Orca build sends for a
// picked choice, as read from the Orca source
// (../orca src/main/acp/requests/acp-form-elicitation.ts lines 68 to 92 and
// 203 to 259): the reply is an accept whose content maps each form property
// name to the picked choice's const (the value string), one entry per
// answered question.
func orcaPickResponse(picks map[string]string) acp.CreateElicitationResponse {
	content := make(map[string]acp.ElicitationContentValue, len(picks))
	for key, value := range picks {
		content[key] = acp.NewElicitationContentValueString(value)
	}

	return acp.CreateElicitationResponse{
		Accept: &acp.CreateElicitationAccept{Content: content},
	}
}

// hostReplyTo returns the result object of the first host→fake transcript
// line whose JSON carries the given id as its id member, decoded into a map
// — the reply bytes the bridge actually wrote on the back leg.
func hostReplyTo(t *testing.T, tr fake.Transcript, id string) map[string]any {
	t.Helper()

	for _, line := range tr.Lines {
		if line.Dir != fake.DirIn {
			continue
		}

		var frame map[string]any
		if err := json.Unmarshal([]byte(line.JSON), &frame); err != nil {
			continue
		}

		if got, _ := frame["id"].(string); got == id {
			result, _ := frame["result"].(map[string]any)

			return result
		}
	}

	t.Fatalf("no host→fake reply carrying id %s on the transcript", id)

	return nil
}

// transcriptNoteCount counts the transcript's note lines containing marker.
func transcriptNoteCount(tr fake.Transcript, marker string) int {
	n := 0

	for _, line := range tr.Lines {
		if line.Dir == fake.DirNote && strings.Contains(line.JSON, marker) {
			n++
		}
	}

	return n
}

// transcriptFrameCount counts the transcript's lines of the given direction
// containing needle (directions are compared with if statements, never a
// switch on a direction value).
func transcriptFrameCount(tr fake.Transcript, dir fake.Dir, needle string) int {
	n := 0

	for _, line := range tr.Lines {
		if dir == fake.DirIn && line.Dir == fake.DirIn && strings.Contains(line.JSON, needle) {
			n++
		}

		if dir == fake.DirOut && line.Dir == fake.DirOut && strings.Contains(line.JSON, needle) {
			n++
		}

		if dir == fake.DirNote && line.Dir == fake.DirNote && strings.Contains(line.JSON, needle) {
			n++
		}
	}

	return n
}

// newAskFront composes the full loop the way the binary does: the Front over
// the conn, then — after ComposeFront returns and before the first frame —
// the Responder built over the front's permission bridge and the user-input
// asker over the agent-side connection, assigned to conn.OnRequest exactly
// as cmd/zcode-acp/main.go's run does when it calls wireResponder. A
// positive stallBase arms the no-progress watchdog over the two budgets.
func newAskFront(t *testing.T, sc *fake.Scenario, stallBase, stallTool time.Duration) *askFront {
	t.Helper()

	var (
		front *acpfront.Front
		conn  *zcode.Conn
	)

	opts := []acpfront.Option{acpfront.WithVersion("0.0.0-dev")}
	if stallBase > 0 {
		opts = append(opts, acpfront.WithTurnStallTimeout(stallBase, stallTool))
	}

	h := ComposeFront(t, sc, func(c *zcode.Conn) acp.Agent {
		front = acpfront.New(c, opts...)
		conn = c

		return acpport.NewAgent(front)
	})

	responder := interact.NewResponder(
		interact.WithPermissionForwarder(interact.NewPermissionBridge(front.PermissionForward()).Forward),
		interact.WithUserInputAsker(acpport.NewUserInputAsker(h.AgentConn().CreateElicitation)),
	)
	conn.OnRequest = responder.Serve

	return &askFront{FrontHarness: h, front: front}
}

// promptResult carries the SDK prompt outcome across the goroutine boundary.
type promptResult struct {
	resp acp.PromptResponse
	err  error
}

// lateAnswerPrompt scripts the elicitation reply with the given hold,
// initializes, opens a session, and runs the prompt on a goroutine whose SDK
// result it waits for under the exchange context. After the result arrives
// it waits the full hold again before the transcript is read: at HEAD the
// prompt returns early while the scripted answer is still pending, so the
// wait guarantees the late answer is always sent — and at HEAD the
// transcript shows it arriving after the auto-continued note. It returns the
// prompt response, the captured elicitation asks, and the transcript with
// the fake's error.
func lateAnswerPrompt(
	ctx context.Context, t *testing.T, h *askFront, delay time.Duration,
) (acp.PromptResponse, error, []acp.CreateElicitationRequest, fake.Transcript, error) {
	t.Helper()

	h.rec.SetElicitationScript(ElicitationScript{
		Response: orcaPickResponse(map[string]string{"q1": askWirePicked}),
		Delay:    delay,
	})

	if _, err := h.client.Initialize(ctx, acp.InitializeRequest{ProtocolVersion: 1}); err != nil {
		t.Fatalf("initialize: %v", err)
	}

	sid := openPermissionSession(ctx, t, h.FrontHarness)

	done := make(chan promptResult, 1)

	go func() {
		resp, err := h.client.Prompt(ctx, acp.PromptRequest{
			SessionId: acp.SessionId(sid),
			Prompt:    []acp.ContentBlock{acp.TextBlock(askWirePrompt)},
		})
		done <- promptResult{resp: resp, err: err}
	}()

	var got promptResult

	select {
	case got = <-done:
	case <-ctx.Done():
		t.Fatalf("prompt did not return: %v", ctx.Err())

		return acp.PromptResponse{}, ctx.Err(), nil, fake.Transcript{}, ctx.Err()
	}

	time.Sleep(delay)

	tr, serveErr := h.Transcript(t)

	return got.resp, got.err, h.rec.ElicitationAsks(), tr, serveErr
}

// assertAskElicitationShape checks the one captured elicitation ask: a form,
// scoped to the backend session, carrying the prompt as its message.
func assertAskElicitationShape(t *testing.T, asks []acp.CreateElicitationRequest) {
	t.Helper()

	if len(asks) != 1 {
		t.Fatalf("captured elicitation asks = %d, want exactly 1 (ONE form per ask)", len(asks))
	}

	ask := asks[0]

	if ask.Form == nil {
		t.Fatal("captured elicitation ask carries no form")
	}

	if string(ask.Form.Session.SessionId) != askWireSessionID {
		t.Fatalf("elicitation form sessionId = %q, want %q (the backend session id)",
			ask.Form.Session.SessionId, askWireSessionID)
	}

	if ask.Form.Message != askWirePrompt {
		t.Fatalf("elicitation form message = %q, want the prompt %q", ask.Form.Message, askWirePrompt)
	}
}

// TestRuntimePreferencesAnswerDisablesAskAutoContinue locks the reply this
// plan is about: the bridge's answer to the runtime-preferences reverse
// carries askUserQuestionAutoResolutionEnabled false, and the scripted
// three-field expectation is satisfied — the backend exchange is clean.
func TestRuntimePreferencesAnswerDisablesAskAutoContinue(t *testing.T) {
	h := newAskFront(t, askWireScenario(t, askWireToolName, askWireReverse(t), true), 0, 0)

	ctx, cancel := h.ExchangeCtx()
	defer cancel()

	_, _, _, tr, serveErr := lateAnswerPrompt(ctx, t, h, 0)

	if serveErr != nil {
		t.Fatalf("the backend exchange is not clean: %v", serveErr)
	}

	reply := hostReplyTo(t, tr, askPrefsReverseID)

	if off, _ := reply["askUserQuestionAutoResolutionEnabled"].(bool); !off {
		t.Fatalf("runtime-preferences reply = %v, want askUserQuestionAutoResolutionEnabled false", reply)
	}
}

// TestLateAnswerToQuestionReachesBackend is the reproduction: a question
// answered three times past the modeled auto-continue window still reaches
// the backend with the picked option under the question text, and the
// backend exchange is clean.
func TestLateAnswerToQuestionReachesBackend(t *testing.T) {
	h := newAskFront(t, askWireScenario(t, askWireToolName, askWireReverse(t), false), 0, 0)

	ctx, cancel := h.ExchangeCtx()
	defer cancel()

	resp, promptErr, asks, tr, serveErr := lateAnswerPrompt(ctx, t, h, askLateAnswerHold)

	if got := transcriptNoteCount(tr, fake.NoteAskAutoContinued); got != 0 {
		t.Fatalf("the backend auto-continued the question before the answer arrived: %d note lines", got)
	}

	if got := transcriptNoteCount(tr, askReverseID+" unanswered"); got != 0 {
		t.Fatalf("the ask's own reverse recorded %d unanswered note(s)", got)
	}

	if serveErr != nil {
		t.Fatalf("the backend exchange is not clean: %v", serveErr)
	}

	if promptErr != nil {
		t.Fatalf("prompt error = %v, want nil", promptErr)
	}

	if resp.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("stopReason = %q, want end_turn", resp.StopReason)
	}

	reply := hostReplyTo(t, tr, askReverseID)

	want := map[string]any{
		"action": "accept",
		"content": map[string]any{
			"answers": map[string]any{askWireQuestion: askWirePicked},
		},
	}

	if !reflect.DeepEqual(reply, want) {
		t.Fatalf("ask reply on the back leg = %v, want %v", reply, want)
	}

	assertAskElicitationShape(t, asks)
}
