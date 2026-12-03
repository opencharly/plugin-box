package box

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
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
	reqs []spec.RetentionRequest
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

	pruneAfterBuild(hc, dir)
	if len(capture.reqs) != 1 {
		t.Fatalf("no local document: want 1 retention request, got %d", len(capture.reqs))
	}
	if got := capture.reqs[0]; got.Retention != nil || !got.BuildPrune || got.Dir != dir {
		t.Fatalf("no local document: want {Dir:%s BuildPrune:true Retention:nil}, got %+v", dir, got)
	}

	if err := os.WriteFile(doc, []byte("section: {operations: {retention: {image: 3, check_run: 5}}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pruneAfterBuild(hc, dir)
	if len(capture.reqs) != 2 {
		t.Fatalf("want 2 retention requests, got %d", len(capture.reqs))
	}
	r := capture.reqs[1].Retention
	if r == nil || r.Image == nil || *r.Image != 3 || r.CheckRun == nil || *r.CheckRun != 5 {
		t.Fatalf("retention sent = %+v, want the local document's {image: 3, check_run: 5}", r)
	}
}

// TestPruneAfterBuild_WrongShapeSectionSkipsPrune: a local document whose `section:` is not a
// mapping is an error, never "nothing set" (kit.LocalSection), so the prune warns and sends NO
// request rather than pruning under a retention it could not read.
func TestPruneAfterBuild_WrongShapeSectionSkipsPrune(t *testing.T) {
	doc := filepath.Join(t.TempDir(), "charly.yml")
	t.Setenv(spec.DeployConfigEnv, doc)
	if err := os.WriteFile(doc, []byte("section: [not, a, mapping]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	capture := &retentionCapture{}
	hc := &hostClient{ctx: context.Background(), exec: exec.NewInProcExecutor(capture)}
	pruneAfterBuild(hc, t.TempDir())
	if len(capture.reqs) != 0 {
		t.Fatalf("an unreadable section must skip the prune, got %d request(s): %+v", len(capture.reqs), capture.reqs)
	}
}

// TestRetainedImages covers the count the prune reports.
func TestRetainedImages(t *testing.T) {
	if got := retainedImages(nil); got != 0 {
		t.Errorf("nil retention = %d, want 0", got)
	}
	if got := retainedImages(&spec.Retention{}); got != 0 {
		t.Errorf("no image count = %d, want 0", got)
	}
	if got := retainedImages(&spec.Retention{Image: new(4)}); got != 4 {
		t.Errorf("image 4 = %d, want 4", got)
	}
}
