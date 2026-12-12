//go:build acceptance

package exercise

import "testing"

func TestFinalCollection(t *testing.T) {
	f := setup(t, 11)
	results := simultaneous(20, f.request)
	ids := map[int64]bool{}
	for i, r := range results {
		if r.err != nil {
			t.Fatal(r.err)
		}
		req := f.request(i)
		got, code, err := Fetch(42, req.Reference)
		if err != nil {
			t.Fatal(err)
		}
		switch r.code {
		case 201:
			if r.receipt.Request != req || r.receipt.ID <= 0 || ids[r.receipt.ID] ||
				r.receipt.ChargeCents != 390 || code != 200 || got != r.receipt {
				t.Fatal("invalid confirmation", i)
			}
			ids[r.receipt.ID] = true
		case 409:
			if code != 404 {
				t.Fatal("declined booking visible", i)
			}
		default:
			t.Fatalf("expected confirmation or business refusal, got HTTP %d", r.code)
		}
	}
	if len(ids) != 5 {
		t.Fatal("expected five confirmations, got", len(ids))
	}
	f.check(t, 5, 10, 1950)
	req := f.request(30)
	req.Parcels = 1
	if _, status, err := Book(42, req); err != nil || status != 201 {
		t.Fatal(status, err)
	}
	f.check(t, 6, 11, 2295)
}
