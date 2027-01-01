package app

import (
	"slices"
	"sync"
	"time"

	"github.com/frifox/unifi-view-switcher/internal/protect"
)

const logSize = 300

// Entry is one line of the activity log shown in the UI.
type Entry struct {
	Time    time.Time `json:"time"`
	Kind    string    `json:"kind"` // detection, webhook, switch, error
	Camera  string    `json:"camera,omitempty"`
	Types   []string  `json:"types,omitempty"`
	Trigger string    `json:"trigger,omitempty"`
	Target  string    `json:"target,omitempty"`
	Rules   []string  `json:"rules,omitempty"`
	Message string    `json:"message,omitempty"`
	eventID string
}

// EventLog keeps recent activity in memory. A nil log discards everything.
type EventLog struct {
	mu      sync.Mutex
	entries []Entry // oldest first
}

func (l *EventLog) Add(e Entry) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.add(e)
}

func (l *EventLog) add(e Entry) {
	e.Time = time.Now()
	l.entries = append(l.entries, e)
	if len(l.entries) > logSize {
		l.entries = slices.Delete(l.entries, 0, len(l.entries)-logSize)
	}
}

// Detection records one entry per Protect event, completed by its updates.
// The time stays that of the first message.
func (l *EventLog) Detection(ev protect.Event, camera string, fired []string) {
	if l == nil {
		return
	}
	types := ev.SmartDetectTypes
	if len(types) == 0 {
		types = []string{ev.Type}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := len(l.entries) - 1; i >= 0; i-- {
		if e := &l.entries[i]; e.eventID == ev.ID {
			e.Types = slices.Clone(types)
			e.Rules = append(e.Rules, fired...)
			return
		}
	}
	l.add(Entry{Kind: "detection", Camera: camera, Types: slices.Clone(types), Rules: fired, eventID: ev.ID})
}

// Recent returns the entries, newest first.
func (l *EventLog) Recent() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Entry, 0, len(l.entries))
	for i := len(l.entries) - 1; i >= 0; i-- {
		e := l.entries[i]
		e.Types, e.Rules = slices.Clone(e.Types), slices.Clone(e.Rules)
		out = append(out, e)
	}
	return out
}
