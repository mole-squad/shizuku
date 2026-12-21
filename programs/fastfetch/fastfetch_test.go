package fastfetch

import (
	"os"
	"strings"
	"testing"

	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/styles"
)

func generate(t *testing.T, opts Options) *app.GenerateResult {
	t.Helper()
	result, err := New(opts).Generate(&app.Context{OutDir: t.TempDir(), Styles: styles.New()})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestGenerateWithoutLogoHasNoLogoBlock(t *testing.T) {
	result := generate(t, Options{})
	data, err := os.ReadFile(result.FileMap["config.jsonc"])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "logo") {
		t.Errorf("unexpected logo block:\n%s", data)
	}
	if len(result.FileMap) != 1 {
		t.Errorf("expected only config.jsonc, got %v", result.FileMap)
	}
}

func TestGenerateWritesGivenLogo(t *testing.T) {
	result := generate(t, Options{Logo: Logo{Name: "mine.png", Data: []byte("img")}})
	data, err := os.ReadFile(result.FileMap["config.jsonc"])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "~/.config/fastfetch/mine.png") {
		t.Errorf("config does not point at the logo:\n%s", data)
	}
	logo, err := os.ReadFile(result.FileMap["mine.png"])
	if err != nil || string(logo) != "img" {
		t.Errorf("logo = %q, err %v", logo, err)
	}
}
