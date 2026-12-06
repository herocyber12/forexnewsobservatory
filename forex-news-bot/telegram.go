package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Telegram struct {
	token  string
	chatID string
	http   *http.Client
}

func NewTelegram(token, chatID string) *Telegram {
	return &Telegram{token: token, chatID: chatID, http: &http.Client{Timeout: 20 * time.Second}}
}

type tgResp struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
	Parameters  struct {
		RetryAfter      int   `json:"retry_after"`
		MigrateToChatID int64 `json:"migrate_to_chat_id"`
	} `json:"parameters"`
}

func (t *Telegram) Send(ctx context.Context, text string) error {
	for attempt := 0; attempt < 3; attempt++ {
		body, _ := json.Marshal(map[string]any{
			"chat_id":                  t.chatID,
			"text":                     text,
			"parse_mode":               "HTML",
			"disable_web_page_preview": true,
		})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			env("TELEGRAM_API", "https://api.telegram.org")+"/bot"+t.token+"/sendMessage", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := t.http.Do(req)
		if err != nil {
			return fmt.Errorf("request: %w", err) // jangan bocorkan token di log
		}
		var r tgResp
		_ = json.NewDecoder(resp.Body).Decode(&r)
		resp.Body.Close()

		if r.OK {
			return nil
		}
		if r.Parameters.MigrateToChatID != 0 {
			// Grup di-upgrade jadi supergroup: pakai ID baru dan ulangi.
			t.chatID = fmt.Sprint(r.Parameters.MigrateToChatID)
			fmt.Printf("PERHATIAN: grup pindah ke chat id %s — update TELEGRAM_CHAT_ID\n", t.chatID)
			continue
		}
		if r.Parameters.RetryAfter > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(r.Parameters.RetryAfter) * time.Second):
			}
			continue
		}
		return fmt.Errorf("telegram HTTP %d: %s", resp.StatusCode, r.Description)
	}
	return fmt.Errorf("telegram: gagal setelah 3 percobaan")
}
