package config

import (
	"path/filepath"
	"testing"

	"github.com/ryanmccool/static-comics/filesystem"
	"github.com/ryanmccool/static-comics/key"
	"github.com/ryanmccool/static-comics/where"
	"github.com/spf13/viper"
)

func TestEnvNameUsesStaticComicsPrefix(t *testing.T) {
	if got := EnvName("downloader.path"); got != "STATIC_COMICS_DOWNLOADER_PATH" {
		t.Fatalf("EnvName() = %q, want STATIC_COMICS_DOWNLOADER_PATH", got)
	}
	for i, name := range EnvExposed {
		if name == "" {
			t.Fatalf("empty configuration key is exposed at index %d", i)
		}
		if got := EnvName(name); got == "STATIC_COMICS_" {
			t.Fatalf("EnvName(%q) returned an empty static-comics variable", name)
		}
	}
}

func TestSetupReadsStaticComicsEnvironment(t *testing.T) {
	filesystem.SetOsFs()
	viper.Reset()
	configDir := filepath.Join(t.TempDir(), "static-comics")
	t.Setenv(where.EnvConfigPath, configDir)
	t.Setenv(EnvName(key.FormatsUse), "cbz")
	t.Cleanup(func() {
		viper.Reset()
		filesystem.SetOsFs()
	})

	if err := Setup(); err != nil {
		t.Fatal(err)
	}
	if got := viper.GetString(key.FormatsUse); got != "cbz" {
		t.Fatalf("formats.use = %q, want cbz", got)
	}
}
