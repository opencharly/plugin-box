package box

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/grpc"

	"github.com/opencharly/spec/exec"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// retentionCapture is an in-proc ExecutorService client that records the verb:retention request the
// post-build prune sends and answers it with an empty reply. Every other RPC is the embedded nil
// interface: the prune must not reach one.
type retentionCapture struct {
	pb.ExecutorServiceClient
	reqs  []spec.RetentionRequest
	reply string // the reply JSON; empty answers {}
}

func (c *retentionCapture) InvokeProvider(_ context.Context, in *pb.InvokeProviderRequest, _ ...grpc.CallOption) (*pb.InvokeReply, error) {
	if in.GetClass() != "verb" || in.GetReserved() != "retention" {
		return &pb.InvokeReply{}, nil
	}
	var req spec.RetentionRequest
	if err := json.Unmarshal(in.GetParamsJson(), &req); err != nil {
		return nil, err
	}
	c.reqs = append(c.reqs, req)
	if c.reply != "" {
		return &pb.InvokeReply{ResultJson: []byte(c.reply)}, nil
	}
	return &pb.InvokeReply{ResultJson: []byte(`{}`)}, nil
}

// TestPruneAfterBuild_SendsLocalRetention: the post-build prune keeps what the local document's
// `section.operations.retention` says (DESIGN D-STORE-16: "Every command that prunes reads that one
// section"), so the verb:retention request carries that retention verbatim. With no local document
// it carries none, and the engine's absent count leaves the image category disabled.
func TestPruneAfterBuild_SendsLocalRetention(t *testing.T) {
	doc := filepath.Join(t.TempDir(), "charly.yml")
	t.Setenv(spec.DeployConfigEnv, doc)
	dir := t.TempDir()

	capture := &retentionCapture{}
	hc := &hostClient{ctx: context.Background(), exec: exec.NewInProcExecutor(capture)}

	if err := pruneAfterBuild(hc, dir); err != nil {
		t.Fatalf("no local document: %v", err)
	}
	if len(capture.reqs) != 1 {
		t.Fatalf("no local document: want 1 retention request, got %d", len(capture.reqs))
	}
	if got := capture.reqs[0]; got.Retention != nil || !got.BuildPrune || got.Dir != dir {
		t.Fatalf("no local document: want {Dir:%s BuildPrune:true Retention:nil}, got %+v", dir, got)
	}

	if err := os.WriteFile(doc, []byte("section: {operations: {retention: {image: 3, check_run: 5}}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := pruneAfterBuild(hc, dir); err != nil {
		t.Fatalf("local document: %v", err)
	}
	if len(capture.reqs) != 2 {
		t.Fatalf("want 2 retention requests, got %d", len(capture.reqs))
	}
	r := capture.reqs[1].Retention
	if r == nil || r.Image == nil || *r.Image != 3 || r.CheckRun == nil || *r.CheckRun != 5 {
		t.Fatalf("retention sent = %+v, want the local document's {image: 3, check_run: 5}", r)
	}
}

// TestPruneAfterBuild_WrongShapeSectionFails: a local document whose `section:` is not a mapping is
// an error, never "nothing set" (kit.LocalSection), so the prune returns it and sends NO request
// rather than pruning under a retention it could not read.
func TestPruneAfterBuild_WrongShapeSectionFails(t *testing.T) {
	doc := filepath.Join(t.TempDir(), "charly.yml")
	t.Setenv(spec.DeployConfigEnv, doc)
	if err := os.WriteFile(doc, []byte("section: [not, a, mapping]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	capture := &retentionCapture{}
	hc := &hostClient{ctx: context.Background(), exec: exec.NewInProcExecutor(capture)}
	err := pruneAfterBuild(hc, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "section") {
		t.Fatalf("an unreadable section must fail the prune, got err=%v", err)
	}
	if len(capture.reqs) != 0 {
		t.Fatalf("an unreadable section must send no request, got %d: %+v", len(capture.reqs), capture.reqs)
	}
}

// TestPruneAfterBuild_EngineErrorFails: an error the retention engine reports fails the prune.
func TestPruneAfterBuild_EngineErrorFails(t *testing.T) {
	t.Setenv(spec.DeployConfigEnv, filepath.Join(t.TempDir(), "charly.yml"))
	hc := &hostClient{ctx: context.Background(), exec: exec.NewInProcExecutor(&retentionCapture{reply: `{"error": "engine refused"}`})}
	if err := pruneAfterBuild(hc, t.TempDir()); err == nil || !strings.Contains(err.Error(), "engine refused") {
		t.Fatalf("an engine error must fail the prune, got err=%v", err)
	}
}

// TestDispatchBuild_PruneErrorFailsTheBuild: `charly box build` returns the post-build prune's
// error, so a build whose prune fails exits non-zero.
func TestDispatchBuild_PruneErrorFailsTheBuild(t *testing.T) {
	t.Setenv("CHARLY_CACHE_HOME", t.TempDir())
	t.Setenv(spec.DeployConfigEnv, filepath.Join(t.TempDir(), "charly.yml"))
	t.Chdir(t.TempDir())
	capture := &retentionCapture{reply: `{"error": "engine refused"}`}
	hc := &hostClient{ctx: context.Background(), exec: exec.NewInProcExecutor(capture)}
	err := dispatchBuild(hc, []string{"app"})
	if err == nil || !strings.Contains(err.Error(), "box build: retention prune: engine refused") {
		t.Fatalf("a failed prune must fail the build, got err=%v", err)
	}
	if len(capture.reqs) != 1 {
		t.Fatalf("want the one post-build retention request, got %d", len(capture.reqs))
	}
}
