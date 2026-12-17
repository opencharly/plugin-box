// Package box is the charly plugin that owns the `charly box <word>` command group's subcommands
// (DESIGN §22, D-PLUG-1). It serves each box word as a `subcommand:<word>:box` capability nested
// under core's `box` command group (D-ROLE-6), on the released method-table CharlyServer: sdk.Meta
// answers describe and Run answers the one `run` streaming row (DESIGN §4.2, D-PROTO-10).
package box

import (
	"context"
	"embed"
	"fmt"
	"os"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// boxCommandWords is the set of command words this plugin serves, all nested under `box`.
var boxCommandWords = []string{"generate", "validate", "new", "pull", "build", "inspect", "list", "labels", "load", "merge", "reconcile", "feature"}

// boxListSubcommands is the `charly box list <sub>` catalog (DESIGN §22), declared on the `list`
// capability so the host builds the nested grammar and the CLI model's box.list leaves.
var boxListSubcommands = []sdk.CLISubcommand{
	{Name: "boxes", Help: "List enabled boxes"},
	{Name: "candies", Help: "List every scanned candy"},
	{Name: "targets", Help: "List build targets in dependency order"},
	{Name: "services", Help: "List candies that trigger an init system"},
	{Name: "routes", Help: "List candies that declare a route"},
	{Name: "volumes", Help: "List candies' declared volumes"},
	{Name: "aliases", Help: "List candies' declared aliases"},
	{Name: "tags", Help: "List an image's tags in local podman storage"},
}

// NewMeta returns the shared describe half of this plugin's CharlyServer: its twelve nested
// `subcommand:<word>:box` capabilities and the plugin's CUE schema.
func NewMeta() *sdk.Meta {
	caps := make([]sdk.ProvidedCapability, 0, len(boxCommandWords))
	for _, w := range boxCommandWords {
		pc := sdk.ProvidedCapability{Class: "subcommand", Word: w, CommandParent: "box"}
		if w == "list" {
			pc.Subcommands = boxListSubcommands
		}
		caps = append(caps, pc)
	}
	return sdk.NewMeta(caps, schemaFS)
}

// server serves the rows of the `subcommand` role this plugin provides: sdk.Meta answers
// `describe`, and Run serves the `run` row.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the one constructor the per-plugin cmd/serve passes to
// sdk.Main and a shared charly-lib registry names for this plugin.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// CLIMain is the command-mode entry point when the binary is executed directly (not in go-plugin
// serve mode): it runs one box command from argv with no host service attached.
func CLIMain(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: charly box <command> [args...]")
		return 1
	}
	if err := dispatchBoxCommand(&hostClient{ctx: context.Background()}, args[0], args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
