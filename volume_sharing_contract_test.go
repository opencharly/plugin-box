package box

import (
	"reflect"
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
