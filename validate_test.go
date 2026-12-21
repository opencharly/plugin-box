package box

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/spec"

	pb "github.com/opencharly/spec/proto"
	"google.golang.org/grpc"
)

func closureReport() spec.ClosureOutput {
	return spec.ClosureOutput{Plugin: []spec.ClosurePlugin{
		{Word: "secrets", Repo: "github.com/opencharly/plugin-secrets", Rev: "3f1c0a9d2b4e6f8091a2b3c4d5e6f708192a3b4c", Tag: []spec.RepositoryTag{"main", "v2026.342.1731"}, Via: [][]spec.Name{{}}, Provide: []spec.Key{"subcommand:secrets"}, Used: true, Run: "binary"},
		{Word: "oci", Repo: "github.com/opencharly/plugin-oci", Override: "/work/plugin-oci", Via: [][]spec.Name{{"secrets"}}, Provide: []spec.Key{"api:oci"}, Used: true, Run: "in_process"},
	}}
}

// TestPrintClosureTree proves the report names every plugin with its source, run mode and use,
// its provided keys and each declaring path, and that an override replaces the rev.
func TestPrintClosureTree(t *testing.T) {
	var out bytes.Buffer
	if err := printClosure(&out, closureReport()); err != nil {
		t.Fatalf("printClosure: %v", err)
	}
	want := []string{
		"secrets  github.com/opencharly/plugin-secrets@3f1c0a9d2b4e6f8091a2b3c4d5e6f708192a3b4c (main, v2026.342.1731)  run=binary  used=true",
		"  provides: subcommand:secrets",
		"  via: the project\n",
		"oci  github.com/opencharly/plugin-oci (override /work/plugin-oci)  run=in_process  used=true",
		"  via: the project > secrets",
	}
	for _, w := range want {
		if !strings.Contains(out.String(), w) {
			t.Errorf("closure report lacks %q:\n%s", w, out.String())
		}
	}
}

// TestPrintClosureEmpty proves a project with no plugin prints an explicit empty report.
func TestPrintClosureEmpty(t *testing.T) {
	var out bytes.Buffer
	if err := printClosure(&out, spec.ClosureOutput{Plugin: []spec.ClosurePlugin{}}); err != nil {
		t.Fatalf("printClosure: %v", err)
	}
	if got := strings.TrimSpace(out.String()); got != "plugin closure: no plugins" {
		t.Fatalf("empty closure printed %q", got)
	}
}

// TestPrintClosureUnusedDeclaredPluginIsAnError proves a plugin the project's own `plugin:` list
// declares and nothing uses fails the command (D-PLUG-6), while an unused plugin another plugin
// brought in does not.
func TestPrintClosureUnusedDeclaredPluginIsAnError(t *testing.T) {
	report := closureReport()
	report.Plugin[0].Used = false
	var out bytes.Buffer
	err := printClosure(&out, report)
	if err == nil || !strings.Contains(err.Error(), "secrets") {
		t.Fatalf("an unused project-declared plugin must fail naming it; got %v", err)
	}
	if !strings.Contains(out.String(), "used=false") {
		t.Fatalf("the report must print before the error:\n%s", out.String())
	}

	report = closureReport()
	report.Plugin[1].Used = false
	if err := printClosure(&bytes.Buffer{}, report); err != nil {
		t.Fatalf("an unused plugin brought in by another plugin must not fail: %v", err)
	}
}

// TestValidateRefusesWithoutAHostService proves validate fails loudly, naming the closure method,
// when no host service is attached.
func TestValidateRefusesWithoutAHostService(t *testing.T) {
	err := dispatchBoxCommand(&hostClient{ctx: context.Background()}, "validate", nil)
	if err == nil || !strings.Contains(err.Error(), "closure") {
		t.Fatalf("validate without a host service must fail naming the closure method; got %v", err)
	}
}

// closureHost is a host that answers only the closure row.
type closureHost struct {
	pb.CharlyClient
	reply []byte
}

func (h closureHost) Closure(_ context.Context, _ *pb.ClosureInput, _ ...grpc.CallOption) (*pb.ClosureOutput, error) {
	return &pb.ClosureOutput{Closure: h.reply}, nil
}

// TestValidateReadsTheHostClosureRow proves validate reads the report through the released
// executor, and that a reply with no plugin list is an error rather than an empty closure.
func TestValidateReadsTheHostClosureRow(t *testing.T) {
	header, err := json.Marshal(spec.CallHeader{})
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}
	ctx := sdk.ContextWithCallHeader(context.Background(), header)

	body, err := json.Marshal(closureReport())
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	hc := &hostClient{ctx: ctx, exec: sdk.NewInProcExecutor(closureHost{reply: body}, "")}
	if err := dispatchBoxCommand(hc, "validate", nil); err != nil {
		t.Fatalf("validate over a closure host: %v", err)
	}

	hc = &hostClient{ctx: ctx, exec: sdk.NewInProcExecutor(closureHost{reply: []byte(`{}`)}, "")}
	if err := dispatchBoxCommand(hc, "validate", nil); err == nil {
		t.Fatal("a closure reply without a plugin list must fail, not print an empty closure")
	}
}

// headerCheckingHost is a host that answers the closure row and records the call header the
// relay sent with it.
type headerCheckingHost struct {
	pb.CharlyClient
	reply  []byte
	header []byte
}

func (h *headerCheckingHost) Closure(_ context.Context, in *pb.ClosureInput, _ ...grpc.CallOption) (*pb.ClosureOutput, error) {
	h.header = in.GetHeaderJson()
	return &pb.ClosureOutput{Closure: h.reply}, nil
}

// closureStream is a run stream whose context carries a host executor, as the in-process
// placement provides it.
type closureStream struct {
	fakeRunStream
	ctx context.Context
}

func (s *closureStream) Context() context.Context { return s.ctx }

// TestRunRowRelaysTheServedHeaderToTheClosureRequest enters through the run row and proves the
// core-issued call header reaches the closure request: the relay carries the served call's id and
// project under the key `host:closure`, and a call without the header is refused by the run row.
func TestRunRowRelaysTheServedHeaderToTheClosureRequest(t *testing.T) {
	body, err := json.Marshal(closureReport())
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	host := &headerCheckingHost{reply: body}
	ctx := sdk.ContextWithExecutor(context.Background(), sdk.NewInProcExecutor(host, ""))

	served := map[string]any{"call_id": "0123456789abcdef0123456789abcdef", "key": "subcommand:box", "project": "sha256:" + strings.Repeat("0", 64)}
	header, _ := json.Marshal(served)
	input, _ := json.Marshal(map[string]any{"config": map[string]any{"args": []string{"validate"}}})
	stream := &closureStream{fakeRunStream: fakeRunStream{frames: []*pb.TerminalFrame{{InputJson: input, HeaderJson: header}}}, ctx: ctx}
	if err := (server{NewMeta()}).Run(stream); err != nil {
		t.Fatalf("Run: %v", err)
	}

	var sent struct {
		CallID  string `json:"call_id"`
		Key     string `json:"key"`
		Project string `json:"project"`
	}
	if err := json.Unmarshal(host.header, &sent); err != nil {
		t.Fatalf("the closure request carried no decodable header %q: %v", host.header, err)
	}
	if sent.CallID != served["call_id"] || sent.Project != served["project"] || sent.Key != "host:closure" {
		t.Fatalf("closure request header = %+v, want the served call id and project under key host:closure", sent)
	}

	wrong, _ := json.Marshal(map[string]any{"call_id": served["call_id"], "key": "subcommand:other"})
	bad := &closureStream{fakeRunStream: fakeRunStream{frames: []*pb.TerminalFrame{{InputJson: input, HeaderJson: wrong}}}, ctx: ctx}
	if err := (server{NewMeta()}).Run(bad); err == nil {
		t.Fatal("a run with the wrong header key must be refused")
	}
	none := &closureStream{fakeRunStream: fakeRunStream{frames: []*pb.TerminalFrame{{InputJson: input}}}, ctx: ctx}
	if err := (server{NewMeta()}).Run(none); err == nil {
		t.Fatal("a run with no header must be refused")
	}
}
