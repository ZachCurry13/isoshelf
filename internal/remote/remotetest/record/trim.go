package main

import (
	"bytes"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
)

// trim keeps the parts of large responses that isoshelf reads.
func trim(u *url.URL, body []byte) ([]byte, error) {
	switch {
	case u.Host == "api.github.com" && strings.HasSuffix(u.Path, "/releases"):
		return releases(body, 10)
	case u.Host == "manjaro.org":
		return links(body, `https://download\.manjaro\.org/[^"]+`), nil
	case u.Host == "sourceforge.net" && strings.HasSuffix(u.Path, "/rss"):
		return rssItems(body, 6), nil
	}
	return body, nil
}

var imageAsset = regexp.MustCompile(`\.(iso|img|xz|gz|zip|7z)$`)

// releases keeps the first n GitHub releases, and up to n more that are not
// pre-releases, the fields isoshelf reads, and assets that look like images.
// The newest releases are not always the ones isoshelf wants: Bazzite
// publishes dozens of unstable and testing builds, marked pre-release, for
// every stable one, so its stable tag fell out of the first ten and the
// recording stopped matching what the live check finds.
func releases(body []byte, n int) ([]byte, error) {
	var all []map[string]any
	if err := json.Unmarshal(body, &all); err != nil {
		return nil, err
	}
	var kept []map[string]any
	extra := 0
	for i, r := range all {
		if i >= n {
			if pre, _ := r["prerelease"].(bool); pre || extra >= n {
				continue
			}
			extra++
		}
		release := map[string]any{}
		for _, k := range []string{"tag_name", "name", "draft", "prerelease", "published_at", "html_url"} {
			release[k] = r[k]
		}
		assets := []map[string]any{}
		list, _ := r["assets"].([]any)
		for _, a := range list {
			asset, _ := a.(map[string]any)
			if name, _ := asset["name"].(string); imageAsset.MatchString(name) {
				assets = append(assets, map[string]any{
					"name": asset["name"], "size": asset["size"],
					"digest": asset["digest"], "browser_download_url": asset["browser_download_url"],
				})
			}
		}
		release["assets"] = assets
		kept = append(kept, release)
	}
	return json.MarshalIndent(kept, "", "  ")
}

// links keeps only the links whose href matches hrefPattern.
func links(body []byte, hrefPattern string) []byte {
	re := regexp.MustCompile(`<a[^>]*href="` + hrefPattern + `"[^>]*>`)
	var b bytes.Buffer
	b.WriteString("<html><body>\n")
	for _, m := range re.FindAll(body, -1) {
		b.Write(m)
		b.WriteString("\n")
	}
	b.WriteString("</body></html>\n")
	return b.Bytes()
}

// rssItems keeps the first n items of an RSS feed.
func rssItems(body []byte, n int) []byte {
	parts := strings.Split(string(body), "<item>")
	if len(parts) <= n+1 {
		return body
	}
	return []byte(strings.Join(parts[:n+1], "<item>") + "</channel></rss>\n")
}
