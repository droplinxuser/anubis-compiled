package proofofwork

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"sync"

	"github.com/TecharoHQ/anubis/internal"
	"github.com/TecharoHQ/anubis/lib/localization"
	"github.com/TecharoHQ/anubis/web"
	"github.com/a-h/templ"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// uss: the challenge page carries its script, the worker source and its texts.
// A browser used to fetch three files one after another before it could finish,
// each a round trip.  The files stay served at their own addresses for pages
// that were open during an update.

const licenseNote = "/*! MIT licensed, see the head of /.within.website/x/cmd/anubis/static/js/main.mjs */\n"

var leadingBanner = regexp.MustCompile(`(?s)\A\s*/\*.*?\*/\s*`)

// scripts is the same in every page: compressed once, at start.  A script that
// cannot be put into a page stops Anubis there, not in a browser.
var scripts = internal.PrecompressedText(
	`<script id="anubis-worker" type="text/plain">` + licenseNote + inlineScript("static/js/worker/sha256.mjs") + `</script>` +
		// data-cfasync: Cloudflare's Rocket Loader would hold the script back.
		`<script id="anubis-main" data-cfasync="false">` + licenseNote + inlineScript("static/js/main.mjs") + `</script>`)

// inlineScript reads a built script without its licence banner and refuses one
// that could end its <script> element early.
func inlineScript(name string) string {
	raw, err := web.Static.ReadFile(name)
	if err != nil {
		panic(fmt.Errorf("[unexpected] built-in script %s is missing: %w", name, err))
	}
	src := leadingBanner.ReplaceAllString(string(raw), "")
	lower := strings.ToLower(src)
	for _, bad := range []string{"</script", "<script", "<!--"} {
		if strings.Contains(lower, bad) {
			panic(fmt.Errorf("[unexpected] built-in script %s contains %q and cannot be put into a page", name, bad))
		}
	}
	return strings.TrimSpace(src)
}

// scriptTexts are the messages main.ts shows, without their js_ prefix.
var scriptTexts = []string{
	"calculating", "calculating_difficulty", "calculation_error", "calculation_error_msg",
	"challenge_error", "challenge_error_msg", "cookies_error", "finished_reading",
	"missing_feature", "speed", "verification_longer", "web_workers_error",
}

var textsByLanguage sync.Map // language tag -> JSON

// textsJSON returns the script's messages in lang, English where one has no
// translation.  lang is a tag of the message bundle, so the cache stays small.
func textsJSON(lang string) (string, error) {
	if v, ok := textsByLanguage.Load(lang); ok {
		return v.(string), nil
	}
	loc := localization.NewLocalizationService().GetLocalizer(lang)
	en := localization.NewLocalizationService().GetLocalizer("en")
	texts := make(map[string]string, len(scriptTexts))
	for _, key := range scriptTexts {
		id := "js_" + key
		msg, err := loc.Localize(&i18n.LocalizeConfig{MessageID: id})
		if err != nil || msg == "" {
			if msg, err = en.Localize(&i18n.LocalizeConfig{MessageID: id}); err != nil {
				return "", fmt.Errorf("message %s: %w", id, err)
			}
		}
		texts[id] = msg
	}
	// json.Marshal escapes <, > and &, so no text can end the element.
	out, err := json.Marshal(texts)
	if err != nil {
		return "", err
	}
	textsByLanguage.Store(lang, string(out))
	return string(out), nil
}

// inlineScripts renders the texts, the worker source and the script itself.
// It comes last in the page: the script runs at once and needs the elements.
func inlineScripts(localizer *localization.SimpleLocalizer) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		texts, err := textsJSON(localizer.GetLang())
		if err != nil {
			return err
		}
		for _, part := range []string{`<script id="anubis_texts" type="application/json">`, texts, `</script>`, scripts} {
			if _, err := io.WriteString(w, part); err != nil {
				return err
			}
		}
		return nil
	})
}
