package box

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/opencharly/spec/spec"
)

// TestDeployVolumeHasNoPathField pins the spec contract the bind_mounts reader was adapted to:
// spec#456's volume-sharing cutover removed DeployVolume.Path (D-VOL-2 — a local `volume:` entry
// places a declared volume with its backing and host location, and never restates the container
// path). This test FAILS against the pre-cutover spec (v0.2026331.808, where the field existed) and
// PASSES on the pinned forward spec (v0.2026334.805). It is the regression that catches a backward
// repin or an accidental reintroduction of the removed field, which is exactly what broke the
// charly build the first time.
func TestDeployVolumeHasNoPathField(t *testing.T) {
	typ := reflect.TypeOf(spec.DeployVolume{})
	if f, ok := typ.FieldByName("Path"); ok {
		t.Fatalf("spec.DeployVolume still exposes field %q — the volume-sharing cutover (spec#456, "+
			"D-VOL-2) removed it; inspectBindMounts must not depend on a container path on the "+
			"deploy overlay read", f.Name)
	}
}

// TestInspectBindMountsHasNoDeployVolumePath is the consumer half of the contract above. It is a
// SOURCE invariant, deliberately, for the same reason source_invariant_test.go documents: the row is
// printed from a deploy-overlay read that needs a live sdk.Executor, so there is no pure function to
// call and the property that actually changed is which fields the source names and which columns the
// row emits. It fails on the pre-cutover source, whose row carried a fourth (path) column.
func TestInspectBindMountsHasNoDeployVolumePath(t *testing.T) {
	src, err := os.ReadFile("inspect_list.go")
	if err != nil {
		t.Fatalf("read inspect_list.go: %v", err)
	}
	s := string(src)

	// Prove the probe is pointed at the right file before trusting an absence below.
	if !strings.Contains(s, "func inspectBindMounts(") {
		t.Fatal("inspect_list.go no longer defines inspectBindMounts — this test is pointed at the wrong source")
	}
	if strings.Contains(s, "dv.Path") {
		t.Error("inspectBindMounts still names dv.Path; spec#456 removed DeployVolume.Path (D-VOL-2) — " +
			"the container path is not on the deploy overlay")
	}

	// The row is name/host/type: exactly three columns, no path. A raw string here keeps the
	// format's literal `\t` escapes as they appear in the source.
	const wantRow = `fmt.Printf("%s\t%s\t%s\n", dv.Name, dv.Host, dv.Type)`
	if !strings.Contains(s, wantRow) {
		t.Errorf("inspectBindMounts bind_mounts row is not the 3-column name/host/type form %q", wantRow)
	}
	if strings.Contains(s, "dv.Name, dv.Host, dv.Path, dv.Type") {
		t.Error("inspectBindMounts bind_mounts row still carries the removed path column")
	}
}
