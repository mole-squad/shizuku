package aerospace

import (
	"os"
	"strings"
	"testing"

	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/styles"
)

func render(t *testing.T, opts Options) string {
	t.Helper()
	result, err := New(opts).Generate(&app.Context{OutDir: t.TempDir(), Styles: styles.New()})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(result.FileMap["aerospace.toml"])
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestGenerate_NoRulesRendersNone(t *testing.T) {
	if got := render(t, Options{}); strings.Contains(got, "on-window-detected") {
		t.Fatalf("default config must have no window rules:\n%s", got)
	}
}

func TestGenerate_RendersRules(t *testing.T) {
	got := render(t, Options{Rules: []Rule{
		{AppID: "com.example.app", Run: []string{"layout floating", "move-node-to-workspace 2"}},
	}})
	want := "[[on-window-detected]]\nif.app-id = 'com.example.app'\nrun = [ 'layout floating', 'move-node-to-workspace 2' ]"
	if !strings.Contains(got, want) {
		t.Fatalf("missing rule:\n%s", got)
	}
}
