package box

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	oldRelease = "v2026.001.0000"
	newRelease = "v2026.002.0000"
	someRev    = "3f1c0a9d2b4e6f8091a2b3c4d5e6f708192a3b4c"
)

// reconcileProject writes the documents of a project, runs the command with every host's newest
// release being newRelease, and returns the project's directory and the repositories asked for.
func reconcileProject(t *testing.T, docs map[string]string, args ...string) (string, []string, error) {
	t.Helper()
	var asked []string
	old := newestReleaseFn
	newestReleaseFn = func(repo string) (string, error) {
		asked = append(asked, repo)
		if strings.Contains(repo, "unreachable") {
			return "", errors.New("host unreachable")
		}
		if strings.Contains(repo, "no-calver") {
			return "v1.2.3", nil
		}
		return newRelease, nil
	}
	t.Cleanup(func() { newestReleaseFn = old })
	dir := t.TempDir()
	for name, doc := range docs {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(doc), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	err := dispatchReconcile(args)
	return dir, asked, err
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestReconcileMovesCalVerTagsOnly — every CalVer tag of a repository reference moves, on any host, in
// `plugin:`, `import:` and `require:`; a rev, a branch, `latest`, another tag and an image reference
// stand (D-REF-5), and no other byte of the file changes.
func TestReconcileMovesCalVerTagsOnly(t *testing.T) {
	doc := `# the project
plugin:
    vm: '@github.com/opencharly/plugin-vm:` + oldRelease + `'   # kept
    pod: "@github.com/opencharly/plugin-pod:main"
    os: '@github.com/opencharly/plugin-os:latest'
    check: '@github.com/opencharly/plugin-check:` + someRev + `'
    task: '@github.com/opencharly/plugin-task:feat/x'
    lab: '@github.com/opencharly/plugin-lab:v1.2.3'
import:
    arch: '@github.com/opencharly/arch:` + oldRelease + `'
    lab: '@gitlab.com/example/lab:` + oldRelease + `'
    here: {path: ../here}
my-box:
    description: |-
        Words that name @github.com/opencharly/arch:` + oldRelease + ` in prose.
    from: 'ghcr.io/opencharly/arch:` + oldRelease + `'
    require:
        - '@github.com/opencharly/devtool/candy/devtool:` + oldRelease + `'
`
	dir, asked, err := reconcileProject(t, map[string]string{"charly.yml": doc})
	if err != nil {
		t.Fatal(err)
	}
	want := doc
	for _, ref := range []string{"@github.com/opencharly/plugin-vm:", "'@github.com/opencharly/arch:", "@gitlab.com/example/lab:", "@github.com/opencharly/devtool/candy/devtool:"} {
		want = strings.Replace(want, ref+oldRelease, ref+newRelease, 1)
	}
	if got := read(t, dir, "charly.yml"); got != want {
		t.Fatalf("reconciled:\n%s\nwant:\n%s", got, want)
	}
	if len(asked) != 4 {
		t.Errorf("asked %v, want each of the four repositories once", asked)
	}
}

// TestReconcileIsDoneWhenEveryTagIsTheNewest — a second run writes nothing.
func TestReconcileIsDoneWhenEveryTagIsTheNewest(t *testing.T) {
	doc := "plugin:\n    vm: '@github.com/opencharly/plugin-vm:" + newRelease + "'\n"
	dir, _, err := reconcileProject(t, map[string]string{"charly.yml": doc})
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, "charly.yml"); got != doc {
		t.Fatalf("a current document was written:\n%s", got)
	}
}

// TestReconcileDryRunWritesNothing — the diff is printed and no file changes.
func TestReconcileDryRunWritesNothing(t *testing.T) {
	doc := "plugin:\n    vm: '@github.com/opencharly/plugin-vm:" + oldRelease + "'\n"
	dir, _, err := reconcileProject(t, map[string]string{"charly.yml": doc}, "--dry-run")
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, "charly.yml"); got != doc {
		t.Fatalf("--dry-run wrote:\n%s", got)
	}
}

// TestReconcileWritesEveryFileOrNone — a host that cannot be asked fails the command naming the
// repository and the file, before any document is written.
func TestReconcileWritesEveryFileOrNone(t *testing.T) {
	first := "plugin:\n    vm: '@github.com/opencharly/plugin-vm:" + oldRelease + "'\n"
	dir, _, err := reconcileProject(t, map[string]string{
		"charly.yml":          first,
		"candy/x/charly.yml":  "x:\n    require: ['@github.com/opencharly/unreachable:" + oldRelease + "']\n",
		"box/other/notes.txt": "@github.com/opencharly/plugin-vm:" + oldRelease,
	})
	if err == nil || !strings.Contains(err.Error(), "github.com/opencharly/unreachable") || !strings.Contains(err.Error(), "candy/x/charly.yml") {
		t.Fatalf("err = %v", err)
	}
	if got := read(t, dir, "charly.yml"); got != first {
		t.Fatalf("a document was written although the command failed:\n%s", got)
	}
}

// TestReconcileRefusesARepositoryWithoutARelease — a repository whose newest tag is not CalVer has no
// release to move to (D-REF-11).
func TestReconcileRefusesARepositoryWithoutARelease(t *testing.T) {
	doc := "import:\n    a: '@github.com/example/no-calver:" + oldRelease + "'\n"
	dir, _, err := reconcileProject(t, map[string]string{"charly.yml": doc})
	if err == nil || !strings.Contains(err.Error(), "not a CalVer release") {
		t.Fatalf("err = %v", err)
	}
	if got := read(t, dir, "charly.yml"); got != doc {
		t.Fatalf("the document was written:\n%s", got)
	}
}

// TestReconcileNeedsAProject — a directory without a document is an error.
func TestReconcileNeedsAProject(t *testing.T) {
	if _, _, err := reconcileProject(t, nil); err == nil {
		t.Fatal("reconcile outside a project succeeded")
	}
}
