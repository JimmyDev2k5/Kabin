package orchestrator

import (
	"sync"
	"sync/atomic"
	"time"

	"kabin/internal/acp"
)

// EventEmitter abstracts Wails runtime.EventsEmit for testing.
type EventEmitter interface {
	Emit(eventName string, payload any)
}

// TelemetryAgentState holds fixed-size hot state for 3D Office & Pipeline views.
type TelemetryAgentState struct {
	AgentID              string `json:"agentId"`
	CLIID                string `json:"cliId"`
	Status               string `json:"status"`
	ActiveTool           string `json:"activeTool,omitempty"`
	HasPendingPermission bool   `json:"hasPendingPermission"`
	DiffCount            int    `json:"diffCount"`
}

// TelemetrySnapshot is emitted on kabin:telemetry (max 10Hz, only on state changes).
type TelemetrySnapshot struct {
	RunID            string                         `json:"runId"`
	RunStatus        string                         `json:"runStatus"`
	Agents           map[string]TelemetryAgentState `json:"agents"`
	OverlappingFiles []string                       `json:"overlappingFiles,omitempty"`
}

// StreamDelta is emitted on kabin:stream with a monotonic sequence number.
type StreamDelta struct {
	RunID       string `json:"runId"`
	AgentID     string `json:"agentId"`
	Seq         int64  `json:"seq"`
	Kind        string `json:"kind"`
	PayloadJSON string `json:"payloadJson"`
}

// Batcher coalesces telemetry updates at max 10Hz only when state changes,
// while emitting permission and stream deltas immediately.
type Batcher struct {
	emitter EventEmitter
	seq     atomic.Int64

	mu      sync.Mutex
	dirty   bool
	pending *TelemetrySnapshot

	stopOnce sync.Once
	stopCh   chan struct{}
}

// NewBatcher starts a 100ms change-driven telemetry flush loop.
func NewBatcher(emitter EventEmitter) *Batcher {
	b := &Batcher{
		emitter: emitter,
		stopCh:  make(chan struct{}),
	}
	go b.loop()
	return b
}

func (b *Batcher) loop() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			b.Flush()
		case <-b.stopCh:
			b.Flush()
			return
		}
	}
}

// Close stops the batcher and flushes any final pending telemetry snapshot.
func (b *Batcher) Close() {
	b.stopOnce.Do(func() {
		close(b.stopCh)
	})
}

// MarkDirty stages a TelemetrySnapshot to be emitted on the next 100ms tick.
func (b *Batcher) MarkDirty(snap TelemetrySnapshot) {
	clonedAgents := make(map[string]TelemetryAgentState, len(snap.Agents))
	for k, v := range snap.Agents {
		clonedAgents[k] = v
	}
	copySnap := TelemetrySnapshot{
		RunID:            snap.RunID,
		RunStatus:        snap.RunStatus,
		Agents:           clonedAgents,
		OverlappingFiles: append([]string(nil), snap.OverlappingFiles...),
	}

	b.mu.Lock()
	b.pending = &copySnap
	b.dirty = true
	b.mu.Unlock()
}

// Flush immediately emits any pending dirty telemetry snapshot.
func (b *Batcher) Flush() {
	b.mu.Lock()
	if !b.dirty || b.pending == nil {
		b.mu.Unlock()
		return
	}
	snap := *b.pending
	b.dirty = false
	b.mu.Unlock()

	if b.emitter != nil {
		b.emitter.Emit("kabin:telemetry", snap)
	}
}

// EmitPermission sends kabin:permission immediately.
func (b *Batcher) EmitPermission(req acp.PendingPermission) {
	if b.emitter != nil {
		b.emitter.Emit("kabin:permission", req)
	}
}

// EmitStream sends kabin:stream with a monotonic sequence number.
func (b *Batcher) EmitStream(delta StreamDelta) {
	delta.Seq = b.seq.Add(1)
	if b.emitter != nil {
		b.emitter.Emit("kabin:stream", delta)
	}
}
