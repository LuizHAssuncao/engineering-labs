//go:build integration || acceptance

package exercise

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"example.org/lastcollection/internal/pickup"
	"github.com/jackc/pgx/v5"
)

type fixture struct {
	db     *pgx.Conn
	window int
}

func setup(t *testing.T, capacity int) fixture {
	t.Helper()
	ctx := context.Background()
	db, err := Database(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close(ctx) })
	f := fixture{db: db}
	err = db.QueryRow(ctx, `
        INSERT INTO pickup_windows(depot_id,starts_at,parcel_limit,base_cents)
        VALUES (32,clock_timestamp(),$1,300) RETURNING id`, capacity).Scan(&f.window)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, query := range []string{
			"DELETE FROM charges USING bookings WHERE booking_id=bookings.id AND window_id=$1",
			"DELETE FROM bookings WHERE window_id=$1",
			"DELETE FROM pickup_windows WHERE id=$1",
		} {
			if _, err := db.Exec(ctx, query, f.window); err != nil {
				t.Error(err)
			}
		}
	})
	return f
}

func (f fixture) check(t *testing.T, bookings, parcels, cents int) {
	t.Helper()
	var n, p, total, reserved, charges int
	err := f.db.QueryRow(context.Background(), `
        SELECT count(b.id), coalesce(sum(b.parcels),0), coalesce(sum(c.amount_cents),0),
               w.reserved, count(c.booking_id)
        FROM pickup_windows w LEFT JOIN bookings b ON b.window_id=w.id
        LEFT JOIN charges c ON c.booking_id=b.id WHERE w.id=$1 GROUP BY w.id`, f.window).
		Scan(&n, &p, &total, &reserved, &charges)
	if err != nil {
		t.Fatal(err)
	}
	if n != bookings || charges != n || p != parcels || reserved != parcels || total != cents {
		t.Fatalf("bookings=%d parcels=%d reserved=%d charges=%d total=%d", n, p, reserved, charges, total)
	}
}

func (f fixture) request(i int) pickup.Request {
	return pickup.Request{Reference: fmt.Sprintf("order-%d-%d", f.window, i), WindowID: f.window, Parcels: 2}
}

type outcome struct {
	receipt pickup.Booking
	code    int
	err     error
}

func simultaneous(n int, request func(int) pickup.Request) []outcome {
	got := make([]outcome, n)
	var group sync.WaitGroup
	ready := make(chan struct{})
	for i := range got {
		group.Add(1)
		go func() {
			defer group.Done()
			<-ready
			got[i].receipt, got[i].code, got[i].err = Book(42, request(i))
		}()
	}
	close(ready)
	group.Wait()
	return got
}
