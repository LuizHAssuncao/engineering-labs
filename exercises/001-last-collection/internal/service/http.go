package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"runtime"
	"strconv"
	"sync/atomic"
	"time"

	"example.org/lastcollection/internal/pickup"
	"github.com/jackc/pgx/v5/pgconn"
)

type api struct {
	store                     pickup.Store
	active, completed, failed atomic.Int64
	seq                       atomic.Uint64
}

func New(store pickup.Store) http.Handler {
	a := &api{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if store.DB.Ping(ctx) != nil {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /metrics", a.metrics)
	mux.HandleFunc("GET /v1/depots/{id}/windows", a.handle(a.windows))
	mux.HandleFunc("GET /v1/merchants/{id}/bookings/{ref}", a.handle(a.receipt))
	mux.HandleFunc("POST /v1/merchants/{id}/bookings", a.handle(a.book))
	return mux
}

func (a *api) metrics(w http.ResponseWriter, _ *http.Request) {
	s := a.store.DB.Stat()
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"active": a.active.Load(), "completed": a.completed.Load(), "server_errors": a.failed.Load(),
		"goroutines": runtime.NumGoroutine(), "heap_bytes": mem.HeapAlloc, "gc_cycles": mem.NumGC,
		"db_total": s.TotalConns(), "db_in_use": s.AcquiredConns(), "db_max": s.MaxConns(),
		"db_acquires": s.AcquireCount(), "db_empty_acquires": s.EmptyAcquireCount(),
		"db_acquire_ms": s.AcquireDuration().Milliseconds(), "db_canceled": s.CanceledAcquireCount(),
	})
}

var (
	errInput  = errors.New("invalid request")
	reference = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
)

type endpoint func(*http.Request, int) (int, any, error)

func (a *api) handle(fn endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		a.active.Add(1)
		defer a.active.Add(-1)
		rid := strconv.FormatUint(a.seq.Add(1), 10)
		w.Header().Set("X-Request-ID", rid)
		w.Header().Set("Content-Type", "application/json")
		ctx, cancel := context.WithTimeout(r.Context(), 1700*time.Millisecond)
		defer cancel()
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		status, payload, err := 0, any(nil), errInput
		if id, e := strconv.ParseInt(r.PathValue("id"), 10, 32); e == nil && id > 0 {
			status, payload, err = fn(r.WithContext(ctx), int(id))
		}
		if err != nil {
			var message string
			status, message = failure(ctx, err)
			payload = map[string]string{"error": message}
		}
		w.WriteHeader(status)
		encErr := json.NewEncoder(w).Encode(payload)
		a.completed.Add(1)
		fields := []any{"request", rid, "route", r.Pattern, "status", status,
			"elapsed_ms", float64(time.Since(start).Microseconds()) / 1000}
		if status >= 500 {
			a.failed.Add(1)
			var pe *pgconn.PgError
			if errors.As(err, &pe) {
				fields = append(fields, "sqlstate", pe.Code)
			} else if ctx.Err() != nil {
				fields = append(fields, "reason", ctx.Err().Error())
			} else {
				fields = append(fields, "reason", "storage unavailable")
			}
			slog.Error("request", fields...)
		} else if encErr != nil {
			slog.Warn("response interrupted", fields...)
		} else {
			slog.Info("request", fields...)
		}
	}
}

func failure(ctx context.Context, err error) (int, string) {
	switch {
	case errors.Is(err, errInput):
		return http.StatusBadRequest, errInput.Error()
	case errors.Is(err, pickup.ErrNotFound):
		return http.StatusNotFound, pickup.ErrNotFound.Error()
	case errors.Is(err, pickup.ErrCapacity), errors.Is(err, pickup.ErrReference):
		return http.StatusConflict, err.Error()
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return http.StatusGatewayTimeout, "request expired"
	default:
		return http.StatusServiceUnavailable, "service unavailable"
	}
}

func (a *api) windows(r *http.Request, depot int) (int, any, error) {
	windows, err := a.store.Windows(r.Context(), depot)
	return http.StatusOK, windows, err
}

func (a *api) receipt(r *http.Request, merchant int) (int, any, error) {
	ref := r.PathValue("ref")
	if !reference.MatchString(ref) {
		return 0, nil, errInput
	}
	b, err := a.store.Booking(r.Context(), merchant, ref)
	return http.StatusOK, b, err
}

func decode(body io.Reader) (pickup.Request, error) {
	var req pickup.Request
	d := json.NewDecoder(body)
	d.DisallowUnknownFields()
	if d.Decode(&req) != nil || d.Decode(new(any)) != io.EOF ||
		!reference.MatchString(req.Reference) || req.WindowID < 1 || req.WindowID > 2147483647 ||
		req.Parcels < 1 || req.Parcels > 12 {
		return req, errInput
	}
	return req, nil
}

func (a *api) book(r *http.Request, merchant int) (int, any, error) {
	req, err := decode(r.Body)
	if err != nil {
		return 0, nil, err
	}
	b, created, err := a.store.Book(r.Context(), merchant, req)
	if created {
		return http.StatusCreated, b, nil
	}
	return http.StatusOK, b, err
}
