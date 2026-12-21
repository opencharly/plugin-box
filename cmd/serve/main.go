// Command serve is the plugin as a process of its own: it serves the plugin's rows of the Charly
// service on the descriptor core inherits to it (D-PROTO-2), and runs one box command when it is
// started by hand.
package main

import (
	box "github.com/opencharly/plugin-box"
	"github.com/opencharly/sdk"
)

func main() { sdk.Main(box.NewServer(), box.CLIMain) }
