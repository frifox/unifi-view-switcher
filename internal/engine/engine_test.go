package engine

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fake struct {
	mu    sync.Mutex
	shown []string
	fail  int
}

func (f *fake) Show(_ context.Context, target string, _ bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail > 0 {
		f.fail--
		return errors.New("boom")
	}
	f.shown = append(f.shown, target)
	return nil
}

func (f *fake) list() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.shown...)
}

func start(t *testing.T, f *fake, window time.Duration) (*Engine, func()) {
	e := New(f, "park", window)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { e.Run(ctx); close(done) }()
	stop := func() { cancel(); <-done }
	t.Cleanup(stop)
	// Let the startup switch happen, or a trigger fired at once replaces it.
	for end := time.Now().Add(time.Second); len(f.list()) == 0 && time.Now().Before(end); time.Sleep(time.Millisecond) {
	}
	return e, stop
}

const unit = 100 * time.Millisecond

func fire(e *Engine, target string, priority int) {
	e.Fire(Trigger{Rule: target, Target: target, Priority: priority, Hold: 4 * unit, Received: time.Now()})
	time.Sleep(unit / 2)
}

func want(t *testing.T, f *fake, w ...string) {
	t.Helper()
	got := f.list()
	if len(got) != len(w) {
		t.Fatalf("shown %v, want %v", got, w)
	}
	for i := range w {
		if got[i] != w[i] {
			t.Fatalf("shown %v, want %v", got, w)
		}
	}
}

func TestLatestWinsAndReturns(t *testing.T) {
	f := &fake{}
	e, _ := start(t, f, 2*unit)
	time.Sleep(unit / 2)
	fire(e, "a", 0)
	fire(e, "b", 0)
	want(t, f, "park", "a", "b")
	time.Sleep(5 * unit)
	want(t, f, "park", "a", "b", "park")
}

func TestSameTargetExtendsWithoutSwitching(t *testing.T) {
	f := &fake{}
	e, _ := start(t, f, 0)
	fire(e, "a", 0)
	time.Sleep(2 * unit)
	fire(e, "a", 0)
	time.Sleep(2 * unit) // past the first deadline, before the second
	want(t, f, "park", "a")
	time.Sleep(3 * unit)
	want(t, f, "park", "a", "park")
}

func TestPriorityOnlyWithinWindow(t *testing.T) {
	f := &fake{}
	e, _ := start(t, f, 2*unit)
	fire(e, "high", 1)
	fire(e, "low", 0) // within the window: ignored
	want(t, f, "park", "high")
	time.Sleep(2 * unit)
	fire(e, "low", 0) // later: latest wins
	want(t, f, "park", "high", "low")
	fire(e, "high", 1)
	want(t, f, "park", "high", "low", "high")
}

func TestShorterRuleDoesNotCutHold(t *testing.T) {
	f := &fake{}
	e, _ := start(t, f, 0)
	time.Sleep(unit / 2) // let the startup switch happen
	e.Fire(Trigger{Target: "a", Hold: 6 * unit})
	e.Fire(Trigger{Target: "a", Hold: unit})
	time.Sleep(3 * unit)
	want(t, f, "park", "a")
}

// switchLog records the verify flag of each call and fails on request.
type switchLog struct {
	mu     sync.Mutex
	fail   bool
	verify map[string]bool
}

func (s *switchLog) Show(_ context.Context, target string, verify bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail && target == "a" {
		return errors.New("boom")
	}
	s.verify[target] = verify
	return nil
}

func TestNewerOrderKeepsVerifyAfterFailure(t *testing.T) {
	s := &switchLog{fail: true, verify: map[string]bool{}}
	e := New(s, "park", 0)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { e.Run(ctx); close(done) }()
	defer func() { cancel(); <-done }()
	time.Sleep(unit / 2)
	fire(e, "a", 0)
	fire(e, "b", 0)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.verify["b"] {
		t.Fatal("the switch after a failure must verify")
	}
}

func TestRetriesAndRestoresOnExit(t *testing.T) {
	f := &fake{}
	e, stop := start(t, f, 0)
	time.Sleep(unit / 2)
	f.mu.Lock()
	f.fail = 1
	f.mu.Unlock()
	fire(e, "a", 0)
	time.Sleep(3 * unit)
	want(t, f, "park", "a")
	stop()
	want(t, f, "park", "a", "park")
}
