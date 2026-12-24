package store

import "testing"

func TestWaitingLeavesNothingBehind(t *testing.T) {
	var h hub
	a, forgetA := h.watch("run")
	b, forgetB := h.watch("run")
	forgetA()
	forgetA() // twice is harmless
	h.wake("run", "nobody waits for this")
	for _, c := range []<-chan struct{}{a, b} {
		select {
		case <-c:
		default:
			t.Fatal("a waiter was not woken")
		}
	}
	later, forgetLater := h.watch("run")
	forgetB() // belongs to the earlier wait
	select {
	case <-later:
		t.Fatal("woken by an old change")
	default:
	}
	if len(h.waiting) != 1 {
		t.Fatal("an old wait removed a new one")
	}
	forgetLater()
	if len(h.waiting) != 0 {
		t.Fatalf("%d waits left behind", len(h.waiting))
	}
}
