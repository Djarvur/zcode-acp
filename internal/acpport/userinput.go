package acpport

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/coder/acp-go-sdk"
)

// The ask-the-user bridge's SDK mapping (v0.22.0, UIB-02/UIB-03): the
// neutral ask renders as ONE form elicitation (one index-keyed property per
// question — duplicate question texts can never collide), and the client's
// outcome maps back into the dialect's answers merge contract
// (`content.answers` keyed by QUESTION TEXT —
// `userInputResponseToBrokerResult` + `normalizeAskUserQuestionResponseContent`
// merge it over the tool input; zcode-src interaction-broker.ts).
//
// Two answer identities share this bridge, switched ONLY by the params
// schema.interaction discriminator: ordinary AskUserQuestion asks keep label
// identity end to end (const = title = label; the selected label is the
// answer), while ExitPlanMode's plan approval uses wire-value identity (the
// enum const is the option value, the title is the display label, and either
// accepted string maps back to the value — the backend's
// normalizePlanApprovalAnswer allows only the literal "approve").
//
// Ordinary asks alone also carry the automatic free-text choice: every
// question's choice list ends with the Other choice beside a qN_other text
// companion (offersOtherChoice), and the client's typed answer maps back
// under the question text in place of the Other label. No
// discriminator-bearing ask gains it — plan approval stays
// allow-only-approve, and MCP elicitation answers stay inside the server's
// declared values.

// interactionPlanApproval is the params schema.interaction discriminator
// ZCode's ExitPlanMode sends with its plan-approval ask; it is the only
// signal that switches the bridge from label identity to wire-value identity
// (never the tool name).
const interactionPlanApproval = "plan_approval"

// otherChoiceConst is the enum const of the automatic free-text choice: the
// ACP form convention the Orca question card keys on for its typed answer (a
// listed "other" choice beside a text companion property).
const otherChoiceConst = "other"

// otherChoiceTitle is the title of the automatic free-text choice — the same
// ACP form convention the Orca question card keys on for its typed answer.
const otherChoiceTitle = "Other"

// otherCompanionSuffix names a question's text companion property (qN_other):
// the ACP form convention the Orca question card keys on for its typed
// answer.
const otherCompanionSuffix = "_other"

// UserInputOption is one choice. Value is the wire option value and the
// answer identity for plan approval; Label is the display title and, for
// ordinary asks, the answer identity (const = title = label). Description is
// the optional helper line.
type UserInputOption struct {
	Value       string
	Label       string
	Description string
}

// UserInputQuestion is one question with its fixed options.
type UserInputQuestion struct {
	Question    string
	Header      string
	Options     []UserInputOption
	MultiSelect bool
}

// UserInputAsk is one decoded ask-the-user request. Interaction is the
// params schema.interaction discriminator (empty for ordinary asks).
type UserInputAsk struct {
	RequestID   string
	SessionID   string
	ToolName    string
	Prompt      string
	Interaction string
	Questions   []UserInputQuestion
}

// UserInputAsker renders one ask on a UI surface and reports the outcome.
// An error means the surface failed — the caller answers decline with the
// reason (never fails the turn).
type UserInputAsker func(ctx context.Context, ask UserInputAsk) (UserInputOutcome, error)

// ElicitationSender is the client-connection seam: the SDK's
// AgentSideConnection.CreateElicitation method value fits it directly.
type ElicitationSender func(ctx context.Context,
	req acp.CreateElicitationRequest,
) (acp.CreateElicitationResponse, error)

// NewUserInputAsker composes the ask bridge over one elicitation sender
// (the D-01 seam: the SDK types stay inside this package — main wires
// `NewUserInputAsker(agentConn.CreateElicitation)` with no SDK reference).
func NewUserInputAsker(send ElicitationSender) UserInputAsker {
	return func(ctx context.Context, ask UserInputAsk) (UserInputOutcome, error) {
		resp, err := send(ctx, BuildElicitationRequest(ask))
		if err != nil {
			return UserInputOutcome{}, err
		}

		return MapElicitationOutcome(resp, ask), nil
	}
}

// UserInputOutcome is the bridged answer: Action accept/decline/cancel and,
// on accept, the answers keyed by QUESTION TEXT with the selected identity
// (the label for ordinary asks, the wire value for plan approval — the
// dialect's content.answers merge contract).
type UserInputOutcome struct {
	Action  string // "accept" | "decline" | "cancel"
	Answers map[string]string
}

// DecodeUserInputAsk digs the ask-the-user shapes out of one
// interaction/requestUserInput params body. The no-questions shape decodes
// to the free-text arm (the prompt only); a broken body fails loud — the
// caller's decline-with-reason needs the distinction. The params
// schema.interaction discriminator and each option's wire value ride the
// neutral ask (plan approval needs both; ordinary asks keep label identity).
func DecodeUserInputAsk(params json.RawMessage) (UserInputAsk, error) {
	var raw struct {
		RequestID string `json:"requestId"` //nolint:tagliatelle // capture-verbatim wire keys (the dialect's camelCase)
		SessionID string `json:"sessionId"` //nolint:tagliatelle // capture-verbatim
		ToolName  string `json:"toolName"`  //nolint:tagliatelle // capture-verbatim
		Prompt    string `json:"prompt"`
		Schema    *struct {
			Interaction string `json:"interaction"`
		} `json:"schema"`
		Questions []struct {
			Question string `json:"question"`
			Header   string `json:"header"`
			Options  []struct {
				Value       string `json:"value"`
				Label       string `json:"label"`
				Description string `json:"description"`
			} `json:"options"`
			MultiSelect bool `json:"multiSelect"` //nolint:tagliatelle // capture-verbatim
		} `json:"questions"`
	}

	if err := json.Unmarshal(params, &raw); err != nil {
		return UserInputAsk{}, fmt.Errorf("interact: requestUserInput params: %w", err)
	}

	ask := UserInputAsk{
		RequestID: raw.RequestID,
		SessionID: raw.SessionID,
		ToolName:  raw.ToolName,
		Prompt:    raw.Prompt,
	}

	if raw.Schema != nil {
		ask.Interaction = raw.Schema.Interaction
	}

	for _, q := range raw.Questions {
		qq := UserInputQuestion{
			Question:    q.Question,
			Header:      q.Header,
			MultiSelect: q.MultiSelect,
		}

		for _, o := range q.Options {
			qq.Options = append(qq.Options, UserInputOption{
				Value:       o.Value,
				Label:       o.Label,
				Description: o.Description,
			})
		}

		ask.Questions = append(ask.Questions, qq)
	}

	return ask, nil
}

// BuildElicitationRequest renders one decoded ask as the ACP form
// elicitation the client's composer dialog takes. Ordinary asks carry the
// automatic Other choice and its text companion on every question; nothing
// is required, so every question stays skippable.
func BuildElicitationRequest(ask UserInputAsk) acp.CreateElicitationRequest {
	props := map[string]acp.ElicitationPropertySchema{}
	message := ask.Prompt

	for i, q := range ask.Questions {
		key := elicitKey(i)

		if message == "" {
			message = q.Question
		}

		opts := questionOptions(ask, q)

		title := q.Question

		if q.MultiSelect {
			props[key] = acp.ElicitationPropertySchema{Array: &acp.ElicitationPropertySchemaArray{
				Items:       acp.MultiSelectItems{Titled: &acp.TitledMultiSelectItems{AnyOf: opts}},
				Description: strPtr(questionLine(q)),
			}}
		} else {
			props[key] = acp.ElicitationPropertySchema{String: &acp.ElicitationPropertySchemaString{
				Title:       &title,
				OneOf:       opts,
				Description: strPtr(questionLine(q)),
			}}
		}

		// The Other choice's text companion (ordinary asks only).
		if offersOtherChoice(ask.Interaction) {
			props[key+otherCompanionSuffix] = otherCompanionProperty()
		}
	}

	// The no-questions arm (the broker's free-text path): one text
	// property keyed "answer" — the mapped value lands in the broker's
	// content.answer compat slot.
	if len(ask.Questions) == 0 {
		props["answer"] = acp.ElicitationPropertySchema{String: &acp.ElicitationPropertySchemaString{
			Title: strPtr("Your answer"),
		}}
	}

	if message == "" {
		message = "The agent needs your input"
	}

	return acp.CreateElicitationRequest{Form: &acp.CreateElicitationForm{
		Message: message,
		Mode:    "form",
		RequestedSchema: acp.ElicitationSchema{
			Properties: props,
		},
		Session: &acp.ElicitationSessionScope{SessionId: acp.SessionId(ask.SessionID)},
	}}
}

// MapElicitationOutcome translates the client's elicitation outcome into
// the neutral ask outcome: accept content keys (q1..qn) resolve back to
// the question texts with the selected identity — the label for ordinary
// asks (the typed Other answer in place of its label, and typed text alone
// answering a question even without a pick), the wire value for plan
// approval (multi-select joins ", ") — and the free-text arm answers
// content.answer via the answer map's prompt key (the broker's compat slot).
// decline/cancel pass verbatim.
func MapElicitationOutcome(resp acp.CreateElicitationResponse, ask UserInputAsk) UserInputOutcome {
	switch {
	case resp.Accept != nil:
		answers := map[string]string{}

		for i, q := range ask.Questions {
			v, ok := resp.Accept.Content[elicitKey(i)]
			if !ok {
				// No pick at all: an ordinary ask answers with the typed text.
				if offersOtherChoice(ask.Interaction) {
					typed := typedAnswerFor(resp.Accept.Content, elicitKey(i))
					setResolvedAnswer(answers, q, resolveTypedSelection(q, nil, typed))
				}

				continue
			}

			if v.StringArray != nil {
				// An ordinary ask resolves the Other markers before the join.
				if offersOtherChoice(ask.Interaction) {
					typed := typedAnswerFor(resp.Accept.Content, elicitKey(i))
					setResolvedAnswer(answers, q, resolveTypedSelection(q, []string(*v.StringArray), typed))

					continue
				}

				selected := make([]string, 0, len(*v.StringArray))
				for _, s := range *v.StringArray {
					selected = append(selected, answerSelection(ask.Interaction, q.Options, s))
				}

				answers[q.Question] = strings.Join(selected, ", ")

				continue
			}

			if v.String != nil {
				setStringAnswer(answers, ask, q, resp.Accept.Content, elicitKey(i), string(*v.String))
			}
		}

		// The no-questions (free-text) arm: the deterministic "answer"
		// property lands in the broker's content.answer compat slot.
		if len(ask.Questions) == 0 {
			if v, ok := resp.Accept.Content["answer"]; ok && v.String != nil {
				answers[ask.Prompt] = string(*v.String)
			}
		}

		return UserInputOutcome{Action: "accept", Answers: answers}
	case resp.Decline != nil:
		return UserInputOutcome{Action: "decline"}
	case resp.Cancel != nil:
		return UserInputOutcome{Action: "cancel"}
	default:
		return UserInputOutcome{Action: "decline"}
	}
}

// optionIdentity is the option's answer identity: the wire value for plan
// approval (the label when the wire omits the value — the only string the
// client could have seen), the label for ordinary asks.
func optionIdentity(interaction string, o UserInputOption) string {
	if interaction == interactionPlanApproval && o.Value != "" {
		return o.Value
	}

	return o.Label
}

// answerSelection normalizes one accepted string to the option identity:
// ordinary asks pass the label through unchanged; plan approval maps either
// string a client may return (the enum const, i.e. the wire value, or the
// display title) back to the wire value, and passes anything else through
// verbatim so the backend's allow-only-"approve" check can only grant on the
// intended literal.
func answerSelection(interaction string, options []UserInputOption, selected string) string {
	if interaction != interactionPlanApproval {
		return selected
	}

	for _, o := range options {
		identity := optionIdentity(interaction, o)
		if selected == identity || selected == o.Label {
			return identity
		}
	}

	return selected
}

// offersOtherChoice reports whether an ask carries the automatic free-text
// choice: only the ordinary AskUserQuestion does (no params
// schema.interaction discriminator). That choice belongs to its contract —
// the ZCode tool tells the agent not to list an Other option because clients
// provide it — while every discriminator-bearing ask keeps its exact enum:
// plan approval must stay allow-only-approve, and MCP elicitation answers
// must stay inside the server's declared values (the broker forwards them
// without validation).
func offersOtherChoice(interaction string) bool {
	return interaction == ""
}

// questionOptions lists one question's choices: the agent's own options and,
// for an ordinary ask, the automatic Other choice after them. One list feeds
// both select kinds (the string oneOf arm and the array anyOf arm).
func questionOptions(ask UserInputAsk, q UserInputQuestion) []acp.EnumOption {
	opts := make([]acp.EnumOption, 0, len(q.Options)+1)
	for _, o := range q.Options {
		opt := acp.EnumOption{Const: optionIdentity(ask.Interaction, o), Title: o.Label}
		if o.Description != "" {
			d := o.Description
			opt.Description = &d
		}

		opts = append(opts, opt)
	}

	if offersOtherChoice(ask.Interaction) {
		opts = append(opts, acp.EnumOption{
			Const:       otherChoiceConst,
			Title:       otherChoiceTitle,
			Description: strPtr("Type your own answer"),
		})
	}

	return opts
}

// otherCompanionProperty is a question's text companion: a plain string
// property with no enum, oneOf or format — the ACP form convention the Orca
// question card keys on for its typed answer.
func otherCompanionProperty() acp.ElicitationPropertySchema {
	return acp.ElicitationPropertySchema{String: &acp.ElicitationPropertySchemaString{
		Title:       strPtr("Other answer"),
		Description: strPtr("Type your own answer here if you choose Other."),
	}}
}

// setStringAnswer writes one accepted single-select string under its
// question text. An ordinary ask resolves the Other marker against its
// typed companion — the marker alone leaves the question unanswered; every
// other ask keeps its answer identity (the wire value for plan approval).
func setStringAnswer(answers map[string]string, ask UserInputAsk, q UserInputQuestion,
	content map[string]acp.ElicitationContentValue, key, selected string,
) {
	if !offersOtherChoice(ask.Interaction) {
		answers[q.Question] = answerSelection(ask.Interaction, q.Options, selected)

		return
	}

	setResolvedAnswer(answers, q, resolveTypedSelection(q,
		[]string{selected}, typedAnswerFor(content, key)))
}

// setResolvedAnswer writes one question's resolved selection under its
// question text — the first element for a single-select question, the
// elements joined with ", " for a multi-select one — and leaves no entry
// when nothing resolved (a blank answer is never sent).
func setResolvedAnswer(answers map[string]string, q UserInputQuestion, resolved []string) {
	if len(resolved) == 0 {
		return
	}

	if q.MultiSelect {
		answers[q.Question] = strings.Join(resolved, ", ")

		return
	}

	answers[q.Question] = resolved[0]
}

// typedAnswerFor returns the typed text a client sent beside a question's
// pick (the qN_other companion), trimmed; blank when the companion is absent
// or not a string.
func typedAnswerFor(content map[string]acp.ElicitationContentValue, key string) string {
	companion, ok := content[key+otherCompanionSuffix]
	if !ok || companion.String == nil {
		return ""
	}

	return strings.TrimSpace(string(*companion.String))
}

// resolveTypedSelection resolves one question's accepted strings under its
// typed companion, in order: each pick is kept, except that the Other marker
// becomes the typed text when that text is non-blank and drops out
// otherwise. Typed text that arrived without the marker counts only when
// nothing outranks it — a multi-select question appends it, a single-select
// question takes it only when nothing was picked (a picked option outranks
// leftover text, the rule the client's own question card applies). An empty
// result leaves the question unanswered.
func resolveTypedSelection(q UserInputQuestion, picked []string, typed string) []string {
	resolved := make([]string, 0, len(picked)+1)
	marked := false

	for _, selected := range picked {
		if selected == otherChoiceConst {
			marked = true
			if typed != "" {
				resolved = append(resolved, typed)
			}

			continue
		}

		resolved = append(resolved, selected)
	}

	if typed == "" || marked {
		return resolved
	}

	if q.MultiSelect || len(resolved) == 0 {
		resolved = append(resolved, typed)
	}

	return resolved
}

// questionLine renders the question with its header as the property
// description (the form's per-field helper line).
func questionLine(q UserInputQuestion) string {
	if q.Header == "" || strings.Contains(q.Question, q.Header) {
		return q.Question
	}

	return q.Header + ": " + q.Question
}

// elicitKey is the index-keyed property name (duplicate question texts can
// never collide on the form).
func elicitKey(i int) string {
	return "q" + strconv.Itoa(i+1)
}

// strPtr is the optional-string helper (the SDK's pointer fields).
func strPtr(v string) *string {
	if v == "" {
		return nil
	}

	return &v
}
