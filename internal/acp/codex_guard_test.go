package acp

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestNoPlannerTools(t *testing.T) {
	for _, message := range []string{
		`{"id":32,"method":"item/commandExecution/requestApproval"}`,
		`{"method":"item/started","params":{"threadId":"t","turnId":"a","item":{"type":"commandExecution","id":"1"}}}`,
		`{"method":"item/started","params":{"threadId":"t","turnId":"a","item":{"type":"mcpToolCall","id":"1"}}}`,
		`{"method":"thread/settings/updated","params":{"threadId":"t"}}`,
		`{"method":"item/started","params":{"threadId":"foreign","turnId":"a","item":{"type":"agentMessage","id":"1"}}}`,
	} {
		transcript := `{"id":1,"result":{"turn":{"id":"a"}}}
{"method":"turn/started","params":{"threadId":"t","turn":{"id":"a"}}}
` + message + `
{"method":"item/started","params":{"threadId":"t","turnId":"a","item":{"type":"agentMessage","id":"2"}}}
{"method":"item/completed","params":{"threadId":"t","turnId":"a","item":{"type":"agentMessage","id":"2","text":"unexpected"}}}
{"method":"turn/completed","params":{"threadId":"t","turn":{"id":"a","status":"completed"}}}
`
		s := newPlanServer(strings.NewReader(transcript), io.Discard)
		s.thread = "t"
		if v, e := s.prompt("synthetic"); e == nil || v != "" {
			t.Fatal("accepted", message)
		}
	}
}
func TestEffectiveToolPolicy(t *testing.T) {
	flags := object{}
	for _, k := range disabled {
		flags[k] = false
	}
	cfg := object{"sandbox_mode": "read-only", "web_search": "disabled", "approval_policy": "never", "model_provider": "openai", "sqlite_home": "tmp", "log_dir": "tmp", "features": flags, "plugins": object{}, "mcp_servers": object{}, "notify": []string{}, "model_providers": object{}}
	valid := func() bool { b, _ := json.Marshal(object{"config": cfg}); return validPlanConfig(b, "tmp") }
	if !valid() {
		t.Fatal("fixture rejected")
	}
	for _, flag := range disabled {
		flags[flag] = true
		if valid() {
			t.Fatal(flag)
		}
		flags[flag] = false
	}
	for k, v := range (object{"openai_base_url": "foreign", "instructions": "outside", "plugins": object{"x": object{"enabled": true}}, "mcp_servers": object{"x": object{}}, "log_dir": "foreign", "notify": []string{"external"}}) {
		old := cfg[k]
		cfg[k] = v
		if valid() {
			t.Fatal(k)
		}
		cfg[k] = old
	}
}
