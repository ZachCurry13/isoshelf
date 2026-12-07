// Package notice posts one short message to an address the user chose (an
// ntfy topic, a webhook of their own), so a NAS can say "3 updates" without
// anybody opening the page. It sends a plain-text body and reads nothing back.
package notice

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

// Timeout is as long as isoshelf waits for the other end. After one failure
// the caller doesn't try again until the next scheduled run.
const Timeout = 10 * time.Second

// Send posts text to address. The address is never part of an error: it can
// carry a secret (an ntfy topic is one).
func Send(ctx context.Context, client *http.Client, address, text string) error {
	if client == nil {
		client = http.DefaultClient
	}
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, strings.NewReader(text))
	if err != nil {
		return errors.New("the notice address isn't usable")
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	req.Header.Set("Title", "isoshelf")
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("the notice couldn't be sent")
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 300 {
		return errors.New("the notice address answered with an error")
	}
	return nil
}
