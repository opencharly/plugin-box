// Package box is the `charly box` command (D-PLUG-1): one word, with its subcommands as the first
// argument of the call.
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3). So a command writes to its call and works in the directory the call names,
// never in the process's own (D-PROTO-10, D-PROTO-16).
package box

import (
	"context"
	"fmt"
	"os"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// module is the Go module that serves the plugin.
const module = "github.com/opencharly/plugin-box/candy/plugin-box"

// NewMeta is the plugin's `describe` answer: its module and the method of its one key (D-PROTO-5).
func NewMeta() *sdk.Meta {
	d := spec.DescribeOutput{Module: module}
	d.Method.Subcommand = map[string][]spec.Word{"box": {"run"}}
	return sdk.NewMeta(d)
}

// server answers `describe` through sdk.Meta and `run` through sdk.ServeCommand. Every other method
// of the table is refused.
type server struct{ *sdk.Meta }

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Run answers the `run` row.
func (server) Run(stream pb.Charly_RunServer) error {
	return sdk.ServeCommand(stream, "box", func(ctx context.Context, cmd sdk.Command) error {
		// The executor is the call's own, or the process's one client of core over the descriptor it
		// inherited (D-PROTO-2). Every call shares that connection, so none closes it. Without a core,
		// the command that needs it says why.
		exec, err := sdk.ExecutorForInvoke(ctx, "")
		return dispatch(&call{Command: cmd, ctx: ctx, exec: exec, hostErr: err})
	})
}

// CLIMain refuses: charly runs the command, and tells it where it was typed.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-box: run it as `charly box` (asked with %q)\n", args)
	return 2
}
