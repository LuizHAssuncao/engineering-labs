// Package exercise is the client used by the traffic generator and API tests.
package exercise

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"example.org/lastcollection/internal/pickup"
	"github.com/jackc/pgx/v5"
)

func Database(ctx context.Context) (*pgx.Conn, error) {
	url := os.Getenv("CHECK_DATABASE_URL")
	if url == "" {
		return nil, fmt.Errorf("missing CHECK_DATABASE_URL, use the exercise Makefile")
	}
	return pgx.Connect(ctx, url)
}

var client = &http.Client{
	Timeout:       3 * time.Second,
	Transport:     &http.Transport{MaxIdleConnsPerHost: 128, IdleConnTimeout: 15 * time.Second},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func Call(path string, input, out any) (int, error) {
	method := http.MethodGet
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return 0, err
		}
		method, body = http.MethodPost, bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, "http://127.0.0.1:8096/v1/"+path, body)
	if err != nil {
		return 0, err
	}
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err == nil && resp.StatusCode < 300 && out != nil {
		err = json.Unmarshal(data, out)
	}
	return resp.StatusCode, err
}

func Book(merchant int, req pickup.Request) (pickup.Booking, int, error) {
	var b pickup.Booking
	status, err := Call(fmt.Sprintf("merchants/%d/bookings", merchant), req, &b)
	return b, status, err
}

func Fetch(merchant int, ref string) (pickup.Booking, int, error) {
	var b pickup.Booking
	status, err := Call(fmt.Sprintf("merchants/%d/bookings/%s", merchant, ref), nil, &b)
	return b, status, err
}

func List(depot int) ([]pickup.Window, int, error) {
	var w []pickup.Window
	status, err := Call(fmt.Sprintf("depots/%d/windows", depot), nil, &w)
	return w, status, err
}
