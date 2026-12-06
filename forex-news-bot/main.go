// forex-news-bot: ambil kalender berita mingguan ForexFactory, simpan di SQLite,
// dan kirim pengingat ke grup Telegram sebelum berita impact Medium/High rilis.
// Semua penjadwalan dilakukan di dalam Go (tanpa cron Linux).
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	testMsg := flag.Bool("test", false, "kirim pesan tes ke grup Telegram lalu keluar")
	flag.Parse()

	cfg, err := LoadConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	tg := NewTelegram(cfg.BotToken, cfg.ChatID)
	if *testMsg {
		if err := tg.Send(context.Background(), "✅ Forex news bot terhubung ke grup ini."); err != nil {
			log.Fatalf("tes telegram gagal: %v", err)
		}
		log.Println("pesan tes terkirim")
		return
	}

	store, err := OpenStore(cfg.DBPath)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer store.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := &App{cfg: cfg, store: store, tg: tg, feed: NewFeedClient(cfg.FeedURL)}
	log.Printf("mulai: impact=%v pengingat=%v menit, fetch tiap %s, zona tampilan %s",
		cfg.Impacts, cfg.RemindMinutes, cfg.FetchInterval, cfg.Location)
	app.Run(ctx)
	log.Println("berhenti")
}

// App menjalankan dua loop: refresh feed berkala dan cek pengingat tiap 20 detik.
type App struct {
	cfg   Config
	store *Store
	tg    *Telegram
	feed  *FeedClient
}

func (a *App) Run(ctx context.Context) {
	a.refresh(ctx)

	fetchT := time.NewTicker(a.cfg.FetchInterval)
	defer fetchT.Stop()
	checkT := time.NewTicker(20 * time.Second)
	defer checkT.Stop()

	a.checkReminders(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-fetchT.C:
			a.refresh(ctx)
		case <-checkT.C:
			a.checkReminders(ctx)
		}
	}
}

func (a *App) refresh(ctx context.Context) {
	events, err := a.feed.Fetch(ctx)
	if err != nil {
		log.Printf("fetch feed gagal: %v", err)
		return
	}
	n, err := a.store.UpsertEvents(ctx, events)
	if err != nil {
		log.Printf("simpan event gagal: %v", err)
		return
	}
	log.Printf("feed diperbarui: %d event", n)
}
