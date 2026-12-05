package aethersdk

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// Call is one command a MockKernel received.
type Call struct {
	Command string
	Payload json.RawMessage
}

// MockKernel stands in for the kernel: say how each command answers, then pass Host to New.
type MockKernel struct {
	mu        sync.Mutex
	responder map[string]func(payload json.RawMessage) any
	calls     []Call
}

func NewMockKernel() *MockKernel {
	return &MockKernel{responder: map[string]func(json.RawMessage) any{}}
}

// Reply answers command with whatever respond returns: the kernel's own JSON, such as
// {"ok": true, "data": [...]}.
func (m *MockKernel) Reply(command string, respond func(payload json.RawMessage) any) *MockKernel {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responder[command] = respond
	return m
}

// Fail answers command with a refusal of this kind (capability, model, invalid_payload, db, ...).
func (m *MockKernel) Fail(command, kind, message string) *MockKernel {
	return m.Reply(command, func(json.RawMessage) any { return map[string]any{"error": message, "kind": kind} })
}

// Calls is every call made so far, in order.
func (m *MockKernel) Calls() []Call {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Call(nil), m.calls...)
}

// Host is the HostCommand to give to New.
func (m *MockKernel) Host(_ context.Context, request string) (string, error) {
	var envelope struct {
		Command string          `json:"command"`
		Payload json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal([]byte(request), &envelope); err != nil {
		return "", err
	}
	m.mu.Lock()
	m.calls = append(m.calls, Call{envelope.Command, envelope.Payload})
	respond := m.responder[envelope.Command]
	m.mu.Unlock()
	var reply any
	if respond == nil {
		reply = map[string]any{"error": fmt.Sprintf("unknown kernel command: %s", envelope.Command), "kind": "unknown_command"}
	} else {
		reply = respond(envelope.Payload)
	}
	out, err := json.Marshal(reply)
	return string(out), err
}
