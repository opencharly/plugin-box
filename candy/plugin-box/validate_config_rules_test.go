package box

// validate_config_rules_test.go — tests relocated VERBATIM from charly core alongside their
// subjects (K3-W2, task #13, "tests move with subjects"): TestBoxBaseFromXOR_RejectsConflict (was
// charly/cue_entity_xor_test.go), TestValidateBuildTunables (was charly/validate_test.go), and the
// HOST-NATURAL rule block's validateBuildAndDistro/validateBuilderRefs cases (was the tail of
// charly/validate_fixture_test.go). boxMapOf/testDistroConfig/testBuilderCfg are minimal
// plugin-local re-derivations of the charly-core test helpers of the same name (a small fixture
// duplicated across the module boundary is fine, R3 — the two modules cannot share test-only
// helpers, same class as findSimilarName/levenshteinDistance in validate.go) — covering exactly the
// vocabulary these tests exercise (pac/rpm/zypper formats, pixi/npm/cargo/aur builders), not the
// full charly/testdata/build.yml fixture the core helpers loaded.

import (
	"strings"
	"testing"

	"github.com/opencharly/spec/spec"
)

// boxMapOf folds typed BoxConfig test literals into the generic image map (spec.BoxMap), mirroring
// charly/node_loader_test.go's helper of the same name.
func boxMapOf(m map[string]spec.BoxConfig) spec.BoxMap {
	out := make(spec.BoxMap, len(m))
	for k, v := range m {
		out[k] = spec.EncodeBox(v)
	}
	return out
}

// testDistroConfig returns a minimal DistroConfig covering exactly the format vocabulary
// validateBuildAndDistro's moved test cases exercise: "pac" valid, everything else ("invalid",
// "zypper", "rpm") not.
func testDistroConfig() *spec.DistroConfig {
	return &spec.DistroConfig{
		Distro: map[string]*spec.ResolvedDistro{
			"arch": {Format: map[string]*spec.Format{"pac": {}}},
		},
	}
}

// testBuilderCfg returns a minimal BuilderConfig covering exactly the builder-type vocabulary
// validateBuilderRefs's moved test cases exercise.
func testBuilderCfg() *spec.BuilderConfig {
	return &spec.BuilderConfig{
		Builder: map[string]*spec.Builder{
			"pixi": {}, "npm": {}, "cargo": {}, "aur": {},
		},
	}
}

// TestBoxBaseFromXOR_RejectsConflict proves a box authoring BOTH base: and from:
// is rejected (the former `#Box & ({from?: _|_} | {base?: _|_})` disjunction),
// while base-only, from-only, and NEITHER (a scratch box — the disjunction's
// "at most one" semantics) are all accepted.
func TestBoxBaseFromXOR_RejectsConflict(t *testing.T) {
	cases := []struct {
		name   string
		box    spec.BoxConfig
		reject bool
	}{
		{"base+from conflict", spec.BoxConfig{Base: "fedora", From: "builder:scratch-builder"}, true},
		{"base only", spec.BoxConfig{Base: "fedora"}, false},
		{"from only", spec.BoxConfig{From: "builder:scratch-builder"}, false},
		{"neither (scratch box)", spec.BoxConfig{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Unit: the shared predicate (one rule, two seams — R3).
			if got := tc.box.HasBaseFromConflict(); got != tc.reject {
				t.Fatalf("HasBaseFromConflict()=%v, want %v", got, tc.reject)
			}
			// Integration: the validate-time surface that collects the error.
			cfg := &spec.Config{Box: boxMapOf(map[string]spec.BoxConfig{"b": tc.box})}
			errs := &spec.ValidationError{}
			validateBoxBaseFrom(cfg, spec.ResolveOpts{}, errs)
			if tc.reject && !errs.HasErrors() {
				t.Errorf("validateBoxBaseFrom accepted a base+from box (should reject)")
			}
			if !tc.reject && errs.HasErrors() {
				t.Errorf("validateBoxBaseFrom rejected a valid box: %v", errs.Error())
			}
		})
	}
}

// TestValidateBuildAndDistro_InvalidPkg. A build format not in the vocabulary.
func TestValidateBuildAndDistro_InvalidPkg(t *testing.T) {
	cfg := &spec.Config{Box: boxMapOf(map[string]spec.BoxConfig{"app": {Build: []string{"invalid"}}})}
	errs := &spec.ValidationError{}
	validateBuildAndDistro(cfg, testDistroConfig(), errs)
	if !errs.HasErrors() || !strings.Contains(errs.Error(), "is not valid") {
		t.Errorf("want 'is not valid', got: %v", errs.Errors)
	}
}

// TestValidateBuildAndDistro_InvalidPkgValue.
func TestValidateBuildAndDistro_InvalidPkgValue(t *testing.T) {
	cfg := &spec.Config{Box: boxMapOf(map[string]spec.BoxConfig{"app": {Build: []string{"zypper"}}})}
	errs := &spec.ValidationError{}
	validateBuildAndDistro(cfg, testDistroConfig(), errs)
	if !errs.HasErrors() || !strings.Contains(errs.Error(), "is not valid") {
		t.Errorf("want 'is not valid', got: %v", errs.Errors)
	}
}

// TestValidateBuildAndDistro_PacValid. `pac` is a valid vocabulary format.
func TestValidateBuildAndDistro_PacValid(t *testing.T) {
	cfg := &spec.Config{Box: boxMapOf(map[string]spec.BoxConfig{"app": {Build: []string{"pac"}}})}
	errs := &spec.ValidationError{}
	validateBuildAndDistro(cfg, testDistroConfig(), errs)
	if errs.HasErrors() {
		t.Errorf("pac should be valid, got: %v", errs.Errors)
	}
}

// TestValidateBuilderRefs_SelfBuilder. A per-image builder referencing self.
func TestValidateBuilderRefs_SelfBuilder(t *testing.T) {
	cfg := &spec.Config{
		Box: boxMapOf(map[string]spec.BoxConfig{
			"myimg": {Candy: []string{"pixi"}, Builder: spec.BuilderMap{"pixi": "myimg"}},
		}),
	}
	errs := &spec.ValidationError{}
	validateBuilderRefs(cfg, testBuilderCfg(), errs)
	if !errs.HasErrors() || !strings.Contains(errs.Error(), "cannot reference self") {
		t.Errorf("want 'cannot reference self', got: %v", errs.Errors)
	}
}

// TestValidateBuilderRefs_PerImageNotFound.
func TestValidateBuilderRefs_PerImageNotFound(t *testing.T) {
	cfg := &spec.Config{
		Box: boxMapOf(map[string]spec.BoxConfig{
			"app": {Candy: []string{"pixi"}, Builder: spec.BuilderMap{"pixi": "nonexistent"}},
		}),
	}
	errs := &spec.ValidationError{}
	validateBuilderRefs(cfg, testBuilderCfg(), errs)
	if !errs.HasErrors() || !strings.Contains(errs.Error(), "is not found") {
		t.Errorf("want 'is not found', got: %v", errs.Errors)
	}
}

// charly#853: validate must reject a base: that cannot be an image name, and must NOT reject the
// cases that depend on the host.
func TestBoxBaseValueMustBeAnImageReference(t *testing.T) {
	cases := []struct {
		name   string
		base   string
		reject bool
	}{
		{"fully-qualified ref", "quay.io/fedora/fedora:43", false},
		{"bare short name (host-dependent: NOT our error)", "fedora", false},
		{"empty (scratch box)", "", false},
		{"@github namespace ref (impossible as an image name)", "@github.com/opencharly/distro-cachyos:v2026.281.1001", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &spec.Config{Box: boxMapOf(map[string]spec.BoxConfig{"b": {Base: tc.base}})}
			errs := &spec.ValidationError{}
			validateBoxBaseFrom(cfg, spec.ResolveOpts{}, errs)
			if tc.reject && !errs.HasErrors() {
				t.Errorf("validateBoxBaseFrom accepted base: %q, which cannot be an image name", tc.base)
			}
			if !tc.reject && errs.HasErrors() {
				t.Errorf("validateBoxBaseFrom rejected base: %q: %v", tc.base, errs.Error())
			}
		})
	}
}
