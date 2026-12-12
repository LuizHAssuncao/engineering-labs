//go:build integration

package exercise

import (
	"testing"

	"example.org/lastcollection/internal/pickup"
)

func TestCollectionDay(t *testing.T) {
	windows, status, err := List(1)
	if err != nil || status != 200 || len(windows) != 4 {
		t.Fatal(windows, status, err)
	}
	for i, w := range windows {
		if w.ID != i+1 || w.BaseCents != 350+i*50 || w.Available < 0 ||
			w.Available > 4000 || w.StartsAt.UTC().Hour() != 14+2*i {
			t.Fatal(w)
		}
	}
	b, status, err := Fetch(72, "batch-1")
	if err != nil || status != 200 || b.ID != 1 || b.MerchantID != 72 || b.WindowID != 18 || b.Parcels != 2 || b.ChargeCents != 470 {
		t.Fatal(b, status, err)
	}
	if _, status, err := Fetch(73, "batch-1"); err != nil || status != 404 {
		t.Fatal(status, err)
	}
	if _, status, err := List(9999); err != nil || status != 404 {
		t.Fatal(status, err)
	}
}

func TestMerchantReceipts(t *testing.T) {
	f := setup(t, 4)
	req := f.request(1)
	expect := func(merchant int, r pickup.Request, code int) pickup.Booking {
		t.Helper()
		b, status, err := Book(merchant, r)
		if err != nil || status != code {
			t.Fatalf("want %d, received %d, %v", code, status, err)
		}
		return b
	}
	invalid := req
	invalid.Parcels = 13
	expect(42, invalid, 400)
	expect(9999, req, 404)
	invalid = req
	invalid.WindowID = 2147483647
	expect(42, invalid, 404)
	first := expect(42, req, 201)
	if first.ID < 1 || first.MerchantID != 42 || first.Request != req || first.ChargeCents != 390 {
		t.Fatal(first)
	}
	if got, code, err := Fetch(42, req.Reference); err != nil || got != first || code != 200 {
		t.Fatal(got, code, err)
	}
	if got := expect(42, req, 200); got != first {
		t.Fatal(got)
	}
	changed := req
	changed.Parcels = 1
	expect(42, changed, 409)
	changed = req
	changed.WindowID = 1
	expect(42, changed, 409)
	second := expect(43, req, 201)
	if second.ID == first.ID || second.ChargeCents != 400 || second.MerchantID != 43 {
		t.Fatal(second)
	}
	expect(42, f.request(2), 409)
	if _, status, err := Fetch(42, f.request(2).Reference); err != nil || status != 404 {
		t.Fatal(status, err)
	}
	if got := expect(42, req, 200); got != first {
		t.Fatal(got)
	}
	f.check(t, 2, 4, 790)
}

func TestResubmission(t *testing.T) {
	f := setup(t, 2)
	req := f.request(1)
	results := simultaneous(12, func(int) pickup.Request { return req })
	created := 0
	for _, r := range results {
		if r.err != nil || r.receipt != results[0].receipt || r.receipt.Request != req ||
			(r.code != 200 && r.code != 201) {
			t.Fatalf("unexpected receipt %+v", r)
		}
		if r.code == 201 {
			created++
		}
	}
	if created != 1 {
		t.Fatal("new receipts", created)
	}
	f.check(t, 1, 2, 390)
}
