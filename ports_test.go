package main

import (
	"fmt"
	"net"
	"testing"
)

func portOf(ln net.Listener) int { return ln.Addr().(*net.TCPAddr).Port }

func TestListen(t *testing.T) {
	// The same port comes back after a restart, and two shares can run at once.
	a, err := listen(firstPort, false)
	if err != nil {
		t.Fatal(err)
	}
	want := portOf(a)
	if !inTossRange(want) {
		t.Fatalf("port %d is outside toss's range", want)
	}
	b, err := listen(firstPort, false)
	if err != nil {
		t.Fatal(err)
	}
	if p := portOf(b); !inTossRange(p) || p == want {
		t.Fatalf("second share got port %d, first has %d", p, want)
	}
	b.Close()
	a.Close()
	if a, err = listen(firstPort, false); err != nil {
		t.Fatal(err)
	}
	if portOf(a) != want {
		t.Fatalf("restart got port %d, want %d", portOf(a), want)
	}
	a.Close()
}

func TestListenExplicit(t *testing.T) {
	busy, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	p := portOf(busy)
	ln, err := listen(p, true)
	if err != nil {
		t.Fatal(err)
	}
	if !inTossRange(portOf(ln)) {
		t.Errorf("busy -p fell back to %d, want toss's range", portOf(ln))
	}
	ln.Close()
	busy.Close()
	if ln, err = listen(p, true); err != nil {
		t.Fatal(err)
	}
	if portOf(ln) != p {
		t.Errorf("-p %d got %d", p, portOf(ln))
	}
	ln.Close()
}

func TestListenRangeFull(t *testing.T) {
	for p := firstPort; p <= lastPort; p++ {
		if ln, err := net.Listen("tcp", fmt.Sprintf(":%d", p)); err == nil {
			defer ln.Close()
		}
	}
	ln, err := listen(firstPort, false)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if inTossRange(portOf(ln)) {
		t.Errorf("got %d from a full range", portOf(ln))
	}
}
