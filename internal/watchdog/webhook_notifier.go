package watchdog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// WebhookNotifier POSTs alerts as JSON to a configured URL.
// Operators can point it at Slack, Discord, a generic webhook relay,
// or their own incident system.
type WebhookNotifier struct {
	url        string
	httpClient *http.Client
}

// NewWebhookNotifier creates a WebhookNotifier for the given URL.
func NewWebhookNotifier(url string) *WebhookNotifier {
	return &WebhookNotifier{
		url: url,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// webhookPayload is the JSON body POSTed for each alert.
type webhookPayload struct {
	Event         string `json:"event"`
	ContractID    string `json:"contract_id,omitempty"`
	Count         int    `json:"count"`
	WithinLedgers int64  `json:"within_ledgers"`
	CurrentLedger int64  `json:"current_ledger"`
	TriggeredAt   string `json:"triggered_at"`
}

// NotifyExpiring POSTs the alert to the webhook URL.
func (n *WebhookNotifier) NotifyExpiring(ctx context.Context, alert *Alert) error {
	payload := webhookPayload{
		Event:         "entries_expiring",
		ContractID:    alert.ContractID,
		Count:         alert.Count,
		WithinLedgers: alert.WithinLedgers,
		CurrentLedger: alert.CurrentLedger,
		TriggeredAt:   alert.TriggeredAt.Format(time.RFC3339),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("watchdog: marshal webhook payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("watchdog: build webhook request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("watchdog: post webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("watchdog: webhook returned status %d", resp.StatusCode)
	}
	return nil
}
