// Package hello is the Phase 0 hello-world Temporal workflow: one workflow, one activity.
package hello

import (
	"context"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const TaskQueue = "hello"

// Greet is the activity. Activities may do I/O and non-deterministic work.
func Greet(_ context.Context, name string) (string, error) {
	if name == "" {
		// Retrying will not fix bad input, so tell Temporal not to retry.
		return "", temporal.NewNonRetryableApplicationError("name is required", "InvalidInput", nil)
	}
	return "Hello, " + name + "!", nil
}

// Workflow must stay deterministic: it only orchestrates, and all side effects
// happen in activities.
func Workflow(ctx workflow.Context, name string) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval: time.Second,
			MaximumAttempts: 3,
		},
	})

	var greeting string
	if err := workflow.ExecuteActivity(ctx, Greet, name).Get(ctx, &greeting); err != nil {
		return "", err
	}
	return greeting, nil
}
