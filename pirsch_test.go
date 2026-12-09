package pirsch_test

import (
	"html/template"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	pirsch "github.com/jeffersongoncalves/laravel-go-pirsch"
)

func equal(t *testing.T, got template.HTML, want string) {
	t.Helper()
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func withCode(code string) pirsch.Settings {
	return pirsch.Settings{IdentificationCode: new(code)}
}

func TestRendersTheScriptForAValidCode(t *testing.T) {
	equal(t, pirsch.Script(withCode("AbC123"), "n"), `<script nonce="n" defer src="https://api.pirsch.io/pa.js" id="pianjs" data-code="AbC123"></script>`)
}

func TestRendersNothingWithoutAValidCode(t *testing.T) {
	equal(t, pirsch.Script(pirsch.Settings{}, ""), "")
	equal(t, pirsch.Script(withCode(`abc"x`), ""), "")
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := pirsch.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, "")

	configured := withCode("AbC123")
	if err := settings.Save(ctx, configured); err != nil {
		t.Fatal(err)
	}
	html, err = pirsch.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, string(pirsch.Script(configured, "n")))
	if html == "" {
		t.Fatal("nothing rendered")
	}
}
