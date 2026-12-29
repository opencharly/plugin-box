package box

import (
	"fmt"

	"github.com/opencharly/spec/spec"
)

// buildGrammar is `charly box build`: core derives what goes into the box and has the plugin of its kind make the
// artifact (D-ROLE-7, D-FORM-2); the command names the box and prints what was made.
type buildGrammar struct {
	Box  string `arg:"" help:"The box to build, by its name in the project"`
	Form string `enum:"image,disk" default:"image" help:"What to build: an image, or a disk for a virtual machine"`
	output
}

func (g *buildGrammar) Run(c *call) error {
	if c.exec == nil {
		return fmt.Errorf("box build: core, which builds the box, cannot be reached: %w", c.hostErr)
	}
	made, err := c.exec.Build(c.ctx, "kind:candy", spec.BuildRequest{Identity: spec.Ref(g.Box), Form: g.Form})
	if err != nil {
		return fmt.Errorf("box build: %w", err)
	}
	return g.print(c, made, func() error {
		_, err := fmt.Fprintf(c.Stdout, "%s  %s  %s\n", g.Box, made.Artifact.Form, made.Artifact.Digest)
		return err
	})
}
