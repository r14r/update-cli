package updater

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/r14r/update-cli/src/lib/config"
	"github.com/r14r/update-cli/src/lib/projectsetup"
)

func TestPersistentNoReleasesViaConfigSet(t *testing.T) {
	root := t.TempDir()
	downloads := t.TempDir()
	cfg, err := config.Init(root, config.InitOptions{ProjectName: "persistent-release-demo", SourceType: "download", Folder: downloads})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.UseReleases {
		t.Fatal("fresh projects must enable releases by default")
	}
	if _, err := config.Set(root, []string{"use-releases=no"}); err != nil {
		t.Fatal(err)
	}
	cfg, err = config.Load(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.UseReleases {
		t.Fatal("use-releases=no was not persisted")
	}
	archive := releaseZip(t, downloads, "persistent-release-demo", "1.0.0", map[string]string{"app.txt": "installed"})
	if err := Run(context.Background(), "1.9.1", []string{"update", "--archive", archive, "--root", root, "--no-setup", "--noui"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cfg.CurrentDir, "app.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cfg.ReleaseRoot); !os.IsNotExist(err) {
		t.Fatalf("release folder created despite persisted useReleases=false: %v", err)
	}
	if _, err := config.Set(root, []string{"use-releases=yes"}); err != nil {
		t.Fatal(err)
	}
	cfg, err = config.Load(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.UseReleases {
		t.Fatal("use-releases=yes was not persisted")
	}
}

func TestManifestUseReleasesOverridesRuntimeConfig(t *testing.T) {
	root := t.TempDir()
	_, err := config.Init(root, config.InitOptions{ProjectName: "manifest-release-demo", SourceType: "download", Folder: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		setting string
		want    bool
	}{
		{setting: "false", want: false},
		{setting: "true", want: true},
	} {
		body := "schemaVersion: 2\nproject:\n  name: Demo\n  slug: manifest-release-demo\nupdate:\n  useReleases: " + tc.setting + "\n"
		file := filepath.Join(root, "update-cli.yaml")
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		manifest, err := projectsetup.ParseManifest(file)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := config.Load(root, "")
		if err != nil {
			t.Fatal(err)
		}
		cfg, err = config.ApplyProjectOverrides(cfg, projectsetup.ConfigOverrides(manifest))
		if err != nil {
			t.Fatal(err)
		}
		if cfg.UseReleases != tc.want {
			t.Fatalf("update.useReleases=%s produced %v", tc.setting, cfg.UseReleases)
		}
	}
}

func TestManifestRejectsInvalidUseReleases(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "update-cli.yaml")
	if err := os.WriteFile(file, []byte("schemaVersion: 2\nupdate:\n  useReleases: sometimes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := projectsetup.ParseManifest(file); err == nil {
		t.Fatal("invalid update.useReleases should be rejected")
	}
}
