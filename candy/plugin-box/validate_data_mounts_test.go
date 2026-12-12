package box

// validate_data_mounts_test.go — the data-volume rule's candy side is the MOUNT-POINT map
// (D-VOL-1): a `data:` step names the mount point it writes into, and the rule refuses a name no
// candy in the box declares. It reads the opaque body through the sdk's map crossing, so this test
// builds the body exactly as the producer does (rawbody.Encode of a map) and pins both directions.

import (
	"strings"
	"testing"

	"github.com/opencharly/sdk/deploykit"
	"github.com/opencharly/sdk/rawbody"
	"github.com/opencharly/spec/spec"
)

func TestValidateDataCandiesChecksMountPointNames(t *testing.T) {
	src := t.TempDir() // the data src dir exists, so only the volume rule can speak
	mounts := rawbody.Encode(map[string]spec.MountPoint{"data": {Path: spec.GuestPath("/data")}}, "mounts")

	run := func(dataVolume string) []string {
		data := rawbody.Encode([]spec.CandyData{{Volume: dataVolume, Src: "."}}, "data")
		model := spec.CandyModel{Name: "app", Data: data, SourceDir: src, Volumes: mounts}
		view := spec.CandyView{Name: "app", Volumes: mounts}
		vc := &vctx{
			models: map[string]spec.CandyModel{"app": model},
			boxes:  map[string]spec.ResolvedBoxView{"demo": {Candy: []string{"app"}}},
			dk:     map[string]deploykit.CandyModel{"app": deploykit.NewSpecCandyModel(model, view)},
		}
		var e vErr
		validateDataCandies(vc, &e)
		return e.msgs
	}

	t.Run("a declared mount point satisfies the data reference", func(t *testing.T) {
		for _, m := range run("data") {
			if strings.Contains(m, "data references volume") {
				t.Fatalf("declared mount point reported as undeclared: %s", m)
			}
		}
	})

	t.Run("an undeclared name is refused, and the message names it", func(t *testing.T) {
		msgs := run("missing")
		found := false
		for _, m := range msgs {
			if strings.Contains(m, `data references volume "missing" which is not declared`) {
				found = true
			}
		}
		if !found {
			t.Fatalf("undeclared mount point not refused; findings = %v", msgs)
		}
	})
}
