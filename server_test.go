package box

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// core is the host the plugin asks for the closure, whose request header it keeps, and for the stores.
type core struct {
	pb.UnimplementedCharlyServer
	stores *stores
	reply  string
	header chan spec.CallHeader
	built  *[]string // the requests for an artifact
}

// madeBy is the digest of what the core of the tests makes.
var madeBy = "sha256:" + strings.Repeat("b", 64)

func (c core) Build(_ context.Context, in *pb.BuildInput) (*pb.BuildOutput, error) {
	var asked spec.BuildRequest
	var h spec.CallHeader
	if err := errors.Join(json.Unmarshal(in.GetBuild(), &asked), json.Unmarshal(in.GetHeaderJson(), &h)); err != nil {
		return nil, err
	}
	if asked.Identity == "tool" {
		return nil, callerror.Errorf("unmet", "tool has no `from:`, so it is no box")
	}
	*c.built = append(*c.built, string(h.Key)+" "+string(in.GetBuild()))
	return &pb.BuildOutput{Build: fmt.Appendf(nil, `{"artifact":{"form":%q,"digest":%q}}`, asked.Form, madeBy)}, nil
}

func (c core) Get(_ context.Context, in *pb.GetInput) (*pb.GetOutput, error) { return c.stores.get(in) }

func (c core) Closure(_ context.Context, in *pb.ClosureInput) (*pb.ClosureOutput, error) {
	var h spec.CallHeader
	if err := json.Unmarshal(in.GetHeaderJson(), &h); err != nil {
		return nil, err
	}
	c.header <- h
	return &pb.ClosureOutput{Closure: []byte(c.reply)}, nil
}

const someRev = "3f1c0a9d2b4e6f8091a2b3c4d5e6f708192a3b4c"

const callID = "0123456789abcdef0123456789abcdef"

// result is what a caller of the row sees.
type result struct {
	stdout, stderr string
	exit           int
}

// typed runs `charly box <args>` in a plugin process, typed in directory, in the project root names.
func typed(t *testing.T, plugin pb.CharlyClient, directory, root string, args ...string) result {
	t.Helper()
	r, err := run(t, plugin, "subcommand:box", directory, root, args)
	if err != nil {
		t.Fatalf("box %q: %v", args, err)
	}
	return r
}

func run(t *testing.T, plugin pb.CharlyClient, key, directory, root string, args []string) (result, error) {
	t.Helper()
	stream, err := plugin.Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	input, err := json.Marshal(spec.RunInput{Config: spec.Opaque{"args": args}, Directory: spec.Directory(directory), Repo_root: spec.Directory(root)})
	if err != nil {
		t.Fatal(err)
	}
	header := fmt.Appendf(nil, `{"call_id":%q,"key":%q,"project":"sha256:%s","deadline":"60s"}`, callID, key, strings.Repeat("a", 64))
	if err := stream.Send(&pb.TerminalFrame{CallId: callID, HeaderJson: header, InputJson: input}); err != nil {
		t.Fatal(err)
	}
	if err := stream.CloseSend(); err != nil {
		t.Fatal(err)
	}
	r := result{exit: -1}
	for {
		frame, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return r, nil
		}
		if err != nil {
			return r, err
		}
		var m struct {
			Chunk struct {
				Stream string `json:"stream"`
				Data   []byte `json:"data"`
			} `json:"chunk"`
			Exit *struct {
				ExitStatus int `json:"exit_status"`
			} `json:"exit"`
		}
		if err := json.Unmarshal(frame.GetStreamJson(), &m); err != nil {
			t.Fatal(err)
		}
		switch {
		case m.Exit != nil:
			r.exit = m.Exit.ExitStatus
		case m.Chunk.Stream == "stdout":
			r.stdout += string(m.Chunk.Data)
		case m.Chunk.Stream == "stderr":
			r.stderr += string(m.Chunk.Data)
		}
	}
}

func exists(t *testing.T, path ...string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(path...)); err != nil {
		t.Error(err)
	}
}

func TestDescribeNamesTheOneCommand(t *testing.T) {
	d, err := plugintest.Start(t, "./cmd/serve", nil).Describe(t.Context(), &pb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(d.GetDescribe()), `{"module":"`+module+`","method":{"subcommand":{"box":["run"]}}}`; got != want {
		t.Errorf("describe answered %s, want %s", got, want)
	}
}

// The plugin's process runs in this package's directory. Every file goes to the project of the call.
func TestNewWritesIntoTheProjectOfTheCall(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	parent := t.TempDir()
	shop := filepath.Join(parent, "shop")

	if r := typed(t, plugin, parent, "", "new", "project", "shop"); r.exit != 0 || !strings.HasPrefix(r.stdout, "Created "+shop+"/charly.yml\n") {
		t.Fatalf("new project: %+v", r)
	}
	exists(t, shop, "charly.yml")

	below := filepath.Join(shop, "candy")
	if r := typed(t, plugin, below, shop, "new", "candy", "my-candy"); r.exit != 0 || r.stdout != "Created "+shop+"/candy/my-candy/charly.yml\n" {
		t.Errorf("new candy: %+v", r)
	}
	exists(t, shop, "candy", "my-candy", "charly.yml")

	if r := typed(t, plugin, below, shop, "new", "box", "my-box", "--base", "arch-image", "--candy", "a,b"); r.exit != 0 || r.stdout != "Created "+shop+"/box/my-box/charly.yml\n" {
		t.Errorf("new box: %+v", r)
	}
	doc, err := os.ReadFile(filepath.Join(shop, "box", "my-box", "charly.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"my-box:", "from: arch-image", "- a", "- b"} {
		if !strings.Contains(string(doc), line) {
			t.Errorf("the box lacks %q:\n%s", line, doc)
		}
	}
}

func TestACommandThatNeedsAProjectSaysWhereItLooked(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	dir := t.TempDir()
	for _, args := range [][]string{{"new", "candy", "x"}, {"new", "box", "x", "--base", "y"}, {"reconcile"}} {
		if r := typed(t, plugin, dir, "", args...); r.exit != 1 || !strings.Contains(r.stderr, "no project in "+dir) {
			t.Errorf("box %q: %+v", args, r)
		}
	}
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Errorf("the directory holds %v, %v; want nothing", left, err)
	}
}

// Every subcommand prints its result as JSON (D-CLI-4), in the shape its schema has.
func TestEachSubcommandPrintsJSON(t *testing.T) {
	closure := `{"plugin":[{"word":"http","repo":"github.com/opencharly/plugin-http","rev":"` + someRev + `","via":[["http"]],"provide":["verb:http"],"used":false,"run":"binary"}]}`
	plugin := plugintest.Start(t, "./cmd/serve", core{header: make(chan spec.CallHeader, 1), reply: closure, built: &[]string{},
		stores: &stores{document: `[{"file":"charly.yml","node":[],"reference":[]}]`}})
	shop := filepath.Join(t.TempDir(), "shop")
	for _, tc := range []struct {
		args []string
		want string
		exit int
	}{
		{[]string{"new", "project", shop}, `{"created":"` + shop + `/charly.yml"}`, 0},
		{[]string{"new", "candy", "my-candy"}, `{"created":"` + shop + `/candy/my-candy/charly.yml"}`, 0},
		{[]string{"new", "box", "my-box", "--base", "arch-image"}, `{"created":"` + shop + `/box/my-box/charly.yml"}`, 0},
		{[]string{"build", "my-box"}, `{"artifact":{"form":"image","digest":"` + madeBy + `"}}`, 0},
		{[]string{"reconcile"}, `{"move":[]}`, 0},
		{[]string{"validate"}, closure, 1},
	} {
		r := typed(t, plugin, t.TempDir(), shop, append(tc.args, "--format", "json")...)
		var got, want any
		if err := json.Unmarshal([]byte(r.stdout), &got); err != nil {
			t.Fatalf("box %q printed %q: %v", tc.args, r.stdout, err)
		}
		if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
			t.Fatal(err)
		}
		if r.exit != tc.exit || !reflect.DeepEqual(got, want) {
			t.Errorf("box %q: %+v, want exit status %d and %s", tc.args, r, tc.exit, tc.want)
		}
	}
}

// TestBuildHasCoreMakeTheArtifact: the command names the box and the form, and prints the digest of what was made.
func TestBuildHasCoreMakeTheArtifact(t *testing.T) {
	built, dir := []string{}, t.TempDir()
	plugin := plugintest.Start(t, "./cmd/serve", core{built: &built})
	for _, form := range []string{"image", "disk"} {
		args := []string{"build", "arch.workstation"}
		if form != "image" {
			args = append(args, "--form", form)
		}
		if r := typed(t, plugin, dir, dir, args...); r.exit != 0 || r.stdout != "arch.workstation  "+form+"  "+madeBy+"\n" {
			t.Errorf("box %q: %+v", args, r)
		}
	}
	want := []string{`kind:candy {"identity":"arch.workstation","form":"image"}`, `kind:candy {"identity":"arch.workstation","form":"disk"}`}
	if !slices.Equal(built, want) {
		t.Errorf("core was asked for %q, want %q", built, want)
	}
	if r := typed(t, plugin, dir, dir, "build", "tool"); r.exit != 1 || r.stdout != "" || !strings.Contains(r.stderr, "tool has no `from:`, so it is no box") {
		t.Errorf("core refused, and build answered %+v", r)
	}
	if r := typed(t, plugintest.Start(t, "./cmd/serve", nil), dir, dir, "build", "web"); r.exit != 1 || r.stderr == "" {
		t.Errorf("without a core that builds: %+v", r)
	}
}

func TestValidatePrintsTheClosureCoreComputes(t *testing.T) {
	host := core{header: make(chan spec.CallHeader, 1), reply: `{"plugin":[{"word":"http","repo":"github.com/opencharly/plugin-http","rev":"` + someRev + `","via":[["http"]],"provide":["verb:http"],"used":true,"run":"binary"}]}`}
	dir := t.TempDir()
	r := typed(t, plugintest.Start(t, "./cmd/serve", host), dir, dir, "validate")
	if want := "http  github.com/opencharly/plugin-http@" + someRev + "  run=binary  used=true\n  provides: verb:http\n  via: the project > http\n"; r.exit != 0 || r.stdout != want {
		t.Errorf("got %+v, want stdout %q", r, want)
	}
	if h := <-host.header; h.CallID != callID || h.Key != "host:closure" {
		t.Errorf("core was asked by call %q for %q, want this call and host:closure", h.CallID, h.Key)
	}

	host.reply = `{}`
	if r := typed(t, plugintest.Start(t, "./cmd/serve", host), dir, dir, "validate"); r.exit != 1 {
		t.Errorf("a reply without a plugin list: %+v", r)
	}
	if r := typed(t, plugintest.Start(t, "./cmd/serve", nil), dir, dir, "validate"); r.exit != 1 || r.stderr == "" {
		t.Errorf("core refused, and validate answered %+v", r)
	}
}

func TestWhatTheCommandRefuses(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	dir := t.TempDir()
	for want, args := range map[string][]string{
		"serves: build, new, reconcile, validate":               nil,
		"unexpected argument merge; this version of plugin-box": {"merge", "my-box"},
		`must be one of "image","disk"`:                         {"build", "my-box", "--form", "tar"},
		`expected "<box>"`:                                      {"build"},
		"unknown flag":                                          {"validate", "--include-disabled"},
		`must be one of "text","json"`:                          {"validate", "--format", "yaml"},
	} {
		if r := typed(t, plugin, dir, dir, args...); r.exit != 1 || !strings.Contains(r.stderr, want) {
			t.Errorf("box %q: %+v, want %q", args, r, want)
		}
	}
	if _, err := run(t, plugin, "subcommand:other", dir, dir, []string{"validate"}); status.Code(err) != codes.InvalidArgument {
		t.Errorf("a call for another command: %v", err)
	}
}

// Help is output of the call, for each subcommand, and nothing runs.
func TestHelpGoesToTheCall(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	for _, args := range [][]string{{"build"}, {"new"}, {"new", "box"}, {"reconcile"}, {"validate"}} {
		if r := typed(t, plugin, t.TempDir(), "", append(args, "--help")...); r.exit != 0 || !strings.Contains(r.stdout, "Usage: box "+args[0]) {
			t.Errorf("box %q --help: %+v", args, r)
		}
	}
}
