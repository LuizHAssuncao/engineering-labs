// Package pickup manages collection capacity and merchant billing.
package pickup

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ DB *pgxpool.Pool }

type Window struct {
	ID        int       `json:"id"`
	StartsAt  time.Time `json:"starts_at"`
	Available int       `json:"available"`
	BaseCents int       `json:"base_cents"`
}

type Request struct {
	Reference string `json:"reference"`
	WindowID  int    `json:"window_id"`
	Parcels   int    `json:"parcels"`
}

type Booking struct {
	ID         int64 `json:"id"`
	MerchantID int   `json:"merchant_id"`
	Request
	ChargeCents int `json:"charge_cents"`
}

var (
	ErrNotFound  = errors.New("not found")
	ErrCapacity  = errors.New("insufficient capacity")
	ErrReference = errors.New("reference already used for a different booking")
)

func (s Store) Windows(ctx context.Context, depot int) ([]Window, error) {
	rows, err := s.DB.Query(ctx, `
        SELECT id, starts_at, parcel_limit - reserved, base_cents
        FROM pickup_windows WHERE depot_id = $1 ORDER BY starts_at`, depot)
	if err != nil {
		return nil, err
	}
	windows, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Window])
	if err == nil && len(windows) == 0 {
		return nil, ErrNotFound
	}
	return windows, err
}

type reader interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func lookup(ctx context.Context, q reader, merchant int, ref string) (Booking, error) {
	var b Booking
	err := q.QueryRow(ctx, `
        SELECT b.id, b.merchant_id, b.reference, b.window_id, b.parcels, c.amount_cents
        FROM bookings b JOIN charges c ON c.booking_id = b.id
        WHERE b.merchant_id = $1 AND b.reference = $2`, merchant, ref).
		Scan(&b.ID, &b.MerchantID, &b.Reference, &b.WindowID, &b.Parcels, &b.ChargeCents)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}

func (s Store) Booking(ctx context.Context, merchant int, ref string) (Booking, error) {
	return lookup(ctx, s.DB, merchant, ref)
}

// Book returns the original receipt on an exact replay.
func (s Store) Book(ctx context.Context, merchant int, req Request) (Booking, bool, error) {
	b := Booking{MerchantID: merchant, Request: req}
	created := false
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
            INSERT INTO bookings (merchant_id, reference, window_id, parcels)
            VALUES ($1,$2,$3,$4) ON CONFLICT (merchant_id, reference) DO NOTHING
            RETURNING id`, merchant, req.Reference, req.WindowID, req.Parcels).Scan(&b.ID)
		if errors.Is(err, pgx.ErrNoRows) {
			b, err = lookup(ctx, tx, merchant, req.Reference)
			if err == nil && b.Request != req {
				return ErrReference
			}
			return err
		}
		if err != nil {
			var pe *pgconn.PgError
			if errors.As(err, &pe) && pe.Code == "23503" {
				return ErrNotFound
			}
			return err
		}
		created = true
		base, err := allocate(ctx, tx, req.WindowID, req.Parcels)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
            INSERT INTO charges (booking_id, amount_cents)
            SELECT $1, $2::integer + parcel_rate_cents * $3 FROM merchants WHERE id = $4
            RETURNING amount_cents`, b.ID, base, req.Parcels, merchant).Scan(&b.ChargeCents)
	})
	return b, created && err == nil, err
}

func allocate(ctx context.Context, tx pgx.Tx, window, parcels int) (int, error) {
	var available, base int
	err := tx.QueryRow(ctx, `
        SELECT parcel_limit - reserved, base_cents FROM pickup_windows
        WHERE id = $1 FOR UPDATE`, window).Scan(&available, &base)
	if err != nil {
		return 0, err
	}
	if available < parcels {
		return 0, ErrCapacity
	}
	_, err = tx.Exec(ctx, `
        UPDATE pickup_windows SET reserved = reserved + $1 WHERE id = $2`, parcels, window)
	return base, err
}
