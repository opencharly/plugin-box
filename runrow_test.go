package box

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencharly/sdk/kit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/transport"
	"google.golang.org/grpc"
)

type fakeRunStream struct {
	grpc.ServerStream
	frames []*pb.TerminalFrame
	sent   []*pb.TerminalFrame
}

func (f *fakeRunStream) Recv() (*pb.TerminalFrame, error) {
	if len(f.frames) == 0 {
		return nil, io.EOF
	}
	fr := f.frames[0]
	f.frames = f.frames[1:]
	return fr, nil
}
func (f *fakeRunStream) Send(fr *pb.TerminalFrame) error { f.sent = append(f.sent, fr); return nil }
func (f *fakeRunStream) Context() context.Context        { return context.Background() }

// TestRunRowDispatchesByHeaderKeyAndStreamsExit drives the run row with `validate` as the
// first argument: the argument selects the word, the refusal reaches stderr, and the exit frame carries status 1.
func TestRunRowDispatchesByHeaderKeyAndStreamsExit(t *testing.T) {
	header, _ := json.Marshal(map[string]any{"call_id": "0123456789abcdef0123456789abcdef", "key": "subcommand:box", "project": "sha256:" + strings.Repeat("0", 64), "deadline": "60s", "grace": "10s"})
	input, _ := json.Marshal(map[string]any{"config": map[string]any{"args": []string{"validate"}}})
	stream := &fakeRunStream{frames: []*pb.TerminalFrame{{InputJson: input, HeaderJson: header}}}
	if err := (server{NewMeta()}).Run(stream); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(stream.sent) == 0 {
		t.Fatal("Run sent no frames")
	}
	var sawStderr bool
	for _, fr := range stream.sent {
		var arm struct {
			Chunk *struct {
				Stream string `json:"stream"`
				Data   string `json:"data"`
			} `json:"chunk"`
		}
		if json.Unmarshal(fr.GetStreamJson(), &arm) == nil && arm.Chunk != nil && arm.Chunk.Stream == "stderr" && arm.Chunk.Data != "" {
			sawStderr = true
		}
	}
	if !sawStderr {
		t.Fatalf("Run sent no stderr chunk for box validate: %+v", stream.sent)
	}
	var exit struct {
		Exit *struct {
			ExitStatus int `json:"exit_status"`
		} `json:"exit"`
	}
	last := stream.sent[len(stream.sent)-1]
	if err := json.Unmarshal(last.GetStreamJson(), &exit); err != nil || exit.Exit == nil || exit.Exit.ExitStatus != 1 {
		t.Fatalf("last frame = %s, want exit_status 1", last.GetStreamJson())
	}
}

// TestRunRowValidateNamesWhyTheHostIsUnavailable proves the run row keeps the reason the host
// client could not be reached and `validate` reports it: with no executor on the call context and no
// descriptor in CHARLY_HOST_SOCKET, the refusal names the closure method and the variable, so a
// missing host is a stated cause and not a silent one.
func TestRunRowValidateNamesWhyTheHostIsUnavailable(t *testing.T) {
	t.Setenv(transport.HostSocketEnv, "")
	header, _ := json.Marshal(map[string]any{"call_id": "0123456789abcdef0123456789abcdef", "key": "subcommand:box", "project": "sha256:" + strings.Repeat("0", 64), "deadline": "60s", "grace": "10s"})
	input, _ := json.Marshal(map[string]any{"config": map[string]any{"args": []string{"validate"}}})
	stream := &fakeRunStream{frames: []*pb.TerminalFrame{{InputJson: input, HeaderJson: header}}}
	if err := (server{NewMeta()}).Run(stream); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var stderr strings.Builder
	for _, fr := range stream.sent {
		var arm struct {
			Chunk *struct {
				Stream string `json:"stream"`
				Data   string `json:"data"`
			} `json:"chunk"`
		}
		if json.Unmarshal(fr.GetStreamJson(), &arm) == nil && arm.Chunk != nil && arm.Chunk.Stream == "stderr" {
			raw, _ := base64.StdEncoding.DecodeString(arm.Chunk.Data)
			stderr.Write(raw)
		}
	}
	for _, want := range []string{"closure method", transport.HostSocketEnv} {
		if !strings.Contains(stderr.String(), want) {
			t.Fatalf("the refusal must name %q; stderr = %q", want, stderr.String())
		}
	}
}

// TestRunRowServesNewCandy drives a successful command through the run row: the header key
// selects `new`, the args run the scaffold, and the final exit frame carries status 0.
func TestRunRowServesNewCandy(t *testing.T) {
	dir := t.TempDir()
	if err := kit.ScaffoldProject(dir); err != nil {
		t.Fatalf("ScaffoldProject: %v", err)
	}
	t.Chdir(dir)
	header, _ := json.Marshal(map[string]any{"call_id": "0123456789abcdef0123456789abcdef", "key": "subcommand:box", "project": "sha256:" + strings.Repeat("0", 64), "deadline": "60s", "grace": "10s"})
	input, _ := json.Marshal(map[string]any{"config": map[string]any{"args": []string{"new", "candy", "my-candy"}}})
	stream := &fakeRunStream{frames: []*pb.TerminalFrame{{InputJson: input, HeaderJson: header}}}
	if err := (server{NewMeta()}).Run(stream); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(stream.sent) == 0 {
		t.Fatal("Run sent no frames")
	}
	var exit struct {
		Exit *struct {
			ExitStatus int `json:"exit_status"`
		} `json:"exit"`
	}
	last := stream.sent[len(stream.sent)-1]
	if err := json.Unmarshal(last.GetStreamJson(), &exit); err != nil || exit.Exit == nil || exit.Exit.ExitStatus != 0 {
		t.Fatalf("last frame = %s, want exit_status 0", last.GetStreamJson())
	}
	if _, err := os.Stat(filepath.Join(dir, "candy", "my-candy", "charly.yml")); err != nil {
		t.Fatalf("scaffolded candy file missing: %v", err)
	}
}

// TestRunRowRefusals proves the run row refuses a call header that is not subcommand:box, a call
// with no subcommand argument, and a subcommand word this slice has not ported (naming its tracker).
func TestRunRowRefusals(t *testing.T) {
	run := func(key string, args []string) (*fakeRunStream, error) {
		header, _ := json.Marshal(map[string]any{"call_id": "0123456789abcdef0123456789abcdef", "key": key, "project": "sha256:" + strings.Repeat("0", 64), "deadline": "60s", "grace": "10s"})
		input, _ := json.Marshal(map[string]any{"config": map[string]any{"args": args}})
		stream := &fakeRunStream{frames: []*pb.TerminalFrame{{InputJson: input, HeaderJson: header}}}
		return stream, (server{NewMeta()}).Run(stream)
	}
	if _, err := run("subcommand:validate:box", []string{"validate"}); err == nil {
		t.Error("a nested subcommand key was served")
	}
	if _, err := run("subcommand:box", nil); err == nil {
		t.Error("a call with no subcommand argument was served")
	}
	stream, err := run("subcommand:box", []string{"build"})
	if err != nil {
		t.Fatalf("Run(build): %v", err)
	}
	if len(stream.sent) < 2 {
		t.Fatalf("build streamed no stderr chunk and exit frame: %+v", stream.sent)
	}
	var chunk struct {
		Chunk *struct {
			Stream string `json:"stream"`
			Data   string `json:"data"`
		} `json:"chunk"`
	}
	var sawTracker bool
	for _, fr := range stream.sent {
		if json.Unmarshal(fr.GetStreamJson(), &chunk) == nil && chunk.Chunk != nil && chunk.Chunk.Stream == "stderr" {
			text, _ := base64.StdEncoding.DecodeString(chunk.Chunk.Data)
			sawTracker = sawTracker || strings.Contains(string(text), "plugin-box#152")
		}
	}
	if !sawTracker {
		t.Fatalf("the unported build word did not name its tracker: %+v", stream.sent)
	}
}
