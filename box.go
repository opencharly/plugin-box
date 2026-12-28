package box

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/alecthomas/kong"

	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/spec"
)

// call is one call of the command: its arguments, its output, where it was typed, and core.
type call struct {
	sdk.Command
	ctx  context.Context
	exec *sdk.Executor
	// hostErr is why exec is nil: the error of reaching core.
	hostErr error
}

// project is the root of the project the call belongs to (D-PROTO-16).
func (c *call) project() (string, error) {
	if c.RepoRoot == "" {
		return "", fmt.Errorf("no project in %s: go to one, or name it with -C <directory>", c.Directory)
	}
	return c.RepoRoot, nil
}

// grammar is the whole command. Each subcommand is one field, and the type of the field runs it.
type grammar struct {
	Build     buildGrammar     `cmd:"" help:"Build a box and print its digest"`
	New       newGrammar       `cmd:"" help:"Write the files of a new project, candy or box"`
	Reconcile reconcileGrammar `cmd:"" help:"Move the project's repository references to the newest releases"`
	Validate  validateGrammar  `cmd:"" help:"Check the project and print the plugins it uses"`
}

// dispatch parses the arguments of the call and runs the subcommand they name.
func dispatch(c *call) error {
	err := sdk.RunInProcCLI("box", &grammar{}, c.Args, kong.Bind(c), kong.Writers(c.Stdout, c.Stderr))
	var parse *kong.ParseError
	if errors.As(err, &parse) && parse.Context.Selected() == nil {
		served := make([]string, len(parse.Context.Model.Children))
		for i, sub := range parse.Context.Model.Children {
			served[i] = sub.Name
		}
		return fmt.Errorf("box: %w; this version of plugin-box serves: %s", err, strings.Join(served, ", "))
	}
	return err
}

// output is the option every subcommand has: how it prints its result (D-CLI-4).
type output struct {
	Format string `enum:"text,json" default:"text" help:"How to print the result: text or json"`
}

// print writes the result: value as JSON, or what text writes.
func (o output) print(c *call, value any, text func() error) error {
	if o.Format == "json" {
		return json.NewEncoder(c.Stdout).Encode(value)
	}
	return text()
}

// newGrammar is `charly box new`. Each subcommand writes authored files with the scaffolders of sdk
// (D-CLI-2) and asks core for nothing.
type newGrammar struct {
	Project newProjectGrammar `cmd:"" help:"Start a project: its charly.yml, box/ and candy/"`
	Candy   newCandyGrammar   `cmd:"" help:"Add a candy to the project, in candy/<name>/charly.yml"`
	Box     newBoxGrammar     `cmd:"" help:"Add a box to the project, in box/<name>/charly.yml"`
}

// created reports the document a subcommand wrote, as `#BoxCreated` in JSON, and next as text.
func (o output) created(c *call, document, next string) error {
	return o.print(c, map[string]string{"created": document}, func() error {
		_, err := fmt.Fprintf(c.Stdout, "Created %s\n%s", document, next)
		return err
	})
}

type newProjectGrammar struct {
	Dir string `arg:"" help:"The directory of the project; made when it is missing"`
	output
}

func (g *newProjectGrammar) Run(c *call) error {
	dir := g.Dir
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(c.Directory, dir)
	}
	if err := kit.ScaffoldProject(dir); err != nil {
		return err
	}
	return g.created(c, filepath.Join(dir, spec.UnifiedFileName), fmt.Sprintf(`Next, name your repository in it (repo:), then:
  charly -C %[1]s box new candy my-candy
  charly -C %[1]s box validate
`, dir))
}

type newCandyGrammar struct {
	Name string `arg:"" help:"The candy's name"`
	output
}

func (g *newCandyGrammar) Run(c *call) error {
	root, err := c.project()
	if err != nil {
		return err
	}
	if err := kit.ScaffoldCandy(root, g.Name); err != nil {
		return err
	}
	return g.created(c, filepath.Join(root, kit.DefaultCandyDir, g.Name, spec.UnifiedFileName), "")
}

type newBoxGrammar struct {
	Name  string   `arg:"" help:"The box's name"`
	Base  string   `required:"" help:"The source the box starts from (from:), such as arch.arch-image"`
	Candy []string `sep:"," help:"The candies the box requires (require:), separated by commas"`
	output
}

func (g *newBoxGrammar) Run(c *call) error {
	root, err := c.project()
	if err != nil {
		return err
	}
	if err := kit.AddBox(root, g.Name, g.Base, g.Candy); err != nil {
		return err
	}
	return g.created(c, filepath.Join(root, kit.DefaultBoxDir, g.Name, spec.UnifiedFileName), "")
}
