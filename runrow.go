package box

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// runrow.go — the `run` row of the `subcommand:box` key (DESIGN §4.2, D-PROTO-10):
// the first frame carries the call header and #RunInput{config} with config.args, whose first
// element is the box subcommand; the command's stdout and stderr travel back as chunk frames and the final exit frame
// carries the exit status.

// Run answers the `run` row.
func (server) Run(stream pb.Charly_RunServer) error {
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	var header struct {
		Key string `json:"key"`
	}
	if len(first.GetHeaderJson()) > 0 {
		if err := json.Unmarshal(first.GetHeaderJson(), &header); err != nil {
			return fmt.Errorf("box run: decode call header: %w", err)
		}
	}
	if header.Key != "subcommand:box" {
		return fmt.Errorf("box run: call header key %q is not subcommand:box", header.Key)
	}

	var in spec.RunInput
	if len(first.GetInputJson()) > 0 {
		if err := json.Unmarshal(first.GetInputJson(), &in); err != nil {
			return fmt.Errorf("box run: decode #RunInput: %w", err)
		}
	}
	var args []string
	if raw, ok := in.Config["args"]; ok {
		b, _ := json.Marshal(raw)
		if err := json.Unmarshal(b, &args); err != nil {
			return fmt.Errorf("box run: decode config.args: %w", err)
		}
	}

	if len(args) == 0 {
		return fmt.Errorf("box run: no subcommand in config.args")
	}
	word, args := args[0], args[1:]

	// The served call header threads into the context the host relay reads (D-PROTO-12): without
	// it the sdk refuses to relay a host row.
	ctx := sdk.ContextWithCallHeader(stream.Context(), first.GetHeaderJson())
	// The executor is the call context's, or the process's one host client over the descriptor core
	// inherited (D-PROTO-2). Its connection is shared by every call of the process, so no call closes
	// it. A host that is not reachable leaves exec nil and the cause in hostErr: a command that needs
	// the host names it in its refusal.
	exec, hostErr := sdk.ExecutorForInvoke(ctx, "")

	var mu sync.Mutex
	send := func(streamName string, p []byte) error {
		mu.Lock()
		defer mu.Unlock()
		arm, _ := json.Marshal(map[string]any{"chunk": map[string]any{
			"stream": streamName,
			"data":   base64.StdEncoding.EncodeToString(p),
		}})
		return stream.Send(&pb.TerminalFrame{StreamJson: arm})
	}
	oldOut, oldErr := os.Stdout, os.Stderr
	r, w, perr := os.Pipe()
	if perr != nil {
		return fmt.Errorf("box %s run: capture pipe: %w", word, perr)
	}
	os.Stdout, os.Stderr = w, w
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 32*1024)
		for {
			n, rerr := r.Read(buf)
			if n > 0 {
				_ = send("stdout", buf[:n])
			}
			if rerr != nil {
				return
			}
		}
	}()
	runErr := dispatchBoxCommand(&hostClient{ctx: ctx, exec: exec, hostErr: hostErr}, word, args)
	os.Stdout, os.Stderr = oldOut, oldErr
	_ = w.Close()
	wg.Wait()
	_ = r.Close()

	code := 0
	if runErr != nil {
		code = 1
		_ = send("stderr", []byte(runErr.Error()+"\n"))
	}
	mu.Lock()
	defer mu.Unlock()
	exitArm, _ := json.Marshal(map[string]any{"exit": map[string]any{"exit_status": code}})
	return stream.Send(&pb.TerminalFrame{StreamJson: exitArm})
}
