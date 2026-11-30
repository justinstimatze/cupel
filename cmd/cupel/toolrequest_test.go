package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestToolRequestForcesTheToolOnHaiku(t *testing.T) {
	r := toolRequest("claude-haiku-5-5", "sys", "p", 260, lensVerdictTool)
	if r.ToolChoice.Type != "tool" || r.ToolChoice.Name != "verdict" || r.OutputConfig != nil || r.MaxTokens != 260 {
		t.Errorf("haiku request = %+v", r)
	}
	if r.System[0].CacheControl == nil || r.System[0].Text != "sys" {
		t.Errorf("system block = %+v", r.System[0])
	}
	if r.Tools[0].Strict {
		t.Error("forced path should not mark the tool strict")
	}
}

func TestToolRequestUsesAStrictAutoToolOnSonnet(t *testing.T) {
	r := toolRequest("claude-sonnet-5-5", "sys", "p", 520, criticProposalTool)
	if r.ToolChoice.Type != "auto" || r.OutputConfig["effort"] != "low" || r.MaxTokens != 520+4096 {
		t.Errorf("sonnet request = %+v", r)
	}
	if !r.Tools[0].Strict || r.Tools[0].InputSchema["additionalProperties"] != false {
		t.Errorf("tool = %+v", r.Tools[0])
	}
	if req := r.Tools[0].InputSchema["required"].([]string); len(req) != 2 {
		t.Errorf("strict schema required = %v, want every property", req)
	}
	if _, ok := criticProposalTool.InputSchema["additionalProperties"]; ok {
		t.Error("closedSchema must not modify the shared tool definition")
	}
	if !strings.Contains(r.System[0].Text, "calling the proposal tool") {
		t.Errorf("system = %q", r.System[0].Text)
	}
}

func TestToolInputSkipsThinkingAndOtherTools(t *testing.T) {
	var mr msgResp
	_ = json.Unmarshal([]byte(`{"content":[{"type":"thinking"},{"type":"tool_use","name":"other","input":{"a":1}},{"type":"tool_use","name":"verdict","input":{"fires":true}}]}`), &mr)
	if got := string(mr.toolInput("verdict")); got != `{"fires":true}` {
		t.Errorf("toolInput = %s", got)
	}
	if mr.toolInput("missing") != nil {
		t.Error("absent tool should give nil")
	}
}

func TestStrictLensSchemaRequiresEngineAndConfidence(t *testing.T) {
	r := toolRequest("claude-sonnet-5-5", "s", "p", 260, lensVerdictTool)
	req := r.Tools[0].InputSchema["required"].([]string)
	if strings.Join(req, ",") != "confidence,engine,fires,why" {
		t.Errorf("required = %v", req)
	}
	if got := lensVerdictTool.InputSchema["required"].([]string); len(got) != 1 {
		t.Errorf("shared lens tool modified: required = %v", got)
	}
}
