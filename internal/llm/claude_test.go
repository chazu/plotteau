package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// fakeAPI is a server in the place of the Claude API. It keeps the last
// request and gives a fixed answer.
type fakeAPI struct {
	status int
	answer string
	stop   string
	body   map[string]any
	header http.Header
}

func (f *fakeAPI) client(t *testing.T, model string) *Claude {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		f.body = map[string]any{}
		_ = json.Unmarshal(raw, &f.body)
		f.header = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		if f.status != 0 && f.status != http.StatusOK {
			w.WriteHeader(f.status)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"bad key"}}`))
			return
		}
		stop := f.stop
		if stop == "" {
			stop = "end_turn"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
			"content":     []map[string]any{{"type": "thinking", "thinking": "", "signature": "s"}, {"type": "text", "text": f.answer}},
			"stop_reason": stop,
			"usage":       map[string]any{"input_tokens": 10, "output_tokens": 5},
		})
	}))
	t.Cleanup(srv.Close)
	return NewClaude(model, option.WithBaseURL(srv.URL), option.WithAPIKey("test-key"), option.WithMaxRetries(0))
}

func TestCompleteList(t *testing.T) {
	api := &fakeAPI{answer: `{"items":["One version.","  Another version.  ",""]}`}
	c := api.client(t, "")
	req := Build(Versions, Context{Brief: "Beats:\n1. A loves B.", Beat: 1})
	reply, err := c.Complete(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.Items) != 2 || reply.Items[1] != "Another version." || reply.Model != "claude-opus-5-5" {
		t.Fatalf("reply: %+v", reply)
	}
	// The request names the default model, asks for low effort and a list,
	// and turns on the fallback for a declined request.
	if api.body["model"] != DefaultModel {
		t.Errorf("model: %v", api.body["model"])
	}
	oc, _ := api.body["output_config"].(map[string]any)
	if oc["effort"] != "low" {
		t.Errorf("effort: %v", oc)
	}
	format, _ := oc["format"].(map[string]any)
	if format["type"] != "json_schema" || format["schema"] == nil {
		t.Errorf("format: %v", format)
	}
	if api.body["fallbacks"] != "default" || !strings.Contains(api.header.Get("anthropic-beta"), "server-side-fallback") {
		t.Errorf("fallbacks: %v, beta %q", api.body["fallbacks"], api.header.Get("anthropic-beta"))
	}
	if _, ok := api.body["thinking"]; ok {
		t.Error("the request must not set thinking: the model decides")
	}
	msgs, _ := json.Marshal(api.body["messages"])
	if !strings.Contains(string(msgs), "A loves B.") || !strings.Contains(string(msgs), "three versions of beat 1") {
		t.Errorf("messages: %s", msgs)
	}
}

func TestCompleteText(t *testing.T) {
	api := &fakeAPI{answer: "  A synopsis.  "}
	c := api.client(t, "claude-haiku-5-5")
	reply, err := c.Complete(context.Background(), Build(Synopsis, Context{Brief: "x"}))
	if err != nil || reply.Text != "A synopsis." {
		t.Fatalf("reply %+v, err %v", reply, err)
	}
	oc, _ := api.body["output_config"].(map[string]any)
	if _, ok := oc["format"]; ok {
		t.Error("a text request must not ask for a JSON format")
	}
	// This model has no fallback on the server.
	if _, ok := api.body["fallbacks"]; ok || api.body["model"] != "claude-haiku-5-5" {
		t.Errorf("model %v, fallbacks %v", api.body["model"], api.body["fallbacks"])
	}
}

func TestCompleteErrors(t *testing.T) {
	api := &fakeAPI{status: http.StatusUnauthorized}
	_, err := api.client(t, "").Complete(context.Background(), Build(Rewrite, Context{}))
	if err == nil || !strings.Contains(err.Error(), "ANTHROPIC_API_KEY") {
		t.Errorf("a 401 should tell how to give credentials: %v", err)
	}

	api = &fakeAPI{answer: "", stop: "refusal"}
	_, err = api.client(t, "").Complete(context.Background(), Build(Rewrite, Context{}))
	if err == nil || !strings.Contains(err.Error(), "declined") {
		t.Errorf("refusal: %v", err)
	}

	api = &fakeAPI{answer: "not json"}
	_, err = api.client(t, "").Complete(context.Background(), Build(Questions, Context{}))
	if err == nil || !strings.Contains(err.Error(), "not a list") {
		t.Errorf("a wrong list: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	api = &fakeAPI{answer: "x"}
	_, err = api.client(t, "").Complete(ctx, Build(Rewrite, Context{}))
	if err == nil || err.Error() != "stopped" {
		t.Errorf("a stopped request: %v", err)
	}
}

func TestBuild(t *testing.T) {
	for _, info := range Tasks {
		req := Build(info.Task, Context{Brief: "BRIEF", Beat: 2})
		if req.List != info.List {
			t.Errorf("%s: list %v, want %v", info.Name, req.List, info.List)
		}
		if !strings.Contains(req.Prompt, "<plot>\nBRIEF\n</plot>") || req.System == "" {
			t.Errorf("%s: prompt %q", info.Name, req.Prompt)
		}
	}
	mid := Build(Between, Context{Beat: 2})
	last := Build(Between, Context{Beat: 2, Last: true})
	if !strings.Contains(mid.Prompt, "beat 3") || !strings.Contains(last.Prompt, "last beat") {
		t.Errorf("between: %q / %q", mid.Prompt, last.Prompt)
	}
}
