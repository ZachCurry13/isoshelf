package catalog

import (
	"strings"
	"testing"
)

// A documented login (item 19) loads with its source, and is refused when it
// has no source on the project's own https site, or says nothing.
func TestCredentials(t *testing.T) {
	anchor := `name = "Example Linux"`
	with := func(table string) (*Catalog, error) {
		return load(t, strings.Replace(validCatalog, anchor, anchor+"\n"+table, 1))
	}
	c, err := with(`credentials = { user = "demo", password = "demo", source = "https://example.org/docs/live" }`)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Entry("example-x64").Credentials; got == nil || got.User != "demo" || got.Source != "https://example.org/docs/live" {
		t.Errorf("credentials = %+v", got)
	}
	for name, table := range map[string]string{
		"no source":           `credentials = { user = "demo" }`,
		"a plain http source": `credentials = { user = "demo", source = "http://example.org/docs" }`,
		"nothing said":        `credentials = { source = "https://example.org/docs" }`,
	} {
		if _, err := with(table); err == nil || !strings.Contains(err.Error(), "credentials") {
			t.Errorf("%s: loaded (%v), want it refused", name, err)
		}
	}
}

// An official torrent address is relative to the artifact's base or https,
// and a plain http one is refused.
func TestTorrentAddress(t *testing.T) {
	anchor := `manifest = "SHA256SUMS"`
	with := func(line string) error {
		_, err := load(t, strings.Replace(validCatalog, anchor, anchor+"\n"+line, 1))
		return err
	}
	for _, ok := range []string{`torrent = "{file}.torrent"`, `torrent = "https://example.org/torrents/{file}.torrent"`} {
		if err := with(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{`torrent = "http://example.org/{file}.torrent"`, `torrent = "{nothing}.torrent"`} {
		if err := with(bad); err == nil || !strings.Contains(err.Error(), "torrent") {
			t.Errorf("%s loaded (%v)", bad, err)
		}
	}
}
