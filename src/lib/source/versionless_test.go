package source

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/r14r/update-cli/src/lib/config"
)

func TestVersionlessRepositoryRequiresOptIn(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	origin := t.TempDir()
	gitTestRun(t, origin, "init", "-b", "main")
	gitTestRun(t, origin, "config", "user.name", "Test")
	gitTestRun(t, origin, "config", "user.email", "test@example.invalid")
	if err := os.WriteFile(filepath.Join(origin, "app.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitTestRun(t, origin, "add", ".")
	gitTestRun(t, origin, "commit", "-m", "initial")
	opts := Options{ProjectName: "demo", Mode: config.ModePull,
		Source:             config.SourceConfig{Type: Repository, Repository: origin, Ref: "main"},
		RepositoryCacheDir: filepath.Join(t.TempDir(), "cache"), WorkDir: t.TempDir()}
	if _, err := Fetch(context.Background(), opts); err == nil {
		t.Fatal("missing VERSION unexpectedly accepted without flag")
	}
	opts.SkipVersionMissing = true
	artifact, err := Fetch(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if !artifact.VersionSynthesized || artifact.VersionText != "0.0.0" {
		t.Fatalf("unexpected synthesized artifact: %+v", artifact)
	}
	if _, err := os.Stat(filepath.Join(artifact.ContentDir, "VERSION")); !os.IsNotExist(err) {
		t.Fatalf("snapshot should not have VERSION before updater validation: %v", err)
	}
	opts.Source.Version = "2.3.4"
	artifact, err = Fetch(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if artifact.VersionText != "2.3.4" {
		t.Fatalf("configured fallback ignored: %s", artifact.VersionText)
	}
}
