package web

import (
	"encoding/csv"
	"net/http"
	"strings"
	"testing"
)

func TestSavedRecordListsTheFolderAndCannotRunAsAFormula(t *testing.T) {
	s := newServer(t, testDirs(t), sampleDrive(t))
	if rec := request(t, s, http.MethodGet, "/api/record.csv", nil); rec.Code != http.StatusBadRequest {
		t.Errorf("before a scan: %d, want 400", rec.Code)
	}
	request(t, s, http.MethodPost, "/api/scan", nil)
	waitIdle(t, s)
	rec := request(t, s, http.MethodGet, "/api/record.csv", nil)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("%d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	rows, err := csv.NewReader(rec.Body).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 10 || rows[0][0] != "File" {
		t.Fatalf("%d rows, header %v", len(rows), rows[0])
	}
	found := false
	for _, r := range rows[1:] {
		found = found || r[0] == "netboot.xyz.iso"
	}
	if !found {
		t.Error("netboot.xyz.iso isn't in the record")
	}
}

func TestSpreadsheetSafe(t *testing.T) {
	for in, want := range map[string]string{"=1+1": "'=1+1", "@SUM(A1)": "'@SUM(A1)", "-5": "'-5", "plain.iso": "plain.iso", "": ""} {
		if got := spreadsheetSafe(in); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}
