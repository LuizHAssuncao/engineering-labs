package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"sync"
	"time"

	"example.org/lastcollection/internal/exercise"
	"github.com/jackc/pgx/v5"
)

func main() {
	name := flag.String("scenario", "normal", "normal or rush")
	seconds := flag.Int("seconds", 0, "run length in seconds (0 uses profile)")
	rate := flag.Int("rate", 0, "offered requests per second (0 uses profile)")
	batch := flag.Int("batch", 0, "arrivals per wave (0 uses profile)")
	seed := flag.Int64("seed", 42, "distribution seed")
	limit := flag.Int("concurrency", 256, "maximum in-flight requests")
	verify := flag.Bool("verify", false, "score the standard profiles without overrides")
	flag.Parse()
	if flag.NArg() != 0 || (*verify && flag.NFlag() != 1) {
		fmt.Fprintln(os.Stderr, "unexpected arguments or overrides with -verify")
		os.Exit(2)
	}
	db, err := exercise.Database(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer db.Close(context.Background())
	if *verify {
		err = errors.Join(run(db, normal, 42, 256, true), run(db, rush, 42, 256, true))
	} else {
		p := normal
		if *name == "rush" {
			p = rush
		} else if *name != "normal" {
			fmt.Fprintln(os.Stderr, "unknown scenario")
			os.Exit(2)
		}
		if *seconds != 0 {
			p.seconds = *seconds
		}
		if *rate != 0 {
			p.rate = *rate
		}
		if *batch != 0 {
			p.batch = *batch
		}
		err = run(db, p, *seed, *limit, false)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(db *pgx.Conn, p profile, seed int64, limit int, strict bool) error {
	if p.seconds < 1 || p.seconds > 180 || p.rate < 1 || p.rate > 500 || p.batch < 1 || p.batch > p.rate || limit < 1 || limit > 512 {
		return errors.New("expected seconds 1..180, rate 1..500, batch 1..rate, concurrency 1..512")
	}
	before, err := snapshot(context.Background(), db)
	if err != nil {
		return err
	}
	prefix := "run-" + rand.Text() + "-"
	jobs := plan(p, prefix, seed)
	if strict && !fits(before, jobs) {
		return fmt.Errorf("%s needs fresh inventory, run make reset before make verify", p.name)
	}
	fmt.Printf("%s  duration=%ds  rate=%d/s  batch=%d  concurrency<=%d  seed=%d\n",
		p.name, p.seconds, p.rate, p.batch, limit, seed)
	tokens := make(chan struct{}, limit)
	var group sync.WaitGroup
	start := time.Now()
	for i := range jobs {
		due := start.Add(time.Duration(i/p.batch*p.batch) * time.Second / time.Duration(p.rate))
		if i%p.batch == 0 {
			time.Sleep(time.Until(due))
		}
		select {
		case tokens <- struct{}{}:
			group.Add(1)
			go func() {
				defer group.Done()
				defer func() { <-tokens }()
				jobs[i].send(due)
			}()
		default:
			jobs[i].err = errors.New("not dispatched")
		}
	}
	group.Wait()
	elapsed := max(time.Since(start), time.Duration(p.seconds)*time.Second)
	total := summarize("total", jobs, elapsed)
	for _, op := range []string{"book", "list", "receipt"} {
		summarize(op, jobs, elapsed)
	}
	if err := reconcile(db, prefix, jobs, before); err != nil {
		return fmt.Errorf("%s: %w", p.name, err)
	}
	if strict && (total.failures > 0 || total.p95 > 200*time.Millisecond || total.p99 > 500*time.Millisecond ||
		total.rate < 0.95*float64(p.rate)) {
		return fmt.Errorf("%s did not meet the service targets", p.name)
	}
	return nil
}

type summary struct {
	failures int
	rate     float64
	p95, p99 time.Duration
}

func summarize(op string, jobs []visit, elapsed time.Duration) summary {
	var timings []time.Duration
	var ok, failed int
	codes := map[int]int{}
	for _, v := range jobs {
		if op != "total" && v.action != op {
			continue
		}
		if v.success() {
			ok++
		} else {
			failed++
		}
		codes[v.status]++
		if v.elapsed > 0 {
			timings = append(timings, v.elapsed)
		}
	}
	slices.Sort(timings)
	s := summary{failed, float64(ok) / elapsed.Seconds(), pct(timings, 95), pct(timings, 99)}
	fmt.Printf("%-8s n=%d  ok/s=%.1f  failed=%d (%.2f%%)  p50=%v  p95=%v  p99=%v  HTTP=%v\n",
		op, ok+failed, s.rate, failed, 100*float64(failed)/float64(max(ok+failed, 1)),
		pct(timings, 50).Round(time.Microsecond), s.p95.Round(time.Microsecond), s.p99.Round(time.Microsecond), codes)
	return s
}

func pct(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[int(math.Ceil(float64(len(sorted)*p)/100))-1]
}
