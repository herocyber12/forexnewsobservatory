package main

import (
	"context"
	"fmt"
	"html"
	"log"
	"sort"
	"strings"
	"time"
)

// checkReminders mengirim pengingat untuk setiap offset (mis. 30 & 5 menit).
// Event masuk jendela offset m jika sisa waktunya di (offsetBerikutnya, m] menit,
// jadi kalau bot baru nyala 10 menit sebelum rilis, yang terkirim hanya
// pengingat 5 menit (tidak ada pengingat "30 menit" yang telat).
// Event dengan jam rilis sama digabung jadi satu pesan.
func (a *App) checkReminders(ctx context.Context) {
	now := time.Now().UTC()
	offsets := a.cfg.RemindMinutes
	events, err := a.store.Upcoming(ctx, now, time.Duration(offsets[0])*time.Minute)
	if err != nil {
		log.Printf("query event gagal: %v", err)
		return
	}

	type key struct {
		at      int64
		minutes int
	}
	groups := map[key][]StoredEvent{}
	for _, e := range events {
		if !a.cfg.Impacts[strings.ToLower(e.Impact)] {
			continue
		}
		left := e.Time.Sub(now)
		for i, m := range offsets {
			lower := time.Duration(0)
			if i+1 < len(offsets) {
				lower = time.Duration(offsets[i+1]) * time.Minute
			}
			if left > lower && left <= time.Duration(m)*time.Minute {
				sent, err := a.store.WasSent(ctx, e.ID, m)
				if err != nil {
					log.Printf("cek notifikasi gagal: %v", err)
					break
				}
				if !sent {
					k := key{e.Time.Unix(), m}
					groups[k] = append(groups[k], e)
				}
				break
			}
		}
	}

	keys := make([]key, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].at < keys[j].at })

	for _, k := range keys {
		evs := groups[k]
		msg := a.formatReminder(k.minutes, evs)
		if err := a.tg.Send(ctx, msg); err != nil {
			log.Printf("kirim telegram gagal: %v", err)
			continue // dicoba lagi di siklus berikutnya
		}
		ids := make([]int64, len(evs))
		for i, e := range evs {
			ids[i] = e.ID
		}
		if err := a.store.MarkSent(ctx, ids, k.minutes); err != nil {
			log.Printf("tandai terkirim gagal: %v", err)
		}
		log.Printf("pengingat %d menit terkirim: %d event @ %s", k.minutes, len(evs), time.Unix(k.at, 0).In(a.cfg.Location).Format("15:04 MST"))
	}
}

var hari = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}

func impactIcon(impact string) string {
	switch strings.ToLower(impact) {
	case "high":
		return "🔴"
	case "medium":
		return "🟠"
	default:
		return "🟡"
	}
}

func (a *App) formatReminder(minutes int, evs []StoredEvent) string {
	at := evs[0].Time.In(a.cfg.Location)
	// Tampilkan sisa waktu sebenarnya (bisa < offset kalau bot baru menyala).
	left := int(time.Until(evs[0].Time).Round(time.Minute) / time.Minute)
	if left < 1 || left > minutes {
		left = minutes
	}
	var b strings.Builder
	fmt.Fprintf(&b, "⏰ <b>%d menit lagi</b> — %s, %s\n", left, hari[at.Weekday()], at.Format("02/01 15:04 MST"))
	for _, e := range evs {
		fmt.Fprintf(&b, "\n%s <b>%s</b> %s\n", impactIcon(e.Impact), html.EscapeString(e.Country), html.EscapeString(e.Title))
		var parts []string
		if e.Forecast != "" {
			parts = append(parts, "Forecast: "+html.EscapeString(e.Forecast))
		}
		if e.Previous != "" {
			parts = append(parts, "Previous: "+html.EscapeString(e.Previous))
		}
		if len(parts) > 0 {
			fmt.Fprintf(&b, "      %s\n", strings.Join(parts, " · "))
		}
	}
	return b.String()
}
