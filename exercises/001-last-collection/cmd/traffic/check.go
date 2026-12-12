package main

import (
	"context"
	"fmt"
	"time"

	"example.org/lastcollection/internal/exercise"
	"example.org/lastcollection/internal/pickup"
	"github.com/jackc/pgx/v5"
)

// Compare public responses with the database and the published tariffs.
type state struct {
	count   int
	windows map[int]pickup.Window
}

func snapshot(ctx context.Context, db *pgx.Conn) (state, error) {
	s := state{windows: make(map[int]pickup.Window)}
	rows, err := db.Query(ctx, `
        SELECT w.id, w.starts_at, w.parcel_limit-w.reserved, w.base_cents,
               count(b.id), coalesce(sum(b.parcels),0)=w.reserved,
               count(b.id)=count(c.booking_id) AND
               coalesce(bool_and(c.amount_cents=w.base_cents+b.parcels*m.parcel_rate_cents),true)
        FROM pickup_windows w LEFT JOIN bookings b ON b.window_id=w.id
        LEFT JOIN charges c ON c.booking_id=b.id LEFT JOIN merchants m ON m.id=b.merchant_id
        GROUP BY w.id`)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var w pickup.Window
		var count int
		var totals, charges bool
		if err := rows.Scan(&w.ID, &w.StartsAt, &w.Available, &w.BaseCents, &count, &totals, &charges); err != nil {
			return s, err
		}
		if !totals || !charges || w.Available < 0 {
			return s, fmt.Errorf("window %d accounting mismatch", w.ID)
		}
		s.windows[w.ID] = w
		s.count += count
	}
	if err := rows.Err(); err != nil {
		return s, err
	}
	if len(s.windows) != 128 || s.count < 16384 {
		return s, fmt.Errorf("unexpected dataset, use make reset")
	}
	return s, nil
}

func checkWindows(depot int, got []pickup.Window, before, after state) error {
	if len(got) != 4 {
		return fmt.Errorf("depot %d returned %d windows", depot, len(got))
	}
	for i, w := range got {
		id := 4*(depot-1) + i + 1
		start, end := before.windows[id], after.windows[id]
		if w.ID != id || !w.StartsAt.Equal(start.StartsAt) || w.BaseCents != start.BaseCents ||
			w.Available > start.Available || w.Available < end.Available {
			return fmt.Errorf("invalid availability for depot %d, window %d", depot, id)
		}
	}
	return nil
}

func reconcile(db *pgx.Conn, prefix string, jobs []visit, before state) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	after, err := snapshot(ctx, db)
	if err != nil {
		return err
	}
	rows, err := db.Query(ctx, `
        SELECT b.id,b.merchant_id,b.reference,b.window_id,b.parcels,c.amount_cents
        FROM bookings b JOIN charges c ON c.booking_id=b.id
        WHERE b.reference LIKE $1`, prefix+"%")
	if err != nil {
		return err
	}
	defer rows.Close()
	stored := map[string]pickup.Booking{}
	for rows.Next() {
		var b pickup.Booking
		if err := rows.Scan(&b.ID, &b.MerchantID, &b.Reference, &b.WindowID, &b.Parcels, &b.ChargeCents); err != nil {
			return err
		}
		stored[b.Reference] = b
	}
	if err := rows.Err(); err != nil {
		return err
	}
	delta := map[int]int{}
	accepted := 0
	for _, v := range jobs {
		if !v.success() {
			continue
		}
		if v.action == "list" {
			if err := checkWindows(v.depot, v.windows, before, after); err != nil {
				return err
			}
			continue
		}
		req := v.request
		amount := 350 + 50*((req.WindowID-1)%4) + (35+5*(v.merchant%8))*req.Parcels
		b := v.receipt
		if b.ID <= 0 || b.Request != req || b.MerchantID != v.merchant || b.ChargeCents != amount {
			return fmt.Errorf("unexpected receipt for %s", req.Reference)
		}
		if v.action == "book" {
			if stored[req.Reference] != b {
				return fmt.Errorf("missing or different booking %s", req.Reference)
			}
			delta[req.WindowID] += req.Parcels
			accepted++
		}
	}
	if len(stored) != accepted || after.count-before.count != accepted {
		return fmt.Errorf("accepted %d, found %d new bookings (run one workload at a time)", accepted, after.count-before.count)
	}
	for id, w := range before.windows {
		if w.Available-after.windows[id].Available != delta[id] {
			return fmt.Errorf("availability mismatch for window %d", id)
		}
	}
	for depot := 1; depot <= 32; depot++ {
		got, status, err := exercise.List(depot)
		if err != nil || status != 200 {
			return fmt.Errorf("post-run depot %d HTTP %d, %v", depot, status, err)
		}
		if err := checkWindows(depot, got, after, after); err != nil {
			return err
		}
	}
	fmt.Printf("reconciled %d confirmations and all depot balances\n", accepted)
	return nil
}

func fits(s state, jobs []visit) bool {
	required := map[int]int{}
	for _, v := range jobs {
		if v.action != "book" {
			continue
		}
		id := v.request.WindowID
		required[id] += v.request.Parcels
		if required[id] > s.windows[id].Available {
			return false
		}
	}
	return true
}
