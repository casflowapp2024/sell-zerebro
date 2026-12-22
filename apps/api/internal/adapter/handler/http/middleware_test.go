package httphandler

import (
	"testing"
	"time"
)

func TestSlidingWindowLimiterAllowsUpToLimit(t *testing.T) {
	l := newSlidingWindowLimiter(3, time.Minute)

	for i := 0; i < 3; i++ {
		if !l.Allow("1.2.3.4") {
			t.Fatalf("expected request %d to be allowed", i+1)
		}
	}
	if l.Allow("1.2.3.4") {
		t.Fatalf("expected the 4th request within the window to be rejected")
	}
}

func TestSlidingWindowLimiterTracksKeysIndependently(t *testing.T) {
	l := newSlidingWindowLimiter(1, time.Minute)

	if !l.Allow("1.2.3.4") {
		t.Fatalf("expected first request from 1.2.3.4 to be allowed")
	}
	if l.Allow("1.2.3.4") {
		t.Fatalf("expected second request from 1.2.3.4 to be rejected")
	}
	if !l.Allow("5.6.7.8") {
		t.Fatalf("expected first request from a different key to be allowed")
	}
}

func TestSlidingWindowLimiterForgetsRequestsOutsideTheWindow(t *testing.T) {
	l := newSlidingWindowLimiter(1, 10*time.Millisecond)

	if !l.Allow("1.2.3.4") {
		t.Fatalf("expected first request to be allowed")
	}
	if l.Allow("1.2.3.4") {
		t.Fatalf("expected immediate second request to be rejected")
	}

	time.Sleep(20 * time.Millisecond)
	if !l.Allow("1.2.3.4") {
		t.Fatalf("expected request after the window elapsed to be allowed again")
	}
}
