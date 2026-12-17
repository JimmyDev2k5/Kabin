package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"kabin/internal/drivers"
	"os"
	"testing"
	"time"
)

func TestGuardRejectsToolAndDrift(t *testing.T) {
	for _, frame := range []string{
		`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"a","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"a","data":"hidden"}}}}`,
		`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"a","update":{"sessionUpdate":"agent_thought_chunk"}}}`,
		`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"a","update":{"sessionUpdate":"usage_update"}}}`,
		`{"jsonrpc":"2.0","id":42,"method":"session/request_permission"}`,
		`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"a","update":{"sessionUpdate":"config_option_update","configOptions":[]}}}`,
		`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"a","update":{"sessionUpdate":"tool_call"}}}`,
		`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"b","update":{"sessionUpdate":"agent_message_chunk"}}}`,
	} {
		ctx, cancel := context.WithCancel(context.Background())
		g := &plannerGuard{session: "a", asking: true, cancel: cancel}
		r, w := io.Pipe()
		c := makeClient(ctx, "r", "a", nil, r, nil, nil, nil, g)
		io.WriteString(w, frame+"\n"+`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"a","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"ok"}}}}`+"\n")
		w.Close()
		select {
		case <-c.Done():
		case <-time.After(time.Second):
			t.Fatal("blocked reader")
		}
		if !g.failed || ctx.Err() == nil || g.text.Len() != 0 {
			t.Fatal("proposal escaped guard")
		}
		cancel()
	}
}
func TestAgentEvidence(t *testing.T) {
	var s SessionNewResult
	json.Unmarshal([]byte(`{"models":{"currentModelId":"old"}}`), &s)
	if effective(s, PromptSelection{Model: "requested"}) || !effective(s, PromptSelection{Model: "old"}) {
		t.Fatal("model echo")
	}
}

// Run the test binary as a synthetic ACP peer. No installed CLI or account is used.
func TestPlannerPeer(t *testing.T) {
	mode := os.Getenv("KABIN_PLANNER_TEST_PEER")
	if mode == "" {
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		var msg RPCMessage
		if json.Unmarshal(scanner.Bytes(), &msg) != nil || msg.ID == nil {
			os.Exit(3)
		}
		result := "{}"
		switch msg.Method {
		case "session/new":
			result = `{"sessionId":"s","configOptions":[{"id":"model","type":"select","category":"model","currentValue":"fixture"}]}`
		case "session/prompt":
			if mode == "drift" {
				fmt.Println(`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"s","update":{"sessionUpdate":"config_option_update","configOptions":[{"id":"model","type":"select","category":"model","currentValue":"other"}]}}}`)
			}
			fmt.Println(`{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"s","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"verified"}}}}`)
			result = `{"stopReason":"end_turn"}`
		}
		fmt.Printf("{\"jsonrpc\":\"2.0\",\"id\":%s,\"result\":%s}\n", *msg.ID, result)
	}
	os.Exit(0)
}
func TestPlannerProcess(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"ok", "drift"} {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		cmd := drivers.AgentCommand{Program: exe, Args: []string{"-test.run=^TestPlannerPeer$"}, Env: map[string]string{"KABIN_PLANNER_TEST_PEER": mode}}
		out, err := PlanOnce(ctx, "fixture", cmd, PromptSelection{Model: "fixture"}, "synthetic")
		cancel()
		if mode == "ok" && (out != "verified" || err != nil) {
			t.Fatal(mode, out, err)
		}
		if mode == "drift" && (out != "" || err == nil) {
			t.Fatal(mode, out, err)
		}
	}
}
