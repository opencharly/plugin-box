package box

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	oldRelease = "v2026.001.0000"
	newRelease = "v2026.002.0000"
)

var testDigest = "sha256:" + strings.Repeat("d", 64)

// reconcileProject writes doc as a project's charly.yml, runs the reconcile with a stub digest
// and newest tag, and returns the file.
func reconcileProject(t *testing.T, doc string, args ...string) string {
	t.Helper()
	oldDigest, oldTag := releaseDigestFn, latestTagFn
	releaseDigestFn = func(string, string) (string, error) { return testDigest, nil }
	latestTagFn = func(string) (string, error) { return newRelease, nil }
	t.Cleanup(func() { releaseDigestFn, latestTagFn = oldDigest, oldTag })
	dir := t.TempDir()
	path := filepath.Join(dir, "charly.yml")
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	if err := dispatchReconcile(args); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestReconcileWritesReleaseAndDigestInTheEntrysStyle(t *testing.T) {
	got := reconcileProject(t, `plugin:
    plugin-a: {repo: opencharly/plugin-a}
    plugin-b:
        repo: opencharly/plugin-b
    plugin-c: {repo: "opencharly/plugin-c", release: v2026.001.0000, digest: "sha256:0"}
`)
	want := `plugin:
    plugin-a: {repo: opencharly/plugin-a, release: ` + newRelease + `, digest: "` + testDigest + `"}
    plugin-b:
        repo: opencharly/plugin-b
        release: ` + newRelease + `
        digest: ` + testDigest + `
    plugin-c: {repo: "opencharly/plugin-c", release: ` + oldRelease + `, digest: "` + testDigest + `"}
`
	if got != want {
		t.Fatalf("reconciled:\n%s\nwant:\n%s", got, want)
	}
}

// A declaration and a candy pin of one repository are one set of references: both move to the
// newest, and a second run changes nothing.
func TestReconcileAlignsADeclarationWithAPinOfItsRepository(t *testing.T) {
	doc := `plugin:
    plugin-a: {repo: opencharly/plugin-a, release: v2026.001.0000, digest: "sha256:0"}
box:
    candy:
        require:
            - "@github.com/opencharly/plugin-a/candy/plugin-a:v2026.002.0000"
`
	got := reconcileProject(t, doc)
	if !strings.Contains(got, "release: "+newRelease) || strings.Contains(got, oldRelease) {
		t.Fatalf("not aligned:\n%s", got)
	}
	if again := reconcileProject(t, got); again != got {
		t.Fatalf("a second run changed the file:\n%s", again)
	}
}

func TestReconcileDryRunWritesNothing(t *testing.T) {
	doc := "plugin:\n    plugin-a: {repo: opencharly/plugin-a}\n"
	if got := reconcileProject(t, doc, "--dry-run"); got != doc {
		t.Fatalf("--dry-run wrote:\n%s", got)
	}
}

// A candy's own `plugin:` block is not a declaration.
func TestReconcileLeavesACandysPluginBlock(t *testing.T) {
	doc := "my-plugin:\n    candy:\n        plugin:\n            x: {repo: opencharly/plugin-a}\n"
	if got := reconcileProject(t, doc); got != doc {
		t.Fatalf("a nested plugin block was written:\n%s", got)
	}
}

// An overridden repository is a working tree, not the release its digest names.
func TestReleaseDigestRefusesAnOverriddenRepository(t *testing.T) {
	t.Setenv("CHARLY_REPO_OVERRIDE", "github.com/opencharly/plugin-a="+t.TempDir())
	_, err := releaseDigestFn("github.com/opencharly/plugin-a", oldRelease)
	if err == nil || !strings.Contains(err.Error(), "overridden") {
		t.Fatalf("err = %v", err)
	}
}
