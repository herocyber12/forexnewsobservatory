package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Event struct {
	Title    string    `json:"title"`
	Country  string    `json:"country"`
	Date     string    `json:"date"`
	Impact   string    `json:"impact"`
	Forecast string    `json:"forecast"`
	Previous string    `json:"previous"`
	Time     time.Time `json:"-"`
}

type FeedClient struct {
	url  string
	http *http.Client
}

func NewFeedClient(url string) *FeedClient {
	return &FeedClient{url: url, http: &http.Client{Timeout: 30 * time.Second}}
}

func (f *FeedClient) Fetch(ctx context.Context) ([]Event, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "forex-news-bot/1.0")
	resp, err := f.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, b)
	}

	var raw []Event
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}
	out := raw[:0]
	for _, e := range raw {
		t, err := time.Parse(time.RFC3339, e.Date)
		if err != nil {
			continue
		}
		e.Time = t.UTC()
		out = append(out, e)
	}
	return out, nil
}
