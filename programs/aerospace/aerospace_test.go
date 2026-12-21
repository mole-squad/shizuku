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

func TestGenerate_DefaultsHaveNoWorkspaceKeys(t *testing.T) {
	got := render(t, Options{})
	for _, unwanted := range []string{"mode term", "workspace-back-and-forth' ]\n\nalt-q", "alt-q"} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("default config must not contain %q:\n%s", unwanted, got)
		}
	}
}

func TestGenerate_RendersKeysAndTermWorkspace(t *testing.T) {
	got := render(t, Options{
		Keys:          []WorkspaceKey{{Key: "q", Workspace: "1", FocusFollows: true}, {Key: "b", Workspace: "web"}},
		TermWorkspace: "term",
		TermMoveKey:   "t",
	})
	for _, want := range []string{
		"alt-space = [ 'mode term', 'workspace term' ]",
		"alt-q = [ 'mode main', 'workspace 1' ]",
		"alt-shift-q = 'move-node-to-workspace 1 --focus-follows-window'",
		"alt-shift-b = 'move-node-to-workspace web'\n",
		"alt-shift-t = 'move-node-to-workspace term --focus-follows-window'",
		"[mode.term.binding]",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q:\n%s", want, got)
		}
	}
}

func TestGenerate_RendersWorkspaces(t *testing.T) {
	got := render(t, Options{Workspaces: []AppWorkspace{
		{AppID: "com.example.focus", Workspace: "T", FocusFollows: true},
		{AppID: "com.example.plain", Workspace: "3"},
	}})
	for _, want := range []string{
		"[[on-window-detected]]\nif.app-id = 'com.example.focus'\nrun = [ 'move-node-to-workspace T --focus-follows-window' ]",
		"[[on-window-detected]]\nif.app-id = 'com.example.plain'\nrun = [ 'move-node-to-workspace 3' ]",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q:\n%s", want, got)
		}
	}
}

func TestGenerate_RendersFloatingBeforeWorkspaces(t *testing.T) {
	got := render(t, Options{
		Workspaces: []AppWorkspace{{AppID: "com.example.a", Workspace: "1"}},
		Floating:   []string{"com.example.a", "com.example.b"},
	})
	float := "if.app-id = 'com.example.a'\nrun = [ 'layout floating' ]"
	move := "if.app-id = 'com.example.a'\nrun = [ 'move-node-to-workspace 1' ]"
	if !strings.Contains(got, float) || !strings.Contains(got, move) ||
		!strings.Contains(got, "if.app-id = 'com.example.b'\nrun = [ 'layout floating' ]") {
		t.Fatalf("missing floating or workspace rule:\n%s", got)
	}
	if strings.Index(got, float) > strings.Index(got, move) {
		t.Fatalf("floating must come first:\n%s", got)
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
