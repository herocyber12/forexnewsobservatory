package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	BotToken      string
	ChatID        string
	FeedURL       string
	DBPath        string
	Impacts       map[string]bool
	RemindMinutes []int // urut menurun, mis. [30 5]
	FetchInterval time.Duration
	Location      *time.Location
}

func LoadConfig() (Config, error) {
	c := Config{
		BotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		ChatID:   env("TELEGRAM_CHAT_ID", "-5377914138"),
		FeedURL:  env("FEED_URL", "https://nfs.faireconomy.media/ff_calendar_thisweek.json"),
		DBPath:   env("DB_PATH", "/data/news.db"),
		Impacts:  map[string]bool{},
	}
	if c.BotToken == "" {
		return c, fmt.Errorf("TELEGRAM_BOT_TOKEN wajib diisi")
	}

	for _, s := range strings.Split(env("IMPACTS", "High,Medium"), ",") {
		if s = strings.TrimSpace(s); s != "" {
			c.Impacts[strings.ToLower(s)] = true
		}
	}

	for _, s := range strings.Split(env("REMIND_MINUTES", "30,5"), ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		m, err := strconv.Atoi(s)
		if err != nil || m <= 0 {
			return c, fmt.Errorf("REMIND_MINUTES tidak valid: %q", s)
		}
		c.RemindMinutes = append(c.RemindMinutes, m)
	}
	if len(c.RemindMinutes) == 0 {
		return c, fmt.Errorf("REMIND_MINUTES kosong")
	}
	sort.Sort(sort.Reverse(sort.IntSlice(c.RemindMinutes)))

	d, err := time.ParseDuration(env("FETCH_INTERVAL", "1h"))
	if err != nil || d < 5*time.Minute {
		return c, fmt.Errorf("FETCH_INTERVAL minimal 5m (feed membatasi request)")
	}
	c.FetchInterval = d

	loc, err := time.LoadLocation(env("DISPLAY_TZ", "Asia/Jakarta"))
	if err != nil {
		return c, fmt.Errorf("DISPLAY_TZ: %w", err)
	}
	c.Location = loc
	return c, nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
