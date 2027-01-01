package app

import (
	"testing"

	"github.com/frifox/unifi-view-switcher/internal/config"
)

func TestRankFollowsOrder(t *testing.T) {
	rules := []config.Rule{{Name: "first", Priority: 0}, {Name: "second", Priority: 99}}
	if a, b := rank(rules, rules[0]), rank(rules, rules[1]); a <= b || b <= 0 {
		t.Fatalf("first=%d second=%d", a, b)
	}
	if got := rank(rules, config.Rule{Name: "test from UI", Priority: 1 << 20}); got != 1<<20 {
		t.Fatal(got)
	}
}
