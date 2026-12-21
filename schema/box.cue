// The CUE module of plugin-box: what the one word `box` takes (D-PLUG-1). A command's arguments are
// passed through as command-line tokens, so the module declares no typed input and no Go types are
// generated from it.
#BoxPlugin: {
	// The one word this plugin serves (D-PLUG-1), declared as `subcommand:box`.
	word: "box"

	// The subcommands of the `box` grammar. A command's args are pass-through CLI tokens (there is
	// no typed plugin_input); the first token names the subcommand.
	commands: ["build", "validate", "new", "pull", "push", "inspect", "list", "load", "merge", "reconcile", "set", "add-candy", "rm-candy", "write", "cat"]

	// What the plugin does, in one line (the public-docs surface).
	contract: string & !=""
}
