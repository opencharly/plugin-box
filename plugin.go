// Package box is the charly plugin that owns the `charly box` command (D-PLUG-1). It serves the one
// word `box` as `subcommand:box`: sdk.Meta answers describe and Run answers the one `run` streaming row
// (D-PROTO-10); the first argument of the run input names the box subcommand.
package box

import (
	"context"
	"fmt"
	"os"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// NewMeta is what the plugin says about itself: its module and the method of its one key (D-PROTO-5,
// D-PLUG-1).
func NewMeta() *sdk.Meta {
	d := spec.DescribeOutput{Module: "github.com/opencharly/plugin-box"}
	d.Method.Subcommand = map[string][]spec.Word{"box": {"run"}}
	return sdk.NewMeta(d)
}

// server serves the rows of the `subcommand` role this plugin provides: sdk.Meta answers
// `describe`, and Run serves the `run` row.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the one constructor the per-plugin cmd/serve passes to
// sdk.Main and a shared charly-lib registry names for this plugin.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// CLIMain is the command-mode entry point when the binary is executed directly (not in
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
