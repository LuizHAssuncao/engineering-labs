package main

import (
	"fmt"
	"math/rand"
	"time"

	"example.org/lastcollection/internal/exercise"
	"example.org/lastcollection/internal/pickup"
)

type profile struct {
	name                 string
	rate, batch, seconds int
}

var normal = profile{"normal", 20, 1, 8}
var rush = profile{"rush", 100, 20, 12}

type visit struct {
	action          string
	merchant, depot int
	request         pickup.Request
	receipt         pickup.Booking
	windows         []pickup.Window
	elapsed         time.Duration
	status          int
	err             error
}

func plan(p profile, prefix string, seed int64) []visit {
	rng := rand.New(rand.NewSource(seed))
	jobs := make([]visit, p.rate*p.seconds)
	for i := range jobs {
		v := &jobs[i]
		v.depot = 1 + rng.Intn(32)
		slot := 1 + rng.Intn(4)
		if p.name == "rush" && rng.Intn(10) < 8 {
			v.depot, slot = 1, 4
		}
		switch i % 10 {
		case 0, 1, 4, 6, 8:
			v.action = "book"
			v.merchant = 1 + rng.Intn(800)
			v.request = pickup.Request{Reference: fmt.Sprintf("%s%d", prefix, i),
				WindowID: 4*(v.depot-1) + slot, Parcels: 1 + rng.Intn(4)}
		case 2, 5, 9:
			v.action = "list"
		default:
			v.action = "receipt"
			n := 1 + rng.Intn(16384)
			v.merchant = 1 + (n*71)%800
			v.request = pickup.Request{Reference: fmt.Sprintf("batch-%d", n), WindowID: 1 + (n*17)%128, Parcels: 1 + n%3}
		}
	}
	return jobs
}

func (v *visit) send(due time.Time) {
	switch v.action {
	case "book":
		v.receipt, v.status, v.err = exercise.Book(v.merchant, v.request)
	case "receipt":
		v.receipt, v.status, v.err = exercise.Fetch(v.merchant, v.request.Reference)
	case "list":
		v.windows, v.status, v.err = exercise.List(v.depot)
	}
	v.elapsed = time.Since(due)
}

func (v visit) success() bool {
	expected := 200
	if v.action == "book" {
		expected = 201
	}
	return v.err == nil && v.status == expected
}
