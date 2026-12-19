// plugin-box's OWN self-contained CUE schema — the SINGLE SOURCE for this plugin's
// served declaration surface (there is no schema-less plugin: every plugin ships a
// non-empty schema over Describe).
//
// SELF-CONTAINED and PACKAGE-LESS: it references no base def and carries no package
// clause, so it compiles STANDALONE — the property the SDK's serve-side compile needs
// and the property that lets the host splice `base ++ plugin` at the load gate
// (registerPluginUnitSchema); a self-contained schema that will not splice is a LOUD
// load failure.
//
// NO GO CONSUMER: the plugin declares no typed `plugin_input` (its authored input is
// its pass-through CLI grammar), so this schema generates NO `params` package and has
// NO `cue exp gengotypes` artifact — it is the SERVED documentation/config surface,
// not a code-generation source.
//
// It DOCUMENTS the `subcommand:box` surface: the one word `box` and the subcommands of its grammar
// (DESIGN §22).
#BoxPlugin: {
	// The one word this plugin serves (D-PLUG-1), declared as `subcommand:box`.
	word: "box"

	// The subcommands of the `box` grammar. A command's args are pass-through CLI tokens (there is
	// no typed plugin_input); the first token names the subcommand.
	commands: ["build", "validate", "new", "pull", "push", "inspect", "list", "load", "merge", "reconcile", "set", "add-candy", "rm-candy", "write", "cat", "labels"]

	// What the plugin does, in one line (the public-docs surface).
	contract: string & !=""
}
