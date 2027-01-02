package proofofwork

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/TecharoHQ/anubis/lib/localization"
)

func renderPage(t *testing.T, acceptLanguage string) string {
	t.Helper()
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Accept-Language", acceptLanguage)
	var sb strings.Builder
	if err := page(localization.GetLocalizer(r)).Render(t.Context(), &sb); err != nil {
		t.Fatal(err)
	}
	return sb.String()
}

// The page must not wait for any other file before it can solve the challenge.
func TestPageNeedsNoOtherFile(t *testing.T) {
	out := renderPage(t, "en")
	if regexp.MustCompile(`<(?:script|link|img)[^>]*\s(?:src|href)=`).MatchString(out) {
		t.Error("the challenge page loads another file")
	}
	for _, id := range []string{"anubis_texts", "anubis-worker", "anubis-main"} {
		if strings.Count(out, `id="`+id+`"`) != 1 {
			t.Errorf("element %s is not in the page exactly once", id)
		}
	}
	// The script runs as it is parsed: what it needs comes before it.
	main := strings.Index(out, `id="anubis-main"`)
	for _, before := range []string{`id="status"`, `id="progress"`, `<details`, `id="anubis_texts"`, `id="anubis-worker"`} {
		if at := strings.Index(out, before); at == -1 || at > main {
			t.Errorf("%s is not rendered before the script", before)
		}
	}
	if open, end := strings.Count(out, "<script"), strings.Count(out, "</script>"); open != 3 || end != 3 {
		t.Errorf("wanted 3 script elements, got %d opened and %d closed", open, end)
	}
}

func TestTextsInEveryLanguage(t *testing.T) {
	files, err := os.ReadDir("../../localization/locales")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		lang := strings.TrimSuffix(f.Name(), ".json")
		if lang == "manifest" {
			continue
		}
		raw, err := textsJSON(lang)
		if err != nil {
			t.Errorf("%s: %v", lang, err)
			continue
		}
		var texts map[string]string
		if err := json.Unmarshal([]byte(raw), &texts); err != nil {
			t.Errorf("%s: %v", lang, err)
		}
		if strings.Contains(raw, "<") {
			t.Errorf("%s: an unescaped < in the texts", lang)
		}
		for _, key := range scriptTexts {
			if texts["js_"+key] == "" {
				t.Errorf("%s: no text for %s", lang, key)
			}
		}
	}
	if en, fr := renderPage(t, "en"), renderPage(t, "fr"); en == fr {
		t.Error("the French page has English texts")
	}
}

// Every message main.ts asks for must be in the page.
func TestTextsCoverTheScript(t *testing.T) {
	src, err := os.ReadFile("../../../web/js/main.ts")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`\bt\("([a-z_]+)"\)`).FindAllStringSubmatch(string(src), -1) {
		if !slices.Contains(scriptTexts, m[1]) {
			t.Errorf("main.ts uses the text %q, which the page does not carry", m[1])
		}
	}
}
