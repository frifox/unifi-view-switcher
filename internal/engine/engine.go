// Package engine decides what the viewport shows. One goroutine owns the state;
// a second performs switches so that a slow console never delays decisions.
package engine

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"
)

// Switcher puts a target on screen. verify asks it to re-check everything,
// for use after start, reconnect or failure.
type Switcher interface {
	Show(ctx context.Context, target string, verify bool) error
}

type Trigger struct {
	Rule, Source, Target string
	Priority             int
	Hold                 time.Duration
	Received             time.Time
}

type Status struct {
	Showing   string     `json:"showing"`
	Parked    bool       `json:"parked"`
	Until     *time.Time `json:"until,omitempty"`
	LastError string     `json:"lastError,omitempty"`
}

type order struct {
	target   string
	verify   bool
	received time.Time
}

type Engine struct {
	sw       Switcher
	park     string
	window   time.Duration
	triggers chan Trigger
	resync   chan struct{}
	status   chan chan Status
	results  chan error
	orders   chan order // holds only the newest order
	done     chan struct{}
	detached atomic.Bool
}

func New(sw Switcher, park string, priorityWindow time.Duration) *Engine {
	return &Engine{
		sw: sw, park: park, window: priorityWindow,
		triggers: make(chan Trigger, 64),
		resync:   make(chan struct{}, 1),
		status:   make(chan chan Status),
		results:  make(chan error),
		orders:   make(chan order, 1),
		done:     make(chan struct{}),
	}
}

// Fire queues a trigger. It reports false if the engine has stopped.
func (e *Engine) Fire(t Trigger) bool {
	select {
	case <-e.done:
		return false
	default:
	}
	select {
	case e.triggers <- t:
		return true
	case <-e.done:
		return false
	}
}

// Detach makes Run leave the screen alone when it ends, for when another
// engine is about to take over.
func (e *Engine) Detach() { e.detached.Store(true) }

// Resync re-applies the current target.
func (e *Engine) Resync() {
	select {
	case e.resync <- struct{}{}:
	default:
	}
}

func (e *Engine) Status() Status {
	reply := make(chan Status, 1)
	select {
	case e.status <- reply:
		return <-reply
	case <-e.done:
		return Status{}
	}
}

// Run blocks until ctx ends, then tries to put the parked target back.
func (e *Engine) Run(ctx context.Context) {
	var (
		current   = e.park
		priority  int
		switched  time.Time
		until     time.Time
		lastError string
	)
	timer := time.NewTimer(time.Hour)
	timer.Stop()

	applied := make(chan struct{})
	go func() { defer close(applied); e.apply(ctx) }()
	send := func(o order) {
		select {
		case old := <-e.orders:
			o.verify = o.verify || old.verify
		default:
		}
		e.orders <- o
	}
	send(order{target: current, verify: true})

	for {
		select {
		case <-ctx.Done():
			close(e.done)
			<-applied
			if e.detached.Load() {
				return
			}
			// Always: a pending switch back may not have been applied.
			c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := e.sw.Show(c, e.park, true); err != nil {
				slog.Error("could not restore the parked view on exit", "err", err)
			}
			return

		case t := <-e.triggers:
			now := time.Now()
			showing := !until.IsZero()
			same := t.Target == current
			if showing && !same && t.Priority < priority && now.Sub(switched) < e.window {
				slog.Info("trigger ignored, lower priority", "rule", t.Rule, "source", t.Source, "showing", current)
				continue
			}
			if t.Target == e.park {
				// A rule that points at the parked target ends the hold.
				until, priority = time.Time{}, 0
				timer.Stop()
			} else {
				end := now.Add(t.Hold)
				if same && showing && until.After(end) {
					end = until
				}
				until = end
				timer.Reset(time.Until(until))
				if same && showing {
					priority = max(priority, t.Priority)
				} else {
					priority = t.Priority
				}
			}
			slog.Info("trigger", "rule", t.Rule, "source", t.Source, "target", t.Target, "hold", t.Hold, "already_showing", same)
			if !same {
				current, switched = t.Target, now
				send(order{target: current, received: t.Received})
			}

		case <-timer.C:
			until, priority = time.Time{}, 0
			current, switched = e.park, time.Now()
			slog.Info("hold expired, returning to parked view")
			send(order{target: current})

		case <-e.resync:
			send(order{target: current, verify: true})

		case err := <-e.results:
			lastError = ""
			if err != nil {
				lastError = err.Error()
			}

		case reply := <-e.status:
			s := Status{Showing: current, Parked: current == e.park, LastError: lastError}
			if !until.IsZero() {
				u := until
				s.Until = &u
			}
			reply <- s
		}
	}
}

// apply performs orders one at a time, retrying until success or a newer order.
func (e *Engine) apply(ctx context.Context) {
	var next *order
	for {
		if next == nil {
			select {
			case <-ctx.Done():
				return
			case o := <-e.orders:
				next = &o
			}
		}
		o, backoff := *next, 250*time.Millisecond
		next = nil
		for {
			start := time.Now()
			c, cancel := context.WithTimeout(ctx, 10*time.Second)
			err := e.sw.Show(c, o.target, o.verify)
			cancel()
			if ctx.Err() != nil {
				return
			}
			select {
			case e.results <- err:
			case <-ctx.Done():
				return
			}
			if err == nil {
				level := slog.LevelInfo
				if o.verify && o.received.IsZero() {
					level = slog.LevelDebug // routine re-check
				}
				args := []any{"target", o.target, "request_ms", time.Since(start).Milliseconds()}
				if !o.received.IsZero() {
					args = append(args, "since_trigger_ms", time.Since(o.received).Milliseconds())
				}
				slog.Log(ctx, level, "switched", args...)
				break
			}
			slog.Error("switch failed", "target", o.target, "err", err, "retry_in", backoff)
			o.verify = true
			select {
			case <-ctx.Done():
				return
			case n := <-e.orders:
				n.verify = n.verify || o.verify
				next = &n
			case <-time.After(backoff):
			}
			if next != nil {
				break
			}
			backoff = min(backoff*2, 5*time.Second)
		}
	}
}
