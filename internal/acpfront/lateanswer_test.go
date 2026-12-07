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
	askAutoContinueMs   = 300
	askReverseTimeoutMs = 5000
	askLateAnswerHold   = 900 * time.Millisecond

	// The wire-key literals the scripted params maps carry (goconst: each
	// repeated spelling extracts to one source).
	askWireKeyType      = "type"
	askWireKeyTurnID    = "turnId"
	askWireKeyToolName  = "toolName"
	askWireKeySessionID = "sessionId"
	askWireScopeSession = "session"

	// The wire-key and value literals the ask params and the reply-shape
	// maps carry across the ask and plan-approval scenarios.
	askWireKeyToolCallID = "toolCallId"
	askWireKeyValue      = "value"
	askWireKeyOptions    = "options"
	askWireKeyLabel      = "label"
	askWireKeyAction     = "action"
	askWireKeyContent    = "content"
	askWireKeyAnswers    = "answers"
	askWireAccept        = "accept"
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

	return &fake.Scenario{
		Name: "ask-late-answer",
		OnRequest: []fake.RequestRule{
			askCreateRule(expectPrefs),
			askSubscribeRule(),
			askStopRule(),
			askSendRule(t, toolName, reverse),
			askMessagesRule(),
		},
		UnknownMethod: &fake.Reply{Error: &zcode.WireError{
			Code:    zcode.CodeMethodNotFound,
			Message: fakeMethodNotFound,
		}},
		EOFDrainMs: 50,
	}
}

// askCreateRule is the create rule: the session/protocol reply plus the
// runtime-preferences reverse, carrying the three-field expectation when
// expectPrefs is set and none otherwise.
func askCreateRule(expectPrefs bool) fake.RequestRule {
	expectation := func() *fake.Reply {
		if !expectPrefs {
			return nil
		}

		return &fake.Reply{Result: json.RawMessage(
			`{"nativeSearchEnhancementsEnabled":false,"memoryEnabled":false,` +
				`"askUserQuestionAutoResolutionEnabled":false}`)}
	}

	return fake.RequestRule{
		Method: zcode.MethodSessionCreate,
		Reply: &fake.Reply{Result: json.RawMessage(
			`{"session":{"sessionId":"` + askWireSessionID + `"},` +
				`"protocol":{"name":"ZCode Protocol","version":1}}`)},
		SideEffects: []fake.SideEffect{{
			Reverse: &fake.Reverse{
				Method: zcode.MethodRequestRuntimePreferences,
				Params: json.RawMessage(`{"` + askWireKeySessionID + `":"` + askWireSessionID +
					`","scope":"runtime-materialization"}`),
				TimeoutMs:    askReverseTimeoutMs,
				ExpectAnswer: expectation(),
			},
		}},
	}
}

// askSubscribeRule answers session/subscribe with an empty event list.
func askSubscribeRule() fake.RequestRule {
	return fake.RequestRule{
		Method: zcode.MethodSessionSubscribe,
		Reply: &fake.Reply{Result: json.RawMessage(
			`{"` + askWireKeySessionID + `":"` + askWireSessionID + `","eventSeq":0,"events":[]}`)},
	}
}

// askStopRule answers session/stop with an empty object, so a watchdog stop
// is answered rather than refused.
func askStopRule() fake.RequestRule {
	return fake.RequestRule{
		Method: zcode.MethodSessionStop,
		Reply:  &fake.Reply{Result: json.RawMessage(`{}`)},
	}
}

// askSendAck is the accepted send ack reply shared by the send rules.
func askSendAck() *fake.Reply {
	return &fake.Reply{Result: json.RawMessage(
		`{"accepted":true,"` + askWireKeySessionID + `":"` + askWireSessionID + `","stateRevision":1}`)}
}

// askSendRule is the send rule: the accepted ack plus the ordered side
// effects — the running state patch, the scheduled tool event, the given
// reverse, and turn.completed ends the scripted backend turn.
func askSendRule(t *testing.T, toolName string, reverse *fake.Reverse) fake.RequestRule {
	t.Helper()

	return fake.RequestRule{
		Method: zcode.MethodSessionSend,
		Reply:  askSendAck(),
		SideEffects: []fake.SideEffect{
			{Emit: &fake.Emit{Method: zcode.MethodStateUpdated, Params: askStatePatch(t)}},
			{Emit: &fake.Emit{Method: zcode.MethodSessionEvent, Params: askToolEvent(t, toolName)}},
			{Reverse: reverse},
			{Emit: &fake.Emit{Method: zcode.MethodSessionEvent, Params: askTurnCompleted(t)}},
		},
	}
}

// askMessagesReply is the poll surface's stable reply: one assistant text ok.
func askMessagesReply() *fake.Reply {
	return &fake.Reply{Result: json.RawMessage(`{"messages":[{"info":{"role":"assistant",` +
		`"messageId":"msg_ask1","` + askWireKeySessionID + `":"` + askWireSessionID + `"},` +
		`"parts":[{"messageId":"msg_ask1","partId":"part_ask1","` + askWireKeySessionID +
		`":"` + askWireSessionID + `","type":"text","content":{"type":"text","text":"ok"}}]}],` +
		`"` + askWireKeySessionID + `":"` + askWireSessionID + `"}`)}
}

// askMessagesRule is one session/messages poll rule answering the stable
// reply.
func askMessagesRule() fake.RequestRule {
	return fake.RequestRule{
		Method: zcode.MethodSessionMessages,
		Reply:  askMessagesReply(),
	}
}

// askStatePatch is the running state.updated patch the send rule emits first.
func askStatePatch(t *testing.T) json.RawMessage {
	t.Helper()

	patch, err := json.Marshal(map[string]any{
		"patch":             map[string]any{"status": "running"},
		"reason":            "prompt_started",
		"revision":          1,
		"scope":             askWireScopeSession,
		askWireKeySessionID: askWireSessionID,
		askWireKeyType:      "state.updated",
	})
	if err != nil {
		t.Fatalf("encode state patch: %v", err)
	}

	return patch
}

// askToolEvent is the session/event tool.updated envelope marking the ask's
// tool call scheduled.
func askToolEvent(t *testing.T, toolName string) json.RawMessage {
	t.Helper()

	event, err := json.Marshal(map[string]any{
		askWireKeyType:   "tool.updated",
		"seq":            1,
		askWireKeyTurnID: askWireTurnID,
		"payload": map[string]any{
			"kind":               "scheduled",
			askWireKeyToolCallID: askWireToolCallID,
			askWireKeyToolName:   toolName,
		},
	})
	if err != nil {
		t.Fatalf("encode tool event: %v", err)
	}

	return event
}

// askTurnCompleted is the session/event turn.completed envelope ending the
// scripted backend turn.
func askTurnCompleted(t *testing.T) json.RawMessage {
	t.Helper()

	event, err := json.Marshal(map[string]any{
		askWireKeyType:   "turn.completed",
		"seq":            2,
		askWireKeyTurnID: askWireTurnID,
		"deliveryKind":   "desktop-continuous",
	})
	if err != nil {
		t.Fatalf("encode turn.completed: %v", err)
	}

	return event
}

// askWireReverse builds the ordinary AskUserQuestion ask the backend's
// broker sends: one question with two equal value/label options, the
// auto-continue model armed at the modeled window, the broker's re-announce
// schedule, and the expected late accept keyed by the question text.
func askWireReverse(t *testing.T) *fake.Reverse {
	t.Helper()

	params, err := json.Marshal(map[string]any{
		"requestId":          askWireRequestID,
		askWireKeySessionID:  askWireSessionID,
		askWireKeyTurnID:     askWireTurnID,
		askWireKeyToolCallID: askWireToolCallID,
		askWireKeyToolName:   askWireToolName,
		"prompt":             askWirePrompt,
		"questions": []map[string]any{{
			"question": askWireQuestion,
			"header":   "Release",
			askWireKeyOptions: []map[string]string{
				{askWireKeyValue: askWirePicked, askWireKeyLabel: askWirePicked},
				{askWireKeyValue: askWireHeld, askWireKeyLabel: askWireHeld},
			},
		}},
		"schema": map[string]any{askWireKeyToolName: askWireToolName},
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
		// The human-wait observer, exactly as wireResponder composes it: a
		// primary requestUserInput dispatch reports its span on the
		// session's turn machine.
		interact.WithUserInputWaitObserver(front.NoteHumanWait),
	)
	conn.OnRequest = responder.Serve

	return &askFront{FrontHarness: h, front: front}
}

// promptResult carries the SDK prompt outcome across the goroutine boundary.
type promptResult struct {
	resp acp.PromptResponse
	err  error
}

// lateAnswerRun is everything one scripted late-answer prompt produces: the
// SDK prompt response and its error, the captured elicitation asks, and the
// back-leg transcript with the fake's error.
type lateAnswerRun struct {
	resp      acp.PromptResponse
	promptErr error
	asks      []acp.CreateElicitationRequest
	tr        fake.Transcript
	serveErr  error
}

// lateAnswerPrompt scripts the elicitation reply (the given response and
// hold), initializes, opens a session, and runs the prompt on a goroutine
// whose SDK result it waits for under the exchange context. After the result
// arrives it waits the full hold again before the transcript is read: at
// HEAD the prompt returns early while the scripted answer is still pending,
// so the wait guarantees the late answer is always sent — and at HEAD the
// transcript shows it arriving after the auto-continued note.
func lateAnswerPrompt(
	ctx context.Context, t *testing.T, h *askFront, response acp.CreateElicitationResponse, delay time.Duration,
) lateAnswerRun {
	t.Helper()

	h.rec.SetElicitationScript(ElicitationScript{
		Response: response,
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
	}

	time.Sleep(delay)

	tr, serveErr := h.Transcript(t)

	return lateAnswerRun{
		resp:      got.resp,
		promptErr: got.err,
		asks:      h.rec.ElicitationAsks(),
		tr:        tr,
		serveErr:  serveErr,
	}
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

	run := lateAnswerPrompt(ctx, t, h, orcaPickResponse(map[string]string{"q1": askWirePicked}), 0)

	if run.serveErr != nil {
		t.Fatalf("the backend exchange is not clean: %v", run.serveErr)
	}

	if got := transcriptFrameCount(run.tr, fake.DirIn, askPrefsReverseID); got != 1 {
		t.Fatalf("host→fake frames carrying %s = %d, want exactly 1 (ONE prefs reply)", askPrefsReverseID, got)
	}

	reply := hostReplyTo(t, run.tr, askPrefsReverseID)

	off, present := reply["askUserQuestionAutoResolutionEnabled"].(bool)
	if !present || off {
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

	run := lateAnswerPrompt(ctx, t, h, orcaPickResponse(map[string]string{"q1": askWirePicked}), askLateAnswerHold)

	if got := transcriptNoteCount(run.tr, fake.NoteAskAutoContinued); got != 0 {
		t.Fatalf("the backend auto-continued the question before the answer arrived: %d note lines", got)
	}

	if got := transcriptNoteCount(run.tr, askReverseID+" unanswered"); got != 0 {
		t.Fatalf("the ask's own reverse recorded %d unanswered note(s)", got)
	}

	if run.serveErr != nil {
		t.Fatalf("the backend exchange is not clean: %v", run.serveErr)
	}

	if run.promptErr != nil {
		t.Fatalf("prompt error = %v, want nil", run.promptErr)
	}

	if run.resp.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("stopReason = %q, want end_turn", run.resp.StopReason)
	}

	reply := hostReplyTo(t, run.tr, askReverseID)

	want := map[string]any{
		askWireKeyAction: askWireAccept,
		askWireKeyContent: map[string]any{
			askWireKeyAnswers: map[string]any{askWireQuestion: askWirePicked},
		},
	}

	if !reflect.DeepEqual(reply, want) {
		t.Fatalf("ask reply on the back leg = %v, want %v", reply, want)
	}

	assertAskElicitationShape(t, run.asks)
}

// The hold budgets of Task 2: the composed turn that waits on the person
// runs the no-progress watchdog at 350 ms base and 700 ms with the ask's
// tool active, while the scripted answer is held 900 ms after it reaches
// the client. The plan's drafted 150/300 ms pair is unreachable on this
// fake: a reverse side effect blocks its rule's reply, so the ask cannot
// arm on the send rule (the ack would land past the whole ask window and
// the terminal would resolve the turn before the watchdog armed), and the
// earliest post-ack arming trigger is the first messages poll, whose tick
// sits at the watcher's production 500 ms cadence — the arming budget must
// exceed it. 700 ms gives the arming (poll tick, ~500 ms after the ack)
// 200 ms of margin before the first expiry, the suite's usual discipline.
const (
	holdStallBudget     = 350 * time.Millisecond
	holdStallToolBudget = 700 * time.Millisecond

	// holdPollResetDelayMs delays the first poll's reply past the RED stall
	// (~ack + 700 ms): the first-sight messages progress must not shield
	// the deadline the pending ask is supposed to outlive.
	holdPollResetDelayMs = 400
)

// askHoldScenario is Task 2's hold variant of the ask exchange. The send
// rule answers its ack right behind the running patch and the scheduled
// tool event; the FIRST messages poll arms the scripted ask (its side
// effects precede its reply) and — once the reverse resolves — writes the
// turn.completed terminal, so the backend turn ends only when the person's
// answer has been relayed. The arming MUST sit behind the send ack: a
// reverse side effect blocks its rule's reply, so a reverse on the send
// rule would delay the ack past the whole ask window, the terminal would
// resolve the turn before the watchdog ever armed, and neither the stall
// (RED) nor the hold (GREEN) could be observed.
func askHoldScenario(t *testing.T, reverse *fake.Reverse) *fake.Scenario {
	t.Helper()

	return &fake.Scenario{
		Name: "ask-hold",
		OnRequest: []fake.RequestRule{
			askCreateRule(false),
			askSubscribeRule(),
			askStopRule(),
			askHoldSendRule(t),
			askHoldPollRule(t, reverse),
			askMessagesRule(),
		},
		UnknownMethod: &fake.Reply{Error: &zcode.WireError{
			Code:    zcode.CodeMethodNotFound,
			Message: fakeMethodNotFound,
		}},
		EOFDrainMs: 50,
	}
}

// askHoldSendRule is the hold exchange's send rule: the accepted ack right
// behind the running patch and the scheduled tool event — the machine is
// running with the ask's tool active well before the ask arms.
func askHoldSendRule(t *testing.T) fake.RequestRule {
	t.Helper()

	return fake.RequestRule{
		Method: zcode.MethodSessionSend,
		Reply:  askSendAck(),
		SideEffects: []fake.SideEffect{
			{Emit: &fake.Emit{Method: zcode.MethodStateUpdated, Params: askStatePatch(t)}},
			{Emit: &fake.Emit{Method: zcode.MethodSessionEvent, Params: askToolEvent(t, askWireToolName)}},
		},
	}
}

// askHoldPollRule is the first poll: its side effects arm the scripted ask
// and, once the reverse resolves, write the turn.completed terminal; its
// delayed stable reply lands past the RED stall so the first-sight
// messages progress cannot move the deadline the ask must outlive.
func askHoldPollRule(t *testing.T, reverse *fake.Reverse) fake.RequestRule {
	t.Helper()

	return fake.RequestRule{
		Method:  zcode.MethodSessionMessages,
		Times:   1,
		DelayMs: holdPollResetDelayMs,
		Reply:   askMessagesReply(),
		SideEffects: []fake.SideEffect{
			{Reverse: reverse},
			{Emit: &fake.Emit{Method: zcode.MethodSessionEvent, Params: askTurnCompleted(t)}},
		},
	}
}

// TestTurnWaitsForHumanAnswerBeyondStallBudget is Task 2's composed lock:
// a question answered 900 ms after it reaches the client — past a stall
// budget (700 ms with the ask's tool active) that would stop a silent turn
// — still completes its turn with end_turn, with no session/stop on the
// back leg; a foreground turn waiting on a person is stopped by neither
// the watchdog nor anything else while the ask is pending.
func TestTurnWaitsForHumanAnswerBeyondStallBudget(t *testing.T) {
	h := newAskFront(t, askHoldScenario(t, askWireReverse(t)),
		holdStallBudget, holdStallToolBudget)

	// A note naming a session the front holds no machine for is dropped
	// without effect — the registry is the only path a note may take.
	h.front.NoteHumanWait("sess_nobody", askWireRequestID, true)

	ctx, cancel := h.ExchangeCtx()
	defer cancel()

	run := lateAnswerPrompt(ctx, t, h, orcaPickResponse(map[string]string{"q1": askWirePicked}), askLateAnswerHold)

	if run.promptErr != nil || run.resp.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("the turn was stopped while the person had not answered: err=%v stopReason=%q",
			run.promptErr, run.resp.StopReason)
	}

	if got := transcriptFrameCount(run.tr, fake.DirIn, `"method":"session/stop"`); got != 0 {
		t.Fatalf("the watchdog stopped the turn while the person had not answered: %d session/stop frame(s)", got)
	}

	if run.serveErr != nil {
		t.Fatalf("the backend exchange is not clean: %v", run.serveErr)
	}

	reply := hostReplyTo(t, run.tr, askReverseID)

	want := map[string]any{
		askWireKeyAction: askWireAccept,
		askWireKeyContent: map[string]any{
			askWireKeyAnswers: map[string]any{askWireQuestion: askWirePicked},
		},
	}

	if !reflect.DeepEqual(reply, want) {
		t.Fatalf("ask reply on the back leg = %v, want %v", reply, want)
	}
}
