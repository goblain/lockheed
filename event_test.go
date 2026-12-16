package lockheed

import (
	"context"
	"testing"
	"time"
)

// waitDone fails the test if fn does not return within timeout.
func waitDone(t *testing.T, timeout time.Duration, name string, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		fn()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(timeout):
		t.Fatalf("%s did not return within %s (deadlock)", name, timeout)
	}
}

func TestEmitAfterCancelDoesNotBlock(t *testing.T) {
	useFakeCluster()
	l := NewLock("emit-cancel", GetTestKubeLocker())
	l.Cancel()
	// Give the event handler goroutine time to observe cancellation and exit.
	time.Sleep(50 * time.Millisecond)

	waitDone(t, 2*time.Second, "EmitDebug", func() { l.EmitDebug("after cancel") })
}

func TestReleaseAfterCancelDoesNotBlock(t *testing.T) {
	useFakeCluster()
	l := NewLock("release-cancel", GetTestKubeLocker()).WithDuration(10 * time.Second)
	if err := l.Acquire(); err != nil {
		t.Fatal(err)
	}
	l.Cancel()
	time.Sleep(50 * time.Millisecond)

	waitDone(t, 2*time.Second, "Release", func() { _ = l.Release() })
}

func TestMaintainStopsAfterCancel(t *testing.T) {
	useFakeCluster()
	ctx, cancel := context.WithCancel(context.Background())
	l := &Lock{Name: "maintain-cancel", Locker: GetTestKubeLocker()}
	l.WithContext(ctx).WithRenewInterval(time.Hour)
	l.Init()

	cancel()
	time.Sleep(50 * time.Millisecond)

	// Maintain emits MaintainStarted and, on cancellation, MaintainStopped;
	// both must not block once the handler has exited.
	waitDone(t, 2*time.Second, "Maintain", l.Maintain)
}
