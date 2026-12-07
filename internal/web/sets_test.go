package web

import (
	"net/http"
	"strings"
	"testing"
)

func TestASetKeepsImagesAndFillsAnotherFolder(t *testing.T) {
	dirs := testDirs(t)
	a := newServer(t, dirs, sampleDrive(t))
	request(t, a, http.MethodPost, "/api/scan", nil)
	waitIdle(t, a)

	for _, bad := range []string{"", "   ", strings.Repeat("x", 61), "two\nlines"} {
		if rec := request(t, a, http.MethodPost, "/api/sets", map[string]string{"name": bad}); rec.Code != http.StatusBadRequest {
			t.Errorf("name %q was accepted: %d", bad, rec.Code)
		}
	}
	rec := request(t, a, http.MethodPost, "/api/sets", map[string]string{"name": "Lab kit"})
	if rec.Code != http.StatusOK {
		t.Fatalf("save: %d %s", rec.Code, rec.Body)
	}
	if got := decode[[]setJSON](t, rec); len(got) != 1 || got[0].Name != "Lab kit" || got[0].Count < 5 {
		t.Fatalf("sets = %+v", got)
	}

	// Another folder, the same settings: the set fills it.
	b := newServer(t, dirs, t.TempDir())
	request(t, b, http.MethodPost, "/api/scan", nil)
	waitIdle(t, b)
	plan := decode[fillPlan](t, request(t, b, http.MethodPost, "/api/fill/plan", map[string]string{"set": "Lab kit"}))
	if len(plan.Download)+len(plan.Cannot) < 5 {
		t.Errorf("the set brings %d images, want the folder's images", len(plan.Download)+len(plan.Cannot))
	}
	if rec := request(t, b, http.MethodPost, "/api/fill/plan", map[string]string{"set": "No such"}); rec.Code != http.StatusBadRequest {
		t.Errorf("an unknown set: %d", rec.Code)
	}

	del := decode[[]setJSON](t, request(t, b, http.MethodPost, "/api/sets/delete", map[string]string{"name": "Lab kit"}))
	if len(del) != 0 {
		t.Errorf("after delete: %+v", del)
	}
}
