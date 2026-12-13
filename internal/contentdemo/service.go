package contentdemo

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

const MaxRevisions = 2

type Draft struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type Review struct {
	Verdict  string   `json:"verdict"`
	Findings []string `json:"findings"`
}

type Round struct {
	Number int     `json:"number"`
	Write  string  `json:"write,omitempty"`
	Draft  *Draft  `json:"draft,omitempty"`
	Audit  string  `json:"audit,omitempty"`
	Review *Review `json:"review,omitempty"`
}

type Run struct {
	ID       string                  `json:"id"`
	Topic    string                  `json:"topic"`
	Status   string                  `json:"status"`
	Prepare  string                  `json:"prepare"`
	Criteria []string                `json:"criteria,omitempty"`
	Rounds   [MaxRevisions + 1]Round `json:"rounds"`
	Error    string                  `json:"error,omitempty"`
}

type snapshots interface {
	LoadContentDemo(context.Context) ([]byte, error)
	SaveContentDemo(context.Context, []byte) error
}

type Service struct {
	store  snapshots
	ask    func(context.Context, string) (string, error)
	mu     sync.Mutex
	run    *Run
	stop   context.CancelFunc
	done   chan struct{}
	closed bool
}

func New(store snapshots, ask func(context.Context, string) (string, error)) *Service {
	return &Service{store: store, ask: ask}
}

func (s *Service) Latest() (*Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.run == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		data, err := s.store.LoadContentDemo(ctx)
		if err != nil || len(data) == 0 {
			return nil, err
		}
		var loaded Run
		if err := json.Unmarshal(data, &loaded); err != nil {
			return nil, err
		}
		if loaded.Status == "running" {
			loaded.interrupt("interrupted")
			if err := s.save(loaded); err != nil {
				return nil, err
			}
		}
		s.run = &loaded
	}
	// Each published draft, review and set of criteria is immutable.
	current := *s.run
	return &current, nil
}

func (s *Service) Start(topic string) (Run, error) {
	topic, err := normalizeTopic(topic)
	if err != nil {
		return Run{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.done != nil {
		return Run{}, errors.New("content demo already running or shutting down")
	}
	var key [16]byte
	if _, err := rand.Read(key[:]); err != nil {
		return Run{}, err
	}
	run := Run{ID: hex.EncodeToString(key[:]), Topic: topic, Status: "running", Prepare: "running"}
	for i := range run.Rounds {
		run.Rounds[i].Number = i + 1
	}
	run.Rounds[0].Write = "running"
	if err := s.save(run); err != nil {
		return Run{}, fmt.Errorf("save content demo: %w", err)
	}
	ctx, stop := context.WithCancel(context.Background())
	s.run, s.stop, s.done = &run, stop, make(chan struct{})
	go s.execute(ctx, run)
	return run, nil
}

func (s *Service) Cancel(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stop != nil && s.run != nil && s.run.ID == id && s.run.Status == "running" {
		s.stop()
	}
}

func (s *Service) Close() {
	s.mu.Lock()
	s.closed = true
	stop, done := s.stop, s.done
	s.mu.Unlock()
	if stop != nil {
		stop()
		<-done
	}
}

func (s *Service) save(run Run) error {
	data, err := json.Marshal(run)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.store.SaveContentDemo(ctx, data)
}

func (s *Service) publish(run Run) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.publishLocked(run)
}

func (s *Service) publishLocked(run Run) bool {
	err := s.save(run)
	if err != nil {
		run.interrupt("storage")
	}
	s.run = &run
	return err == nil
}

func (s *Service) execute(ctx context.Context, run Run) {
	s.work(ctx, &run)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.publishLocked(run)
	s.stop()
	close(s.done)
	s.stop, s.done = nil, nil
}

func (s *Service) work(ctx context.Context, run *Run) {
	// Both roles can begin with the topic. An actual review waits for their handoffs.
	type handoff struct {
		draft    *Draft
		criteria []string
		code     string
		writer   bool
	}
	first := make(chan handoff, 2)
	initialCtx, stop := context.WithCancel(ctx)
	defer stop()
	topic := run.Topic
	go func() {
		draft, code := s.write(initialCtx, topic, nil)
		first <- handoff{draft: draft, code: code, writer: true}
	}()
	go func() {
		criteria, code := s.prepare(initialCtx, topic)
		first <- handoff{criteria: criteria, code: code}
	}()
	var initialError string
	saved := true
	for range 2 {
		result := <-first
		if !saved {
			continue
		}
		if result.writer {
			run.Rounds[0].Draft = result.draft
			run.Rounds[0].Write = stepStatus(result.code)
		} else {
			run.Criteria = result.criteria
			run.Prepare = stepStatus(result.code)
		}
		if result.code != "" {
			initialError = result.code
		}
		saved = s.checkpoint(run)
		if !saved {
			stop()
		}
	}
	if !saved {
		return
	}
	if ctx.Err() != nil {
		run.interrupt("cancelled")
		return
	}
	if initialError != "" {
		run.interrupt(initialError)
		return
	}

	for i := range run.Rounds {
		round := &run.Rounds[i]
		if i > 0 {
			round.Write = "running"
			if !s.checkpoint(run) {
				return
			}
			draft, code := s.write(ctx, run.Topic, &run.Rounds[i-1])
			round.Draft, round.Write = draft, stepStatus(code)
			if code != "" {
				run.interrupt(code)
				return
			}
		}

		round.Audit = "running"
		if !s.checkpoint(run) {
			return
		}
		review, code := s.audit(ctx, run.Topic, run.Criteria, *round)
		round.Review, round.Audit = review, stepStatus(code)
		switch {
		case code != "":
			run.interrupt(code)
			return
		case review.Verdict == "pass":
			run.Status = "approved"
			return
		case i == MaxRevisions:
			run.Status = "needs_review"
			return
		}
	}
}

func (s *Service) checkpoint(run *Run) bool {
	if s.publish(*run) {
		return true
	}
	run.interrupt("storage")
	return false
}

func stepStatus(code string) string {
	switch code {
	case "":
		return "done"
	case "cancelled", "interrupted":
		return "stopped"
	default:
		return "failed"
	}
}

func (run *Run) interrupt(code string) {
	run.Error = code
	run.Status = "failed"
	if status := stepStatus(code); status == "stopped" {
		run.Status = code
	}
	end := func(step *string) {
		if *step == "running" {
			*step = stepStatus(code)
		}
	}
	end(&run.Prepare)
	for i := range run.Rounds {
		end(&run.Rounds[i].Write)
		end(&run.Rounds[i].Audit)
	}
}
