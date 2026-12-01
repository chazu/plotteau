package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// DefaultModel is the model that plotteau asks when the user names none.
const DefaultModel = "claude-opus-5-5"

// Claude is an Assistant that asks the Claude API.
type Claude struct {
	client anthropic.Client
	model  string
}

// NewClaude makes an assistant for a model. The client reads its
// credentials from the environment, as the Anthropic SDK does: an API key in
// ANTHROPIC_API_KEY, or a profile from "ant auth login". The options are for
// tests.
func NewClaude(model string, opts ...option.RequestOption) *Claude {
	if model == "" {
		model = DefaultModel
	}
	return &Claude{client: anthropic.NewClient(opts...), model: model}
}

// Model returns the id of the model.
func (c *Claude) Model() string { return c.model }

// listSchema is the form of a list answer.
var listSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"items": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
	},
	"required":             []string{"items"},
	"additionalProperties": false,
}

// serverFallback reports whether the API can pass a request that the model
// declines to a second model. Only these model families have the feature.
func serverFallback(model string) bool {
	for _, p := range []string{"claude-opus-5", "claude-sonnet-5-5", "claude-fable-5-1", "claude-fable-5-2"} {
		if strings.HasPrefix(model, p) {
			return true
		}
	}
	return false
}

// Complete sends one request and waits for the full answer.
func (c *Claude) Complete(ctx context.Context, req Request) (Reply, error) {
	params := anthropic.BetaMessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 8000,
		System:    []anthropic.BetaTextBlockParam{{Text: req.System}},
		Messages: []anthropic.BetaMessageParam{
			anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(req.Prompt)),
		},
		// The answers are short pieces of prose for a person who waits at a
		// terminal, so low effort is the right trade.
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortLow},
	}
	if req.List {
		params.OutputConfig.Format = anthropic.BetaJSONOutputFormatParam{Schema: listSchema}
	}
	if serverFallback(c.model) {
		// A plot can have a crime or a death in it. If a safety classifier
		// declines such a request by mistake, the API asks a second model.
		params.Fallbacks = anthropic.BetaFallbacksParamOfDefault()
		params.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
	}
	resp, err := c.client.Beta.Messages.New(ctx, params)
	if err != nil {
		return Reply{}, explain(err, c.model)
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		return Reply{}, errors.New("Claude declined this request")
	}
	var text strings.Builder
	for _, block := range resp.Content {
		if tb, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			text.WriteString(tb.Text)
		}
	}
	reply := Reply{Model: string(resp.Model)}
	if !req.List {
		reply.Text = strings.TrimSpace(text.String())
		if reply.Text == "" {
			return Reply{}, errors.New("Claude gave an empty answer")
		}
		return reply, nil
	}
	var out struct {
		Items []string `json:"items"`
	}
	if err := json.Unmarshal([]byte(text.String()), &out); err != nil {
		if resp.StopReason == anthropic.BetaStopReasonMaxTokens {
			return Reply{}, errors.New("the answer was too long and the API cut it off")
		}
		return Reply{}, fmt.Errorf("the answer was not a list: %w", err)
	}
	for _, it := range out.Items {
		if it = strings.TrimSpace(it); it != "" {
			reply.Items = append(reply.Items, it)
		}
	}
	if len(reply.Items) == 0 {
		return Reply{}, errors.New("Claude gave an empty list")
	}
	return reply, nil
}

// explain writes an API error as a message that tells the user what to do.
func explain(err error, model string) error {
	if errors.Is(err, context.Canceled) {
		return errors.New("stopped")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("the Claude API did not answer in time")
	}
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		var netErr net.Error
		if errors.As(err, &netErr) {
			return fmt.Errorf("no connection to the Claude API: %s", firstLine(err))
		}
		// The SDK has no public type for "no credentials", so the words of
		// the error decide whether to add the hint.
		if strings.Contains(err.Error(), "credentials") {
			return errors.New("the assistant has no credentials for the Claude API: set ANTHROPIC_API_KEY, or run “ant auth login”")
		}
		return fmt.Errorf("the request to the Claude API did not work: %s", firstLine(err))
	}
	switch code := apiErr.StatusCode; {
	case code == 401 || code == 403:
		return errors.New("the Claude API did not accept the credentials: set ANTHROPIC_API_KEY, or run “ant auth login”")
	case code == 404:
		return fmt.Errorf("the Claude API does not know the model %q: give a different one with -model", model)
	case code == 429:
		return errors.New("the Claude API has too many requests at this time: try again in a minute")
	case code >= 500:
		return fmt.Errorf("the Claude API has a problem at this time (status %d): try again", code)
	}
	return fmt.Errorf("the Claude API refused the request (status %d): %s", apiErr.StatusCode, firstLine(apiErr))
}

func firstLine(err error) string {
	line, _, _ := strings.Cut(err.Error(), "\n")
	return strings.TrimSpace(line)
}
