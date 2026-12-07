package updater

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/r14r/update-cli/src/lib/config"
)

func TestNoReleasesInstallsWithoutReleaseDirectory(t *testing.T) {
	root := t.TempDir()
	downloads := t.TempDir()
	cfg, err := config.Init(root, config.InitOptions{ProjectName: "no-release-demo", SourceType: "download", Folder: downloads})
	if err != nil {
		t.Fatal(err)
	}
	archive := releaseZip(t, downloads, "no-release-demo", "1.0.0", map[string]string{"app.txt": "installed"})
	if err := Run(context.Background(), "1.9.0", []string{"update", "--archive", archive, "--root", root, "--no-setup", "--no-releases", "--noui"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(cfg.CurrentDir, "app.txt"))
	if err != nil || string(data) != "installed" {
		t.Fatalf("current not installed: %q, %v", data, err)
	}
	if _, err := os.Stat(cfg.ReleaseRoot); !os.IsNotExist(err) {
		t.Fatalf("release folder must not exist: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "VERSION")); err != nil || string(data) != "1.0.0\n" {
		t.Fatalf("root VERSION missing: %q, %v", data, err)
	}
}

func TestNoReleasesPreservesPreviousCurrentOnFailedSetup(t *testing.T) {
	root := t.TempDir()
	downloads := t.TempDir()
	cfg, err := config.Init(root, config.InitOptions{ProjectName: "no-release-failure", SourceType: "download", Folder: downloads})
	if err != nil {
		t.Fatal(err)
	}
	v1 := releaseZip(t, downloads, "no-release-failure", "1.0.0", map[string]string{"app.txt": "old"})
	if err := Run(context.Background(), "1.9.0", []string{"update", "--archive", v1, "--root", root, "--no-setup", "--no-releases", "--noui"}); err != nil {
		t.Fatal(err)
	}
	v2 := releaseZip(t, downloads, "no-release-failure", "2.0.0", map[string]string{
		"app.txt":         "new",
		"update-cli.yaml": "schemaVersion: 1\nproject:\n  name: Failure\nsteps:\n  - id: fail\n    run: exit 17\n",
	})
	if err := Run(context.Background(), "1.9.0", []string{"update", "--archive", v2, "--root", root, "--setup", "--no-releases", "--noui"}); err == nil {
		t.Fatal("expected staged setup failure")
	}
	if b, err := os.ReadFile(filepath.Join(cfg.CurrentDir, "app.txt")); err != nil || string(b) != "old" {
		t.Fatalf("current changed after failed staged setup: %q %v", b, err)
	}
	if _, err := os.Stat(cfg.ReleaseRoot); !os.IsNotExist(err) {
		t.Fatalf("release folder created: %v", err)
	}
}
