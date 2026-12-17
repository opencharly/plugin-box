package box

import "fmt"

// validateGrammar is the `charly box validate [--include-disabled]` CLI surface.
type validateGrammar struct {
	IncludeDisabled bool `name:"include-disabled" help:"Include boxes with enabled: false in validation (does not modify charly.yml)"`
}

// dispatchValidate runs `charly box validate`. DESIGN D-PLUG-6 makes the command the plugin
// closure report (every plugin, its release, declaration path, words, used/unused, how it runs;
// plus the D-REF-9 override and unbound use: entries), owned by core, but the closed host service
// (§4.6) has no row that carries the closure tree yet; the open DESIGN amendment is tracked on
// opencharly/opencharly#2133. Until that row is signed and served, refuse loudly instead of
// fabricating a tree.
func dispatchValidate(_ *hostClient, args []string) error {
	var g validateGrammar
	if done, err := parseLeaf("validate", &g, args); err != nil || done {
		return err
	}
	return fmt.Errorf("box validate: the D-PLUG-6 plugin-closure report needs the closure host row (DESIGN §4.6, opencharly/opencharly#2133), which is not implemented yet")
}
