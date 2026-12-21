package helix

import (
	"os"
	"strings"
	"testing"

	"github.com/mole-squad/shizuku/app"
	"github.com/mole-squad/shizuku/styles"
	"github.com/mole-squad/shizuku/styles/themes"
)

func TestThemeNameDefaultsToActiveTheme(t *testing.T) {
	for opts, want := range map[Options]string{{}: "sylveon", {ThemeName: "custom"}: "custom"} {
		result, err := New(opts).Generate(&app.Context{OutDir: t.TempDir(), Styles: styles.New(styles.WithTheme(themes.Sylveon))})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := result.FileMap["themes/"+want+".toml"]; !ok {
			t.Errorf("expected themes/%s.toml in %v", want, result.FileMap)
		}
		data, err := os.ReadFile(result.FileMap["config.toml"])
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(data), "theme = \""+want+"\"") {
			t.Errorf("config.toml does not select %s:\n%s", want, data)
		}
	}
}
