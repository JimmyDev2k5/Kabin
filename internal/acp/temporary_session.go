package acp

import (
	"context"
	"io"
	"os"

	"kabin/internal/drivers"
	"kabin/internal/winproc"
)

// RunTemporarySession runs an ACP agent in an empty workspace without a permission broker.
func RunTemporarySession(ctx context.Context, cliID string, command drivers.AgentCommand, onUpdate func(SessionUpdateParams), use func(*Client, string) error, omitEnv ...string) error {
	return runTemporary(ctx, cliID, command, onUpdate, use, nil, omitEnv...)
}
func runTemporary(ctx context.Context, cliID string, command drivers.AgentCommand, onUpdate func(SessionUpdateParams), use func(*Client, string) error, guard *plannerGuard, omitEnv ...string) error {
	cwd, err := os.MkdirTemp("", "kabin-acp-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(cwd)
	job, err := winproc.NewProcessGroup()
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = job.Close() })
	defer stop()
	sp, err := winproc.SpawnAttached(nil, command.Program, command.Args, cwd, command.Env, job, omitEnv...)
	if err != nil {
		_ = job.Close()
		return err
	}
	go func() { _, _ = io.Copy(io.Discard, sp.Stderr) }()
	client := makeClient(ctx, "preview", cliID, sp.Stdin, sp.Stdout, nil, onUpdate, nil, guard)
	defer func() {
		_ = job.Close()
		_, _ = sp.Wait()
		_ = sp.Stdin.Close()
		_ = sp.Stdout.Close()
		_ = sp.Stderr.Close()
		<-client.Done()
	}()
	if err := client.Initialize(ctx); err != nil {
		return err
	}
	sessionID, err := client.NewSession(ctx, cwd)
	if err != nil {
		return err
	}
	return use(client, sessionID)
}
