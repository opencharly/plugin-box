// Package box is the charly plugin that owns the `charly box` command (DESIGN §22, D-PLUG-1). It
// serves the one word `box` as a `subcommand:box` capability on the released method-table
// CharlyServer: sdk.Meta answers describe and Run answers the one `run` streaming row (DESIGN §4.2,
// D-PROTO-10); the first argument of the run input names the box subcommand.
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

// NewMeta returns the shared describe half of this plugin's CharlyServer: the one `subcommand:box`
// capability (DESIGN D-PLUG-1: a plugin serves exactly one word; §22's `box` words are that word's
// grammar) and the plugin's CUE schema.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta([]sdk.ProvidedCapability{{Class: "subcommand", Word: "box"}}, schemaFS)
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
