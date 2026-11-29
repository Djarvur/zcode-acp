package interact_test

// The human-wait observer contract (quick task 261128-sux, Task 2): the
// Responder reports a user-input wait ONCE per primary ask —
// (session, requestId, true) before the asker runs and (session, requestId,
// false) after the dispatch returns, whatever its outcome — and a joined
// re-announce reports nothing. At the inert scaffolding the observer records
// nothing, so the primary-span assertions fail with zero recorded calls.

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/Djarvur/zcode-acp/internal/acpport"
	"github.com/Djarvur/zcode-acp/internal/interact"
	"github.com/Djarvur/zcode-acp/internal/zcode"
)

// waitCall is one observer delivery: the ask's session id, its requestId and
// the wait transition.
type waitCall struct {
	sessionID string
	requestID string
	waiting   bool
}

// waitRecorder is the mutex-guarded observer sink: it appends every delivery
// and signals the onset channel on the first waiting-true call.
type waitRecorder struct {
	mu    sync.Mutex
	calls []waitCall
	onset chan struct{}
}

// newWaitRecorder builds an empty recorder with a capacity-1 onset channel.
func newWaitRecorder() *waitRecorder {
	return &waitRecorder{onset: make(chan struct{}, 1)}
}

// observe implements the UserInputWaitObserver signature.
func (w *waitRecorder) observe(sessionID, requestID string, waiting bool) {
	w.mu.Lock()
	w.calls = append(w.calls, waitCall{sessionID: sessionID, requestID: requestID, waiting: waiting})
	w.mu.Unlock()

	if waiting {
		select {
		case w.onset <- struct{}{}:
		default:
		}
	}
}

// snapshot returns the recorded calls in arrival order.
func (w *waitRecorder) snapshot() []waitCall {
	w.mu.Lock()
	defer w.mu.Unlock()

	return slices.Clone(w.calls)
}

// waitOnset blocks until the first waiting-true delivery, failing cleanly
// when none arrives — the inert-scaffolding RED shape (zero recorded calls).
func (w *waitRecorder) waitOnset(t *testing.T) {
	t.Helper()

	select {
	case <-w.onset:
	case <-time.After(2 * time.Second):
		t.Fatalf("the observer reported no wait onset (%d recorded calls)", len(w.snapshot()))
	}
}

// userInputWaitEnv builds one requestUserInput envelope over the given wire
// id and params.
func userInputWaitEnv(id string, params json.RawMessage) zcode.Envelope {
	return zcode.Envelope{
		ID:     &zcode.ID{Str: id},
		Method: interact.MethodRequestUserInput,
		Params: params,
	}
}

// TestUserInputWaitObserverSpansThePrimaryAsk locks the observer pair: the
// primary ask's span is exactly one true then one false for the same session
// and request, a joined re-announce adds nothing, and every decline arm —
// the asker error, the non-accept outcome, the missing asker, the
// undecodable body — still spans the same pair.
func TestUserInputWaitObserverSpansThePrimaryAsk(t *testing.T) {
	rec := newWaitRecorder()

	release := make(chan struct{})

	asker := func(_ context.Context, _ acpport.UserInputAsk) (acpport.UserInputOutcome, error) {
		<-release

		return acpport.UserInputOutcome{Action: "accept", Answers: map[string]string{"Which phase?": "Verify 1"}}, nil
	}

	r := interact.NewResponder(
		interact.WithUserInputAsker(asker),
		interact.WithUserInputWaitObserver(rec.observe),
	)

	params := json.RawMessage(`{"requestId":"req-1","sessionId":"sess-1","prompt":"Pick one",` +
		`"questions":[{"question":"Which phase?","header":"Phase",` +
		`"options":[{"value":"Verify 1","label":"Verify 1"}],"multiSelect":false}]}`)

	// The primary ask on a goroutine: the observer reports the onset before
	// the asker unblocks, with the session id and requestId dug from params.
	primaryCtx, primaryCancel := context.WithCancel(context.Background())
	defer primaryCancel()

	primaryDone := make(chan primaryServe, 1)

	go func() {
		res, werr, handled := r.Serve(primaryCtx, userInputWaitEnv("s-primary", params))
		primaryDone <- primaryServe{res: res, werr: werr, handled: handled}
	}()

	rec.waitOnset(t)

	got := rec.snapshot()

	if len(got) != 1 {
		t.Fatalf("recorded calls = %d, want exactly 1 (the onset only)", len(got))
	}

	if got[0].sessionID != "sess-1" || got[0].requestID != "req-1" || !got[0].waiting {
		t.Fatalf("onset call = %+v, want {sess-1 req-1 waiting}", got[0])
	}

	// The joined re-announce: same requestId, new wire id, parked until its
	// context is cancelled — and it reports nothing.
	joinCtx, joinCancel := context.WithCancel(context.Background())

	joinDone := make(chan primaryServe, 1)

	go func() {
		res, werr, handled := r.Serve(joinCtx, userInputWaitEnv("s-join", params))
		joinDone <- primaryServe{res: res, werr: werr, handled: handled}
	}()

	joinCancel()
	<-joinDone

	if after := rec.snapshot(); len(after) != 1 {
		t.Fatalf("recorded calls after the joined re-announce = %d, want unchanged 1 (a join reports nothing)", len(after))
	}

	// The person answers: the asker unblocks, the dispatch returns the
	// accept, and the deferred close completes the pair.
	close(release)

	primary := <-primaryDone

	if !primary.handled || primary.werr != nil {
		t.Fatalf("primary Serve handled=%v werr=%v, want a clean result", primary.handled, primary.werr)
	}

	result, ok := primary.res.(map[string]any)
	if !ok || result["action"] != "accept" {
		t.Fatalf("primary result = %v, want the accept shape", primary.res)
	}

	pair := rec.snapshot()

	if len(pair) != 2 {
		t.Fatalf("recorded calls after the primary answered = %d, want the pair", len(pair))
	}

	if !pair[0].waiting || pair[1].waiting ||
		pair[0].sessionID != pair[1].sessionID || pair[0].requestID != pair[1].requestID {
		t.Fatalf("recorded pair = [%+v %+v], want true then false for the same session and request", pair[0], pair[1])
	}
}

// primaryServe carries one Serve outcome across a goroutine boundary.
type primaryServe struct {
	res     any
	werr    *zcode.WireError
	handled bool
}

// TestUserInputWaitObserverSpansTheDeclineArms is the table over the
// remaining primary arms: the asker error, the non-accept outcome, the
// responder without an asker, and the undecodable params body — each spans
// exactly one true and one false.
func TestUserInputWaitObserverSpansTheDeclineArms(t *testing.T) {
	tests := []struct {
		name         string
		asker        acpport.UserInputAsker
		params       json.RawMessage
		wantSession  string
		wantRequest  string
	}{
		{
			name: "the asker error declines",
			asker: func(_ context.Context, _ acpport.UserInputAsk) (acpport.UserInputOutcome, error) {
				return acpport.UserInputOutcome{}, context.DeadlineExceeded
			},
			params:      json.RawMessage(`{"requestId":"req-err","sessionId":"sess-d","prompt":"Pick one","questions":[]}`),
			wantSession: "sess-d",
			wantRequest: "req-err",
		},
		{
			name: "the non-accept outcome maps through",
			asker: func(_ context.Context, _ acpport.UserInputAsk) (acpport.UserInputOutcome, error) {
				return acpport.UserInputOutcome{Action: "cancel"}, nil
			},
			params:      json.RawMessage(`{"requestId":"req-dec","sessionId":"sess-d","prompt":"Pick one","questions":[]}`),
			wantSession: "sess-d",
			wantRequest: "req-dec",
		},
		{
			name:        "no asker — the legacy decline",
			asker:       nil,
			params:      json.RawMessage(`{"requestId":"req-nil","sessionId":"sess-d","prompt":"Pick one"}`),
			wantSession: "sess-d",
			wantRequest: "req-nil",
		},
		{
			name:        "undecodable params decline",
			asker:       func(_ context.Context, _ acpport.UserInputAsk) (acpport.UserInputOutcome, error) {
				return acpport.UserInputOutcome{}, nil
			},
			params:      json.RawMessage(`{"requestId":"req-bad","sessionId":`),
			wantSession: "",
			wantRequest: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := newWaitRecorder()

			var r *interact.Responder

			if tt.asker == nil {
				r = interact.NewResponder(interact.WithUserInputWaitObserver(rec.observe))
			} else {
				r = interact.NewResponder(
					interact.WithUserInputAsker(tt.asker),
					interact.WithUserInputWaitObserver(rec.observe),
				)
			}

			res, werr, handled := r.Serve(context.Background(), userInputWaitEnv("s-"+tt.name, tt.params))

			if !handled {
				t.Fatalf("Serve handled=false, want the decline answered")
			}

			if res == nil && werr == nil {
				t.Fatalf("Serve answered neither result nor error")
			}

			pair := rec.snapshot()

			if len(pair) != 2 {
				t.Fatalf("recorded calls = %d, want exactly the pair", len(pair))
			}

			if !pair[0].waiting || pair[1].waiting {
				t.Fatalf("recorded pair = [%+v %+v], want true then false", pair[0], pair[1])
			}

			if pair[0].sessionID != tt.wantSession || pair[1].sessionID != tt.wantSession ||
				pair[0].requestID != tt.wantRequest || pair[1].requestID != tt.wantRequest {
				t.Fatalf("recorded pair identities = [%+v %+v], want session %q request %q",
					pair[0], pair[1], tt.wantSession, tt.wantRequest)
			}
		})
	}
}
