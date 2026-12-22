// Command serve runs the plugin as a process of its own, on the descriptors core hands it (D-PROTO-2).
package main

import (
	box "github.com/opencharly/plugin-box/candy/plugin-box"
	"github.com/opencharly/sdk"
)

func main() { sdk.Main(box.NewServer(), box.CLIMain) }
