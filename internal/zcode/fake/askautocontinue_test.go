package fake_test

// The fake's model of the backend's ask auto-continue (quick task 261128-sux,
// Task 1): the backend gives an ordinary AskUserQuestion a five-minute window
// and then commits an empty answer, and the host switches that window off
// through its reply to session/requestRuntimePreferences. The model arms the
// window only when the host leaves the preference unset, forgets the reverse
// at the deadline (a late reply is dropped the way the real backend drops
// it), records the auto-continued note, and fails the run when an
// expect_answer was declared.
//
// These three tests script the host's reply themselves, so they pass before
// and after the production change — they are the CONTRAST arm of the plan:
// the composed-tier reproduction in internal/acpfront drives the real
// Responder and is the red half. The scenarios here are built in Go, never
// as JSON files in the scenario directory: the golden corpus enumerates that
// directory and fails on a file without a replay driver.

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Djarvur/zcode-acp/internal/zcode"
	"github.com/Djarvur/zcode-acp/internal/zcode/fake"
)

// Fixed synthetic ids and the modeled schedule for the auto-continue
// exchange: 80 ms models the backend's 300 000 ms window, and the scripted
// host holds the answer 240 ms — three times the modeled window — so the
// reply is genuinely late on the wire.
const (
	askAutoSessionID     = "sess_auto"
	askAutoTurnID        = "turn_auto"
	askAutoToolCallID    = "tc_auto"
	askAutoRequestID     = "perm-auto-1"
	askAutoQuestion      = "Ship?"
	askAutoOption        = "Ship it"
	askAutoPrefsID       = "fake-1"
	askAutoAskID         = "fake-2"
	askAutoReverseMs     = 3000
	askAutoResolutionMs  = 80
	askAutoHostHoldMs    = 240
	askAutoLateAnswerPad = 300 * time.Millisecond
)

// askAutoUserInputMethod is the reverse method the model applies to (the
// fake's unexported constant, spelled here for the external test package).
const askAutoUserInputMethod = "interaction/requestUserInput"

// askAutoPrefsUnsetJSON is the two-field runtime-preferences reply the bridge
// sends today (the window stays on — the backend's default).
const askAutoPrefsUnsetJSON = `{"nativeSearchEnhancementsEnabled":false,"memoryEnabled":false}`

// askAutoPrefsDisabledJSON is the three-field reply with the window switched
// off — the shape the production change lands.
const askAutoPrefsDisabledJSON = `{"nativeSearchEnhancementsEnabled":false,` +
	`"memoryEnabled":false,"askUserQuestionAutoResolutionEnabled":false}`

// askAutoAcceptRaw is the accept the scripted host answers the user-input ask
// with: the picked option under the question text (the dialect's
// content.answers merge shape).
const askAutoAcceptRaw = `{"action":"accept","content":{"answers":{"Ship?":"Ship it"}}}`

// askAutoPrefsResult compacts one of the two raw replies into a
// json.RawMessage result payload.
func askAutoPrefsResult(t *testing.T, raw string) json.RawMessage {
	t.Helper()

	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("decode scripted prefs reply: %v", err)
	}

	out, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("re-encode scripted prefs reply: %v", err)
	}

	return out
}

// askAutoScenario builds the auto-continue exchange in Go: the create rule's
// runtime-preferences reverse carries no expectation (the host's reply is
// scripted by the test), and the send rule's user-input ask carries the
// modeled window and the expected late accept.
func askAutoScenario(t *testing.T, prefs json.RawMessage) *fake.Scenario {
	t.Helper()

	create := fake.RequestRule{
		Method: zcode.MethodSessionCreate,
		Reply: &fake.Reply{Result: json.RawMessage(
			`{"session":{"sessionId":"` + askAutoSessionID + `"},` +
				`"protocol":{"name":"ZCode Protocol","version":1}}`)},
		SideEffects: []fake.SideEffect{{
			Reverse: &fake.Reverse{
				Method:    zcode.MethodRequestRuntimePreferences,
				Params:    json.RawMessage(`{"sessionId":"` + askAutoSessionID + `"}`),
				TimeoutMs: askAutoReverseMs,
			},
		}},
	}

	askParams, err := json.Marshal(map[string]any{
		"requestId":      askAutoRequestID,
		wireKeySessionID: askAutoSessionID,
		"turnId":         askAutoTurnID,
		"toolCallId":     askAutoToolCallID,
		"toolName":       "AskUserQuestion",
		"questions": []map[string]any{{
			"question":           askAutoQuestion,
			corpusWireKeyOptions: []map[string]string{{"value": askAutoOption, "label": askAutoOption}},
		}},
	})
	if err != nil {
		t.Fatalf("encode ask params: %v", err)
	}

	send := fake.RequestRule{
		Method: zcode.MethodSessionSend,
		Reply: &fake.Reply{Result: json.RawMessage(
			`{"accepted":true,"sessionId":"` + askAutoSessionID + `","stateRevision":1}`)},
		SideEffects: []fake.SideEffect{{
			Reverse: &fake.Reverse{
				Method:              askAutoUserInputMethod,
				Params:              askParams,
				TimeoutMs:           askAutoReverseMs,
				AskAutoResolutionMs: askAutoResolutionMs,
				ExpectAnswer: &fake.Reply{Result: json.RawMessage(
					`{"action":"accept","content":{"answers":{"` +
						askAutoQuestion + `":"` + askAutoOption + `"}}}`)},
			},
		}},
	}

	return &fake.Scenario{
		Name:      "ask-auto-continue",
		OnRequest: []fake.RequestRule{create, send},
		UnknownMethod: &fake.Reply{Error: &zcode.WireError{
			Code:    zcode.CodeMethodNotFound,
			Message: "MethodNotFound",
		}},
		EOFDrainMs: 50,
	}
}

// askAutoHost returns a zcode.Conn OnRequest handler scripting the host side:
// the runtime-preferences ask is answered with the caller-supplied raw
// result; the user-input ask sleeps the hold and is then answered with the
// accept (the late answer); anything else falls through unhandled.
func askAutoHost(t *testing.T, prefs json.RawMessage) func(
	ctx context.Context, env zcode.Envelope) (any, *zcode.WireError, bool) {
	t.Helper()

	return func(_ context.Context, env zcode.Envelope) (any, *zcode.WireError, bool) {
		if env.Method == zcode.MethodRequestRuntimePreferences {
			var result any
			if err := json.Unmarshal(prefs, &result); err != nil {
				t.Errorf("scripted prefs reply undecodable: %v", err)

				return nil, nil, true
			}

			return result, nil, true
		}

		if env.Method == askAutoUserInputMethod {
			time.Sleep(askAutoHostHoldMs * time.Millisecond)

			var result any
			if err := json.Unmarshal([]byte(askAutoAcceptRaw), &result); err != nil {
				t.Errorf("scripted ask accept undecodable: %v", err)

				return nil, nil, true
			}

			return result, nil, true
		}

		return nil, nil, false
	}
}

// runAskAuto composes the pipes, the fake, and a zcode.Conn over the host end
// with the scripted handler; it drives create and send through the conn,
// waits past the scripted late reply, closes the conn, and returns the
// transcript and the fake's error.
func runAskAuto(t *testing.T, prefs json.RawMessage) (fake.Transcript, error) {
	t.Helper()

	sc := askAutoScenario(t, prefs)

	hostEnd, fakeEnd := roundTripPipes()
	t.Cleanup(func() { _ = fakeEnd.Close() })

	serveDone := startFake(fakeEnd, sc)

	conn := zcode.NewConn(hostEnd)
	t.Cleanup(func() { _ = conn.Close() })

	conn.OnRequest = askAutoHost(t, prefs)

	ctx, cancel := context.WithTimeout(context.Background(), happyTurnTimeout)
	defer cancel()

	if _, err := conn.Call(ctx, zcode.MethodSessionCreate, map[string]any{
		corpusWireKeyWorkspace: map[string]any{
			corpusWireKeyWorkspacePath: "/tmp/ask-auto-ws",
			corpusWireKeyWorkspaceKey:  "/tmp/ask-auto-ws",
		},
	}); err != nil {
		t.Fatalf("session/create: %v", err)
	}

	if _, err := conn.Call(ctx, zcode.MethodSessionSend, map[string]any{
		"sessionId": askAutoSessionID,
		"content":   "pick one",
	}); err != nil {
		t.Fatalf("session/send: %v", err)
	}

	// The scripted host holds the ask's answer past the modeled window; wait
	// so the late reply is always on the wire before the stream closes.
	time.Sleep(askAutoLateAnswerPad)

	if err := conn.Close(); err != nil {
		t.Logf("conn close: %v", err)
	}

	served := waitServed(t, serveDone)

	return served.transcript, served.err
}

// askAutoNoteCount counts the transcript's note lines carrying the
// auto-continued marker.
func askAutoNoteCount(tr fake.Transcript) int {
	n := 0

	for _, l := range tr.Lines {
		if l.Dir == fake.DirNote && strings.Contains(l.JSON, fake.NoteAskAutoContinued) {
			n++
		}
	}

	return n
}

// askAutoLateReplyCount counts host→fake frames carrying the ask's wire id
// and the picked option — the scripted late answer on the wire.
func askAutoLateReplyCount(tr fake.Transcript) int {
	n := 0

	for _, l := range tr.Lines {
		if l.Dir == fake.DirIn && strings.Contains(l.JSON, askAutoAskID) &&
			strings.Contains(l.JSON, askAutoOption) {
			n++
		}
	}

	return n
}

// TestAskAutoContinueModelArmsWhenHostLeavesPreferenceUnset is the contrast
// arm: with the two-field reply the bridge sends today, the modeled window
// fires — the run fails wrapping ErrAskAutoContinued and exactly one note
// carries the marker.
func TestAskAutoContinueModelArmsWhenHostLeavesPreferenceUnset(t *testing.T) {
	tr, err := runAskAuto(t, askAutoPrefsResult(t, askAutoPrefsUnsetJSON))

	if !errors.Is(err, fake.ErrAskAutoContinued) {
		t.Fatalf("run error = %v, want it to wrap fake.ErrAskAutoContinued", err)
	}

	if got := askAutoNoteCount(tr); got != 1 {
		t.Fatalf("auto-continued note lines = %d, want exactly 1", got)
	}
}

// TestAskAutoContinueModelStaysOffWhenHostDisablesIt is the contrast's other
// arm: with the three-field reply disabling the window, no timer is armed —
// the run is clean, no note exists, and the scripted late reply is matched
// against the declared expect_answer.
func TestAskAutoContinueModelStaysOffWhenHostDisablesIt(t *testing.T) {
	tr, err := runAskAuto(t, askAutoPrefsResult(t, askAutoPrefsDisabledJSON))

	if err != nil {
		t.Fatalf("run error = %v, want nil (the host switched the window off)", err)
	}

	if got := askAutoNoteCount(tr); got != 0 {
		t.Fatalf("auto-continued note lines = %d, want 0", got)
	}

	if got := askAutoLateReplyCount(tr); got != 1 {
		t.Fatalf("late reply frames carrying %s and %q = %d, want exactly 1",
			askAutoAskID, askAutoOption, got)
	}
}

// TestAskAutoResolutionMsValidation locks the field's three rejection rules,
// each naming the field: a non-user-input method, a non-positive value, and
// an ask carrying the schema.interaction discriminator (the backend times
// ordinary questions only).
func TestAskAutoResolutionMsValidation(t *testing.T) {
	t.Run("wrong_method", func(t *testing.T) {
		path := writeInvalidScenario(t, `{
		  "name": "auto-ms-wrong-method",
		  "on_request": [{
		    "method": "session/create",
		    "reply": {"result": {}},
		    "side_effects": [{
		      "reverse": {"method": "interaction/requestProviderRuntimeHeaders",
		                  "params": {"requestId": "rh-1"}, "timeout_ms": 100,
		                  "ask_auto_resolution_ms": 80}
		    }]
		  }],
		  "eof_drain_ms": 50
		}`)

		assertScenarioRejected(t, path, "ask_auto_resolution_ms",
			"ask_auto_resolution_ms is only defined for interaction/requestUserInput")
	})

	t.Run("non_positive", func(t *testing.T) {
		path := writeInvalidScenario(t, `{
		  "name": "auto-ms-negative",
		  "on_request": [{
		    "method": "session/create",
		    "reply": {"result": {}},
		    "side_effects": [{
		      "reverse": {"method": "interaction/requestUserInput",
		                  "params": {"requestId": "ui-1"}, "timeout_ms": 100,
		                  "ask_auto_resolution_ms": -1}
		    }]
		  }],
		  "eof_drain_ms": 50
		}`)

		assertScenarioRejected(t, path, "ask_auto_resolution_ms",
			"ask_auto_resolution_ms must be > 0")
	})

	t.Run("discriminated_ask", func(t *testing.T) {
		path := writeInvalidScenario(t, `{
		  "name": "auto-ms-discriminated",
		  "on_request": [{
		    "method": "session/create",
		    "reply": {"result": {}},
		    "side_effects": [{
		      "reverse": {"method": "interaction/requestUserInput",
		                  "params": {"requestId": "plan-1",
		                             "schema": {"interaction": "plan_approval"}},
		                  "timeout_ms": 100,
		                  "ask_auto_resolution_ms": 80}
		    }]
		  }],
		  "eof_drain_ms": 50
		}`)

		assertScenarioRejected(t, path, "ask_auto_resolution_ms",
			"ask_auto_resolution_ms is not defined for an ask carrying a schema.interaction discriminator")
	})
}
