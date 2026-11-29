package acpfront_test

// The plan-approval wire lock (quick task 261128-sux, Task 3): three arms
// driving the bridge with the reply shapes read from the Orca source
// (../orca src/main/acp/requests/acp-form-elicitation.ts lines 68 to 92 and
// 203 to 259 — a picked choice is an accept whose content maps the form
// property to the choice's const; a dismissed card resolves null and the
// reply carries only the cancel arm) and carried by the installed Orca
// 1.4.280 build; the scripted ask is the one the backend's broker sends for
// ExitPlanMode, read from the ZCode source (../zcode-src
// apps/zcode-cli/packages/bootstrap/src/zcode-protocol/interaction-broker.ts
// lines 417 to 487 and the constants at 58 to 59). The arms are green by
// design when this task starts, because Tasks 1 and 2 landed: they are a
// lock, not a RED — no RED evidence exists for this task and none is
// fabricated, and nothing here is a record of anything the live client did.

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/coder/acp-go-sdk"

	"github.com/Djarvur/zcode-acp/internal/zcode/fake"
)

// The plan-approval wire's fixed synthetic ids and shapes: perm-plan-1 is
// the broker's requestId, the question text and the approve option are the
// ZCode broker's own constants (interaction-broker.ts 58 to 59 and 480 to
// 486), ExitPlanMode the tool name, and "Exit plan mode?" the scripted
// prompt (the broker sends request.reason as the prompt).
const (
	planRequestID    = "perm-plan-1"
	planQuestion     = "Review this implementation plan."
	planApproveValue = "approve"
	planApproveLabel = "Approve"
	planToolName     = "ExitPlanMode"
	planPrompt       = "Exit plan mode?"
	planApprovalKind = "plan_approval"
)

// planApprovalReverse builds the ask the backend's broker sends for
// ExitPlanMode: one question with the single approve option and the
// schema.interaction plan_approval discriminator (wire-value identity; the
// bridge offers no Other choice and no text companion for it), the broker's
// re-announce schedule, and NO auto-continue model — the backend does not
// time plan approval (the broker registers it with kind other). The declared
// expectation is the arm's.
func planApprovalReverse(t *testing.T, expect *fake.Reply) *fake.Reverse {
	t.Helper()

	params, err := json.Marshal(map[string]any{
		"requestId":          planRequestID,
		askWireKeySessionID:  askWireSessionID,
		askWireKeyTurnID:     askWireTurnID,
		askWireKeyToolCallID: askWireToolCallID,
		askWireKeyToolName:   planToolName,
		"prompt":             planPrompt,
		"questions": []map[string]any{{
			"question": planQuestion,
			"header":   "Plan",
			askWireKeyOptions: []map[string]string{
				{askWireKeyValue: planApproveValue, askWireKeyLabel: planApproveLabel},
			},
		}},
		"schema": map[string]any{
			"interaction":      planApprovalKind,
			askWireKeyToolName: planToolName,
		},
	})
	if err != nil {
		t.Fatalf("encode plan-approval params: %v", err)
	}

	return &fake.Reverse{
		Method:       "interaction/requestUserInput",
		Params:       params,
		TimeoutMs:    askReverseTimeoutMs,
		Reannounce:   &fake.Reannounce{Count: 20, IntervalMs: 50},
		ExpectAnswer: expect,
	}
}

// orcaPlanApprovalCancel is the reply the installed Orca build sends for a
// dismissed card: the response with only the cancel arm set.
func orcaPlanApprovalCancel() acp.CreateElicitationResponse {
	return acp.CreateElicitationResponse{Cancel: &acp.CreateElicitationCancel{Action: "cancel"}}
}

// planApprovalAcceptExpect is the accept expectation shared by the two
// approve arms: the answer keyed by the question text with the wire value.
func planApprovalAcceptExpect() *fake.Reply {
	return &fake.Reply{Result: json.RawMessage(`{"action":"accept","content":{"answers":{` +
		`"` + planQuestion + `":"` + planApproveValue + `"}}}`)}
}

// planApprovalWantReply is the deep-equal target each arm requires from the
// reply the bridge wrote to the plan-approval reverse.
func planApprovalWantReply(accept bool) map[string]any {
	if !accept {
		return map[string]any{askWireKeyAction: "cancel"}
	}

	return map[string]any{
		askWireKeyAction: askWireAccept,
		askWireKeyContent: map[string]any{
			askWireKeyAnswers: map[string]any{planQuestion: planApproveValue},
		},
	}
}

// runPlanApprovalArm runs one arm on a front of its own built with the two
// hold budgets (so a stall would be visible), scripting the reply with the
// given hold. It returns the run and the front (the ACP tee's owner).
func runPlanApprovalArm(
	t *testing.T, expect *fake.Reply, reply acp.CreateElicitationResponse, delay time.Duration,
) (lateAnswerRun, *askFront) {
	t.Helper()

	h := newAskFront(t, askHoldScenario(t, planApprovalReverse(t, expect)), holdStallBudget, holdStallToolBudget)

	ctx, cancel := h.ExchangeCtx()
	defer cancel()

	return lateAnswerPrompt(ctx, t, h, reply, delay), h
}

// assertPlanApprovalRun asserts one arm's wire contract: a clean backend
// exchange, a prompt that ends the turn, no watchdog stop on the back leg
// (the late arm), and the reply bytes the bridge sent to the reverse.
func assertPlanApprovalRun(t *testing.T, run lateAnswerRun, want map[string]any, late bool) {
	t.Helper()

	if run.serveErr != nil {
		t.Fatalf("the backend exchange is not clean: %v", run.serveErr)
	}

	if run.promptErr != nil {
		t.Fatalf("prompt error = %v, want nil", run.promptErr)
	}

	if run.resp.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("stopReason = %q, want end_turn", run.resp.StopReason)
	}

	if late {
		if got := transcriptFrameCount(run.tr, fake.DirIn, `"method":"session/stop"`); got != 0 {
			t.Fatalf("the watchdog stopped the turn while the person had not answered: %d session/stop frame(s)", got)
		}
	}

	reply := hostReplyTo(t, run.tr, askReverseID)

	if !reflect.DeepEqual(reply, want) {
		t.Fatalf("plan-approval reply on the back leg = %v, want %v", reply, want)
	}
}

// assertPlanApprovalFormShape reads the one captured elicitation ask and
// locks the form: scoped to the backend session, carrying the prompt, with
// exactly ONE property q1 whose single oneOf choice is the approve const
// under the Approve title — no Other choice, no text companion.
func assertPlanApprovalFormShape(t *testing.T, asks []acp.CreateElicitationRequest) {
	t.Helper()

	if len(asks) != 1 {
		t.Fatalf("captured elicitation asks = %d, want exactly 1", len(asks))
	}

	ask := asks[0]

	if ask.Form == nil {
		t.Fatal("captured elicitation ask carries no form")
	}

	if string(ask.Form.Session.SessionId) != askWireSessionID {
		t.Fatalf("elicitation form sessionId = %q, want %q (the backend session id)",
			ask.Form.Session.SessionId, askWireSessionID)
	}

	if ask.Form.Message != planPrompt {
		t.Fatalf("elicitation form message = %q, want the prompt %q", ask.Form.Message, planPrompt)
	}

	props := ask.Form.RequestedSchema.Properties

	if len(props) != 1 {
		t.Fatalf("form properties = %d, want exactly 1 (q1; plan approval gains no Other companion)", len(props))
	}

	prop, ok := props["q1"]
	if !ok {
		t.Fatal("the form's single property is not q1")
	}

	if prop.String == nil {
		t.Fatal("q1 carries no string arm")
	}

	if len(prop.String.OneOf) != 1 {
		t.Fatalf("q1 oneOf choices = %d, want exactly 1 (approve only; no Other choice)", len(prop.String.OneOf))
	}

	if prop.String.OneOf[0].Const != planApproveValue || prop.String.OneOf[0].Title != planApproveLabel {
		t.Fatalf("q1 choice = {const %q title %q}, want const %q title %q",
			prop.String.OneOf[0].Const, prop.String.OneOf[0].Title, planApproveValue, planApproveLabel)
	}
}

// assertElicitationBeforeStopReason reads the ACP tee and requires the first
// elicitation/create frame the bridge wrote to come before the first frame
// it wrote carrying a stopReason — the form is on the wire before the turn
// can end. On this client-side tee the bridge's writes record as "in".
func assertElicitationBeforeStopReason(t *testing.T, h *askFront) {
	t.Helper()

	ask, stop := -1, -1

	for i, line := range h.ACPLines() {
		if line.Dir != "in" {
			continue
		}

		if ask < 0 && strings.Contains(line.JSON, `"method":"elicitation/create"`) {
			ask = i
		}

		if stop < 0 && strings.Contains(line.JSON, `"stopReason"`) {
			stop = i
		}

		if ask >= 0 && stop >= 0 {
			break
		}
	}

	if ask < 0 {
		t.Fatal("the bridge wrote no elicitation/create frame on the ACP leg")
	}

	if stop >= 0 && stop < ask {
		t.Fatalf("the first stopReason frame (%d) precedes the first elicitation/create frame (%d)", stop, ask)
	}
}

// TestPlanApprovalReachesBackendWithOrcaReplyShapes locks plan approval
// against the reply shapes Orca really sends: a picked Approve, an Approve
// pressed after the stall budget, and a dismissed card.
func TestPlanApprovalReachesBackendWithOrcaReplyShapes(t *testing.T) {
	t.Run("approve_pressed_promptly", func(t *testing.T) {
		run, h := runPlanApprovalArm(t, planApprovalAcceptExpect(),
			orcaPickResponse(map[string]string{"q1": planApproveValue}), 0)

		assertPlanApprovalRun(t, run, planApprovalWantReply(true), false)
		assertPlanApprovalFormShape(t, run.asks)
		assertElicitationBeforeStopReason(t, h)
	})

	t.Run("approve_pressed_after_the_stall_budget", func(t *testing.T) {
		run, h := runPlanApprovalArm(t, planApprovalAcceptExpect(),
			orcaPickResponse(map[string]string{"q1": planApproveValue}), askLateAnswerHold)

		assertPlanApprovalRun(t, run, planApprovalWantReply(true), true)
		assertPlanApprovalFormShape(t, run.asks)
		assertElicitationBeforeStopReason(t, h)
	})

	t.Run("card_cancelled", func(t *testing.T) {
		run, h := runPlanApprovalArm(t,
			&fake.Reply{Result: json.RawMessage(`{"action":"cancel"}`)},
			orcaPlanApprovalCancel(), 0)

		assertPlanApprovalRun(t, run, planApprovalWantReply(false), false)
		assertPlanApprovalFormShape(t, run.asks)
		assertElicitationBeforeStopReason(t, h)
	})
}
