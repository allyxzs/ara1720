package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func dictKeys(t *testing.T, html, lang string) []string {
	t.Helper()
	re := regexp.MustCompile(`"` + lang + `":\{([^}]*)\}`)
	m := re.FindStringSubmatch(html)
	if m == nil {
		t.Fatalf("dictionary %s missing", lang)
	}
	keyRe := regexp.MustCompile(`"([A-Za-z0-9_]+)":`)
	var keys []string
	for _, km := range keyRe.FindAllStringSubmatch(m[1], -1) {
		keys = append(keys, km[1])
	}
	sort.Strings(keys)
	return keys
}

func TestPageTrilingual(t *testing.T) {
	html := paginaHTML()
	for _, l := range []string{"en", "pt", "es"} {
		if !strings.Contains(html, `data-lang="`+l+`"`) {
			t.Fatalf("selector %s missing", l)
		}
	}
	if !strings.Contains(html, "localStorage") {
		t.Fatal("preference must be saved")
	}
	en := strings.Join(dictKeys(t, html, "en"), ",")
	if strings.Join(dictKeys(t, html, "pt"), ",") != en ||
		strings.Join(dictKeys(t, html, "es"), ",") != en {
		t.Fatal("dictionary keys must match across languages")
	}
}

func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		txt := string(data)
		if !strings.Contains(txt, "README.pt-BR.md") || !strings.Contains(txt, "README.es.md") ||
			!strings.Contains(txt, "assets/demo.gif") {
			t.Fatalf("%s incomplete", f)
		}
	}
}

func TestHealthDemoScore(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["agente"] != "ara1720" || health["porta"] != float64(17200) {
		t.Fatalf("health: %v", health)
	}
	resp, err = http.Post(srv.URL+"/api/score", "application/json",
		strings.NewReader(`{"sleepHours":8,"sleepQuality":9,"soreness":2,"stress":3,"restingHrDelta":0,"yesterdayLoad":4}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("score post: %v %v", resp, err)
	}
	resp.Body.Close()
	resp, err = http.Post(srv.URL+"/api/score", "application/json",
		strings.NewReader(`{"sleepHours":99}`))
	if err != nil || resp.StatusCode != 400 {
		t.Fatalf("validation post should 400: %v", resp.StatusCode)
	}
	resp.Body.Close()
}
