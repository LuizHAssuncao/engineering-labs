# 001-last-collection · Last Collection

**Edition** v1 · **Format** On-call investigation · **Difficulty** Advanced · **Time** 60–120 minutes

## Escalation from Dispatch, 19:35 UTC

> The last pickup leaves at 20:00. Stores are releasing today’s final orders to our couriers. Several merchants have submitted bookings and waited almost two seconds, only to get an error. Staff are calling to ask if a van is coming. Even opening a receipt or checking the timetable has become sluggish.
>
> The service was responsive during ordinary trading. The pattern returned when the next group of orders came through. We still have parcel space. We need a reliable way to confirm collections before the cut-off. A second charge or a van promising space it doesn't have would be worse than a visible refusal.

You're the engineer on call for North Quay, a regional parcel carrier. Establish what happened, support the diagnosis with evidence and implement a change that keeps collection promises and billing accurate. Be prepared to explain competing hypotheses, why your change works, how you would roll it out and what would cause you to revert it.

## Service and business rules

A single Go HTTP service handles availability, bookings and receipts. PostgreSQL is the system of record. The local traffic driver acts as merchant software calling the same HTTP API. A separate check reads stored data after the timed run. The driver and the API run as separate processes in the app container.

The schedule is a fixed trading-day fixture for 16 September 2030. The system clock is used for new event timestamps. The seed contains 32 depots, four collection windows per depot, 800 merchants and 16,384 billed bookings. Each window starts with a budget of 4,000 parcels. Times are UTC and all fees are in cents.

| Request | Contract |
| --- | --- |
| `GET /v1/depots/{id}/windows` | All that depot's windows in chronological order, with remaining space and base fees |
| `POST /v1/merchants/{id}/bookings` | Submit a merchant reference, window ID and 1–12 parcels. A new booking returns 201 with its receipt. |
| `GET /v1/merchants/{id}/bookings/{reference}` | The merchant's receipt including its ID, parcel count and charge, or 404 |

A reference contains 1–64 letters or digits in ASCII, hyphens or underscores. Within a merchant, an identical submission must return 200 and the original receipt, even after the window sells out. A changed request with the same reference or insufficient space returns 409. Invalid inputs return 400 and unknown entities return 404. A refusal creates no booking, charge or capacity change.

Each confirmation consumes the requested parcel count exactly once and has one matching charge. The fee is the window's base plus the merchant's rate times the parcel count. The base starts at 350 and rises by 50 per window. The per-parcel tariff is `35 + 5 × (merchant ID mod 8)`. Rates are fixed for this exercise.

## Run locally or in a Codespace

Use GNU Make, Docker Engine with BuildKit and Docker Compose v2.24 or newer. Allow at least two CPUs, 4 GiB of memory and space for Docker images. The first build downloads pinned images and Go modules and can take a few minutes. Go and psql run in containers. No external service or sign-in is required by the application.

Run the following from the repository root. If you already entered the lab directory using the [independent attempt](../../docs/attempts.md) instructions, skip the first line.

```sh
cd exercises/001-last-collection
make start
make test
make normal
make rush
```

Both containers should become healthy. `make test` rebuilds as needed, runs unit and live contract tests and cleans up its temporary bookings. It **should pass on the starting code**. The two traffic commands report observations, including HTTP failures. They do not score the latency targets. They write bookings and return an error if the run or accounting checks cannot complete.

The API binds to loopback on port 8096. Set `export LAB_PORT=8097` before startup to use another host port. Keep forwarded ports private in a Codespace. PostgreSQL uses local lab trust on the internal Compose network and has no published port. Do not expose this stack to untrusted clients.

If your network intercepts TLS and the Go module download fails with an unknown issuer, set `export LAB_CA_BUNDLE=/etc/ssl/certs/ca-certificates.crt` before building on Linux, or supply the path to your own trusted PEM bundle. BuildKit mounts it only during download.

A sample request and receipt lookup follow. On fresh data the first request costs 590 cents.

```sh
base="http://127.0.0.1:${LAB_PORT:-8096}"
curl -sS "$base/v1/depots/1/windows"
curl -i -H 'Content-Type: application/json' \
  -d '{"reference":"market-884","window_id":4,"parcels":2}' \
  "$base/v1/merchants/42/bookings"
curl -sS "$base/v1/merchants/42/bookings/market-884"
```

## Traffic and operations

| Profile | Offer | Duration | Arrival pattern |
| --- | --- | --- | --- |
| `make normal` | 20 requests/s | 8 s | Individual arrivals across the network |
| `make rush` | 100 requests/s | 12 s | 20 arrivals every 200 ms, concentrated on the final collection at the busiest depot |

Both use 50% new bookings, 30% schedule reads and 20% receipt reads. The standard distribution seed is 42. A unique prefix separates each run's submissions. On a fresh seed, normal traffic should succeed. During a rush, expect slow responses, 5xx errors and a decline in successful throughput. The exact split varies.

- `make load ARGS="-scenario rush -seconds 15 -rate 80 -batch 16 -concurrency 128 -seed 7"` runs a custom profile. Use `make load ARGS="-help"` for flags. Scored runs always use the standard profiles.
- Run one workload at a time. Manual writes during measurement interfere with reconciliation. Repeated successful runs consume space and can eventually cause valid 409 responses.
- `make start` rebuilds changed code. `make stop` removes the containers and retains the database. `make reset` deletes this Compose project's data volume and restarts from the seed. It leaves your source alone. Use a reset after changing initialization SQL or before comparing runs.

## Available diagnostics

| Interface | What it contains |
| --- | --- |
| `make logs` | Structured API logs with request ID, route, status and elapsed milliseconds. The response header is `X-Request-ID`. |
| `make metrics` or `GET /metrics` | JSON snapshot of active requests, process counters, Go memory and runtime statistics, and database client usage |
| `make stats` | Docker CPU, memory and I/O snapshot, subject to host support |
| `make sql` | Interactive psql in the lab database, including system statistics and `pg_stat_statements` |
| `docker compose logs db` | PostgreSQL server log |
| Traffic report | Offered count, successful responses per second, failures, HTTP status counts and end-to-end latency by operation |

## Definition of done

```sh
make reset
make verify
```

**Verification should fail on the starting code.** It includes the setup checks, both traffic profiles and a simultaneous final-capacity test. Each standard profile must meet all targets.

| Measure | Normal | Rush |
| --- | ---: | ---: |
| Scheduled requests | 160 | 1,200 |
| Minimum successful requests/s | 19 | 95 |
| Maximum p95 / p99 | 200 / 500 ms | 200 / 500 ms |
| Unexpected responses, timeouts or missed arrivals | 0 | 0 |
| Accounting or receipt discrepancies | 0 | 0 |

Latency starts at the scheduled arrival and includes the whole response. Percentiles use nearest rank over dispatched requests, including failures. Code 0 means there was no HTTP response or the concurrency limit prevented dispatch. Throughput counts expected successful responses over the longer of the offered interval and time through the last completion. Untimed checks match confirmations to persisted receipts, validate charges and reconcile all window balances. Concurrent submissions must honor the same capacity and replay rules.

These limits allow headroom over repeated measured passes, including a run with one CPU available to each service. If ordinary traffic is already missing its targets, check the environment before interpreting timings. Compare fresh runs on the same idle machine. Keep the profiles, data scale, service deadlines, business rules and verification code intact. The solution must work without extra services or resources. Retain working diagnostics.

Bring your supporting evidence, the change and results to the debrief. A [learning record](../../templates/learning-record.md) is optional.
