package desktoppr

import (
	"testing"

	"github.com/mole-squad/shizuku/app"
)

func TestSync_NoWallpaperDoesNothing(t *testing.T) {
	called := false
	orig := setWallpaper
	setWallpaper = func(string) error { called = true; return nil }
	t.Cleanup(func() { setWallpaper = orig })

	if err := New(Options{}).Sync(&app.Context{OutDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("wallpaper must not be set when none is configured")
	}
}

func TestSync_AbsolutePathPassedThrough(t *testing.T) {
	var got string
	orig := setWallpaper
	setWallpaper = func(p string) error { got = p; return nil }
	t.Cleanup(func() { setWallpaper = orig })

	if err := New(Options{Wallpaper: "/tmp/bg.png"}).Sync(&app.Context{OutDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if got != "/tmp/bg.png" {
		t.Fatalf("got %q", got)
	}
}
