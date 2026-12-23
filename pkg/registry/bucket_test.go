// Podplane <https://podplane.dev>
// Copyright The Podplane Authors
// SPDX-License-Identifier: Apache-2.0

package registry

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/podplane/adapters/storage"
	"github.com/podplane/adapters/storage/memory"
)

// TestWaitForBucket verifies that a missing bucket is reported at once, and
// that other errors are retried until the check succeeds or ctx ends.
func TestWaitForBucket(t *testing.T) {
	waitDelay, maxWaitDelay = time.Millisecond, 2*time.Millisecond
	t.Cleanup(func() { waitDelay, maxWaitDelay = time.Second, 30*time.Second })

	b := &listErrorBucket{Bucket: &memory.Bucket{}, err: errors.New("connection refused"), failures: 3}
	if err := WaitForBucket(t.Context(), b); err != nil || b.calls != 4 {
		t.Errorf("after 3 transient errors: WaitForBucket = %v after %d calls, want success on the 4th", err, b.calls)
	}

	b = &listErrorBucket{Bucket: &memory.Bucket{}, err: storage.ErrBucketNotFound, failures: 1}
	if err := WaitForBucket(t.Context(), b); !errors.Is(err, storage.ErrBucketNotFound) || b.calls != 1 {
		t.Errorf("missing bucket: WaitForBucket = %v after %d calls, want ErrBucketNotFound at once", err, b.calls)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	b = &listErrorBucket{Bucket: &memory.Bucket{}, err: errors.New("connection refused"), failures: 1 << 30}
	if err := WaitForBucket(ctx, b); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped while retrying: WaitForBucket = %v, want context.Canceled", err)
	}
}

// listErrorBucket is a storage.Bucket whose first failures Lists fail with err.
type listErrorBucket struct {
	storage.Bucket
	err             error
	failures, calls int
}

// List fails with b.err while failures remain, then lists the wrapped bucket.
func (b *listErrorBucket) List(ctx context.Context, prefix string, opts ...storage.ListOption) (storage.ListPage, error) {
	b.calls++
	if b.calls <= b.failures {
		return storage.ListPage{}, b.err
	}
	return b.Bucket.List(ctx, prefix, opts...)
}
