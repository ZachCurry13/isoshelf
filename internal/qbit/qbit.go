// Package qbit talks to a qBittorrent on another machine through its Web API,
// so isoshelf can hand it a project's own torrent and hear when it is done.
//
// It sends nothing but what is needed: the torrent address, a tag, and later
// the hashes of torrents isoshelf itself tagged. The address and the sign-in
// are the user's own, so they never appear in an error message.
package qbit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Timeout bounds every call. After a failure the caller waits for its next
// turn rather than hammering a machine that may be asleep.
const Timeout = 15 * time.Second

// maxBody is as much of an answer as is ever read.
const maxBody = 8 << 20

// plainHash is a torrent hash as qBittorrent writes it. The API treats "all"
// as every torrent and "|" as a list, so nothing else is ever sent as one.
var plainHash = regexp.MustCompile(`^([0-9a-fA-F]{40}|[0-9a-fA-F]{64})$`)

// Torrent is what isoshelf needs to know about one torrent.
type Torrent struct {
	Hash        string  `json:"hash"`
	Name        string  `json:"name"`
	Progress    float64 `json:"progress"`
	State       string  `json:"state"`
	ContentPath string  `json:"content_path"`
	Size        int64   `json:"size"`
	Tags        string  `json:"tags"`
	// SavePath is the folder it is saved in, as qBittorrent sees it.
	SavePath string `json:"save_path"`
}

// HasTag says whether the torrent carries the tag.
func (t Torrent) HasTag(tag string) bool {
	for _, x := range strings.Split(t.Tags, ",") {
		if strings.TrimSpace(x) == tag {
			return true
		}
	}
	return false
}

// TagValue returns what follows prefix on the first tag that starts with it,
// or "": isoshelf records what it sent (which image, which folder) in tags.
func (t Torrent) TagValue(prefix string) string {
	for _, x := range strings.Split(t.Tags, ",") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(x), prefix); ok {
			return v
		}
	}
	return ""
}

// Done says the torrent has every piece, and is seeding, paused or queued
// rather than still downloading or checking.
func (t Torrent) Done() bool {
	if t.Progress < 1 {
		return false
	}
	switch t.State {
	case "uploading", "stalledUP", "pausedUP", "stoppedUP", "queuedUP", "forcedUP":
		return true
	}
	return false
}

// Client is one qBittorrent.
type Client struct {
	base     *url.URL
	user     string
	password string
	http     *http.Client
	signedIn bool
}

// New checks the address (http or https, with a host) and prepares a client.
func New(address, user, password string) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(address), "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.RawQuery != "" {
		return nil, errors.New("the qBittorrent address should look like http://192.168.1.20:8080")
	}
	jar, _ := cookiejar.New(nil)
	return &Client{base: u, user: user, password: password, http: &http.Client{Timeout: Timeout, Jar: jar}}, nil
}

// call sends one request, signing in first when needed and once more if the
// session has expired. It returns the body, which is read up to a limit.
func (c *Client) call(ctx context.Context, method, path string, form url.Values) ([]byte, error) {
	for attempt := 0; ; attempt++ {
		if !c.signedIn {
			if err := c.login(ctx); err != nil {
				return nil, err
			}
		}
		body, status, err := c.send(ctx, method, path, form)
		if err != nil {
			return nil, err
		}
		if status == http.StatusForbidden && attempt == 0 {
			c.signedIn = false
			continue
		}
		// Any 2xx: qBittorrent 5.2 answers 204 where there is nothing to say.
		if status < 200 || status > 299 {
			return nil, &statusError{status}
		}
		return body, nil
	}
}

// statusError is an answer that wasn't a success.
type statusError struct{ status int }

func (e *statusError) Error() string { return fmt.Sprintf("qBittorrent answered %d", e.status) }

func (c *Client) send(ctx context.Context, method, path string, form url.Values) ([]byte, int, error) {
	u := *c.base
	u.Path = strings.TrimRight(u.Path, "/") + path
	var body io.Reader
	if method == http.MethodGet && len(form) > 0 {
		u.RawQuery = form.Encode()
	} else if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, 0, errors.New("the qBittorrent address isn't usable")
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	// qBittorrent refuses a change that doesn't come from its own page unless
	// it carries its own address as the Referer.
	req.Header.Set("Referer", c.base.String())
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, errors.New("couldn't reach qBittorrent")
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, 0, errors.New("qBittorrent's answer was cut short")
	}
	return data, resp.StatusCode, nil
}

func (c *Client) login(ctx context.Context) error {
	body, status, err := c.send(ctx, http.MethodPost, "/api/v2/auth/login", url.Values{"username": {c.user}, "password": {c.password}})
	switch {
	case err != nil:
		return err
	case status == http.StatusForbidden:
		return errors.New("qBittorrent refused the sign-in too many times and has paused it; wait a while, or check the username and password")
	// Up to 5.1 a good sign-in is "Ok." and a bad one "Fails.", both 200; from
	// 5.2 a good one is 204 with nothing and a bad one 401.
	case status == http.StatusUnauthorized || strings.TrimSpace(string(body)) == "Fails.":
		return errors.New("qBittorrent didn't accept the username and password")
	case status < 200 || status > 299:
		return &statusError{status}
	}
	c.signedIn = true
	return nil
}

// Version signs in and returns qBittorrent's Web API version: the test that
// the address and the login are right.
func (c *Client) Version(ctx context.Context) (string, error) {
	body, err := c.call(ctx, http.MethodGet, "/api/v2/app/webapiVersion", nil)
	return strings.TrimSpace(string(body)), err
}

// Add hands qBittorrent a torrent address (a link to a .torrent file, or a
// magnet link) with the tags.
func (c *Client) Add(ctx context.Context, address string, tags ...string) error {
	body, err := c.call(ctx, http.MethodPost, "/api/v2/torrents/add", url.Values{
		"urls": {address}, "tags": {strings.Join(tags, ",")},
	})
	var status *statusError
	if errors.As(err, &status) && status.status == http.StatusConflict {
		return errNotAdded // 5.2: nothing was added (already there, or no good)
	}
	if err != nil {
		return err
	}
	return added(body)
}

var errNotAdded = errors.New("qBittorrent didn't accept that torrent (it may already be in its list)")

// added reads the answer to an add: "Ok." up to 5.1; from 5.2 a count of what
// was added or is still being looked up.
func added(body []byte) error {
	text := strings.TrimSpace(string(body))
	if text == "Ok." || text == "" {
		return nil
	}
	var counts struct {
		Success int `json:"success_count"`
		Pending int `json:"pending_count"`
	}
	if json.Unmarshal(body, &counts) == nil && counts.Success+counts.Pending > 0 {
		return nil
	}
	return errNotAdded
}

// Tagged lists the torrents that carry the tag.
func (c *Client) Tagged(ctx context.Context, tag string) ([]Torrent, error) {
	body, err := c.call(ctx, http.MethodGet, "/api/v2/torrents/info", url.Values{"tag": {tag}})
	if err != nil {
		return nil, err
	}
	var list []Torrent
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, errors.New("qBittorrent's list wasn't understood")
	}
	return list, nil
}

// AddTag puts a tag on a torrent, to remember that isoshelf has dealt with it.
func (c *Client) AddTag(ctx context.Context, hash, tag string) error {
	if !plainHash.MatchString(hash) {
		return errors.New("qbit: not a torrent hash")
	}
	_, err := c.call(ctx, http.MethodPost, "/api/v2/torrents/addTags", url.Values{"hashes": {hash}, "tags": {tag}})
	return err
}

// Remove deletes one torrent, and with deleteFiles its downloaded files too.
// It is only ever called for a torrent isoshelf tagged, by its hash.
func (c *Client) Remove(ctx context.Context, hash string, deleteFiles bool) error {
	if !plainHash.MatchString(hash) {
		return errors.New("qbit: not a torrent hash")
	}
	_, err := c.call(ctx, http.MethodPost, "/api/v2/torrents/delete", url.Values{
		"hashes": {hash}, "deleteFiles": {fmt.Sprint(deleteFiles)},
	})
	return err
}
