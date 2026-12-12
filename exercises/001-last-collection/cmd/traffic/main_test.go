package main

import (
	"testing"
	"time"

	"example.org/lastcollection/internal/pickup"
)

func TestProfiles(t *testing.T) {
	for _, p := range []profile{normal, rush} {
		jobs := plan(p, "example-", 42)
		counts := map[string]int{}
		for _, v := range jobs {
			counts[v.action]++
			if v.depot < 1 || v.depot > 32 {
				t.Fatal("unknown depot")
			}
		}
		n := p.rate * p.seconds
		if len(jobs) != n || counts["book"] != n/2 || counts["list"] != 3*n/10 || counts["receipt"] != n/5 {
			t.Fatal("unexpected traffic mix", counts)
		}
	}
}

func TestRunReport(t *testing.T) {
	times := make([]time.Duration, 100)
	for i := range times {
		times[i] = time.Duration(i+1) * time.Millisecond
	}
	if pct(times, 95) != 95*time.Millisecond || pct(times[:1], 99) != time.Millisecond {
		t.Fatal("wrong percentile")
	}
	s := summarize("total", []visit{
		{action: "book", status: 201, elapsed: 1},
		{action: "book", status: 200, elapsed: 2},
		{action: "list", status: 503, elapsed: 3},
		{action: "receipt"},
	}, time.Second)
	if s.failures != 3 || s.rate != 1 || s.p99 != 3 {
		t.Fatal(s)
	}
}

func TestInventory(t *testing.T) {
	s := state{windows: map[int]pickup.Window{1: {Available: 3}}}
	v := visit{action: "book", request: pickup.Request{WindowID: 1, Parcels: 2}}
	if !fits(s, []visit{v}) || fits(s, []visit{v, v}) {
		t.Fatal("unexpected inventory check")
	}
}
