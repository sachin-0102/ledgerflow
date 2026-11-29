// Command hello runs the hello-world workflow against a real Temporal server.
// It starts a worker in-process, executes one workflow, prints the result and exits.
// Phase 2 moves the worker into its own process so the chaos test can kill it.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"go.temporal.io/sdk/client"
	tlog "go.temporal.io/sdk/log"
	"go.temporal.io/sdk/worker"

	"github.com/sachin-0102/ledgerflow/internal/hello"
)

func main() {
	name := flag.String("name", "LedgerFlow", "name to greet")
	addr := flag.String("address", getenv("TEMPORAL_ADDRESS", client.DefaultHostPort), "Temporal frontend address")
	flag.Parse()

	if err := run(*addr, *name); err != nil {
		fmt.Fprintln(os.Stderr, "hello:", err)
		os.Exit(1)
	}
}

func run(addr, name string) error {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	c, err := client.Dial(client.Options{HostPort: addr, Logger: tlog.NewStructuredLogger(logger)})
	if err != nil {
		return fmt.Errorf("connect to Temporal at %s: %w", addr, err)
	}
	defer c.Close()

	w := worker.New(c, hello.TaskQueue, worker.Options{})
	w.RegisterWorkflow(hello.Workflow)
	w.RegisterActivity(hello.Greet)
	if err := w.Start(); err != nil {
		return fmt.Errorf("start worker: %w", err)
	}
	defer w.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	wf, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        fmt.Sprintf("hello-%d", time.Now().UnixNano()),
		TaskQueue: hello.TaskQueue,
	}, hello.Workflow, name)
	if err != nil {
		return fmt.Errorf("start workflow: %w", err)
	}

	var greeting string
	if err := wf.Get(ctx, &greeting); err != nil {
		return fmt.Errorf("workflow %s failed: %w", wf.GetID(), err)
	}
	fmt.Printf("workflow %s completed: %s\n", wf.GetID(), greeting)
	return nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
