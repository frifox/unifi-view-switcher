package app

import (
	"strings"
	"testing"
	"time"
)

func TestToken(t *testing.T) {
	now := time.Now()
	good := newToken("k", now)
	if !validToken("k", good, now) {
		t.Fatal("fresh token refused")
	}
	parts := strings.Split(good, ".")
	none := jwtEncoding.EncodeToString([]byte(`{"alg":"none"}`)) + "." + parts[1] + "."
	forged := parts[0] + "." + jwtEncoding.EncodeToString([]byte(`{"exp":9999999999}`)) + "." + parts[2]
	for name, bad := range map[string]string{
		"empty": "", "garbage": "a.b.c", "alg none": none, "changed claims": forged,
		"other key": newToken("other", now), "expired": newToken("k", now.Add(-tokenLife-time.Minute)),
	} {
		if validToken("k", bad, now) {
			t.Error("accepted:", name)
		}
	}
	if validToken("", newToken("", now), now) {
		t.Error("accepted with no key")
	}
}
