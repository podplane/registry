// Podplane <https://podplane.dev>
// Copyright The Podplane Authors
// SPDX-License-Identifier: Apache-2.0

package registry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/podplane/adapters/storage"
)

// waitDelay and maxWaitDelay bound the wait between WaitForBucket's attempts.
var waitDelay, maxWaitDelay = time.Second, 30 * time.Second

// WaitForBucket lists one item from b to confirm the bucket exists and is
// reachable, retrying other errors with backoff until it does or ctx ends.
// Call it once before serving: requests can't always tell a missing bucket
// from a missing object, so a wrong bucket name would otherwise serve every
// image as missing. It returns an error matching storage.ErrBucketNotFound if
// the bucket doesn't exist.
func WaitForBucket(ctx context.Context, b storage.Bucket) error {
	delay := waitDelay
	for {
		_, err := b.List(ctx, storage.ListOptions{Limit: 1})
		switch {
		case err == nil:
			return nil
		case errors.Is(err, storage.ErrBucketNotFound):
			return fmt.Errorf("bucket does not exist: %w", err)
		}
		slog.Warn("could not check the bucket; retrying", "retry_in", delay, "error", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay = min(2*delay, maxWaitDelay)
	}
}
