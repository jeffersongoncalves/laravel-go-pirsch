// Package pirsch renders the Pirsch Analytics script for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same pirsch group as the PHP package.
// [Render] returns the HTML for your layout, [Script] renders given settings.
package pirsch

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the pirsch settings group.
type Settings struct {
	// IdentificationCode is the Pirsch identification code (letters and digits). Anything else =
	// no script.
	IdentificationCode *string `json:"identification_code"`
}

// Group is the settings group, the same as the PHP package's.
func (Settings) Group() string { return "pirsch" }

// IsConfigured reports whether the identification code is letters and digits only.
func (s Settings) IsConfigured() bool {
	code := deref(s.IdentificationCode)
	return code != "" && strings.Trim(code, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789") == ""
}

// Script returns the Pirsch <script>, or "" without a valid identification code.
// nonce is the CSP nonce, "" for none.
func Script(s Settings, nonce string) template.HTML {
	if !s.IsConfigured() {
		return ""
	}
	return template.HTML(fmt.Sprintf(`<script%s defer src="https://api.pirsch.io/pa.js" id="pianjs" data-code="%s"></script>`, nonceAttribute(nonce), *s.IdentificationCode))
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce], set by
// e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes, like Blade's {{ }}.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
