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

func TestGenerate_DefaultsHaveNothingPersonal(t *testing.T) {
	got := render(t, Options{})
	for _, unwanted := range []string{"on-window-detected", "workspace-to-monitor-force-assignment"} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("default config must not contain %q:\n%s", unwanted, got)
		}
	}
}

func TestGenerate_RendersRules(t *testing.T) {
	got := render(t, Options{Rules: []Rule{
		{AppID: "com.example.floaty", Workspace: "2", Floating: true},
		{AppID: "com.example.focus", Workspace: "T", FocusFollows: true},
		{AppID: "com.example.plain", Workspace: "3"},
		{AppID: "com.example.onlyfloat", Floating: true},
	}})
	for _, want := range []string{
		"[[on-window-detected]]\nif.app-id = 'com.example.floaty'\nrun = [ 'layout floating', 'move-node-to-workspace 2' ]",
		"if.app-id = 'com.example.focus'\nrun = [ 'move-node-to-workspace T --focus-follows-window' ]",
		"if.app-id = 'com.example.plain'\nrun = [ 'move-node-to-workspace 3' ]",
		"if.app-id = 'com.example.onlyfloat'\nrun = [ 'layout floating' ]",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q:\n%s", want, got)
		}
	}
}

func TestGenerate_RendersMonitorMapping(t *testing.T) {
	got := render(t, Options{Monitors: []WorkspaceMonitor{
		{Workspace: "1", Monitors: []string{"main"}},
		{Workspace: "5", Monitors: []string{"secondary", "main"}},
	}})
	want := "[workspace-to-monitor-force-assignment]\n1 = [ 'main' ]\n5 = [ 'secondary', 'main' ]\n"
	if !strings.Contains(got, want) {
		t.Fatalf("missing monitor mapping:\n%s", got)
	}
}

func TestRuleCommands(t *testing.T) {
	if got := (Rule{AppID: "x"}).Commands(); len(got) != 0 {
		t.Fatalf("empty rule has commands: %v", got)
	}
}
