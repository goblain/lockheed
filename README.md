# Lockheed

Go locking library for kubernetes based locking

> [!WARNING]
> **Deprecated.** Kubernetes now provides this natively: [`Lease`](https://kubernetes.io/docs/concepts/architecture/leases/)
> objects (`coordination.k8s.io/v1`) together with client-go's
> [`leaderelection`](https://pkg.go.dev/k8s.io/client-go/tools/leaderelection) package.
> They handle clock skew, notify you when the lock is lost and release it on shutdown.
> client-go itself has dropped ConfigMap-based locks in favour of Leases.
> New projects should use them instead of lockheed; see
> [Migrating to native Kubernetes leases](#migrating-to-native-kubernetes-leases).

## Migrating to native Kubernetes leases

The example below takes the lock, runs `doWork` while it holds it and releases it when `doWork` returns.
`RunOrDie` blocks until the lock is free, like `Acquire` with unlimited retries.

```go
import (
	"context"
	"log"
	"os"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/leaderelection"
	"k8s.io/client-go/tools/leaderelection/resourcelock"
)

func main() {
	// In-cluster config, or ~/.kube/config / $KUBECONFIG when run locally.
	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		clientcmd.NewDefaultClientConfigLoadingRules(), nil).ClientConfig()
	if err != nil {
		log.Fatal(err)
	}
	client := kubernetes.NewForConfigOrDie(cfg)

	id, _ := os.Hostname() // must be unique per lock holder; the pod name works

	lock := &resourcelock.LeaseLock{
		LeaseMeta:  metav1.ObjectMeta{Name: "lockname", Namespace: "default"},
		Labels:     map[string]string{"tag1": "true"}, // replaces lockheed tags
		Client:     client.CoordinationV1(),
		LockConfig: resourcelock.ResourceLockConfig{Identity: id},
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	leaderelection.RunOrDie(ctx, leaderelection.LeaderElectionConfig{
		Lock:            lock,
		LeaseDuration:   30 * time.Second, // ~ WithDuration
		RenewDeadline:   20 * time.Second,
		RetryPeriod:     5 * time.Second,  // ~ WithRenewInterval
		ReleaseOnCancel: true,             // release the Lease when ctx is cancelled
		Callbacks: leaderelection.LeaderCallbacks{
			OnStartedLeading: func(ctx context.Context) {
				defer cancel() // work done: release the lock and return from RunOrDie
				doWork(ctx)    // ctx is cancelled if the lock is lost
			},
			OnStoppedLeading: func() {
				log.Printf("%s: lock released or lost", id)
			},
		},
	})
}
```

The service account needs `get`, `create` and `update` on `leases` in the `coordination.k8s.io` API group.
To list locks by tag, query Leases with a label selector, for example `kubectl get leases -l tag1=true`.
There is no native equivalent of `WithForce`.

## Overview

In one of the projects required locking of some actions in scope of a namespace, hence this library sprung to life.

## Features

* Keeps the state of the lock within a per lock kubernetes ConfigMap object
* Implements interface based abstraction of `Locker` to enable future implementation 
  of other locking backends then kubernetes
* Acquiring and releasing of a mutex lock
* Maintaining a lock with moving time window based on duration and refresh interval
* Dynamic tagging locks
* Listing all locks with filtering based on `Conditions`
* Forcefull takeover of locks based on `Conditions`
* (planned) Shared locks where some lock instances can exist in parallel while others might wait for the lock to be freed or lockable in mutex mode

## Configuration directives

Any lock object is instantiated in an inactive state. Untill activated by calling lock.Acquire() it can be further configured with following methods, all of which return back (the same) lock object pointer, to allow chaining their invocation like `lock.DirectiveA().DirectiveB()`.

* `.WithDuration(time.Duration)`
    A duration for whitch to establish or renew the lock every time, `0` = infinite
* `.WithRenewInterval(time.Duration)`
    How often to renew the lock, no renewal if not specified
* `.WithContext(context.Context)`
    Use this custom context within the lock
* `.WithTags([]string)`
    Add these tags to the lock state if not already there
* `.WithResetTags()`
    Remove any tags that were not specified withing `.WithTags()` directive
* `.WithForce(Condition)`
    Allow forcefull takeover of a lock if it matches specified condition

## Examples

```
lock := lockheed.NewLock("lockname", lockheed.NewKubeLocker()).
    WithDuration(30 * time.Second).
    WithRenewInterval(9 * time.Second)
lock.Acquire()
defer lock.Release()
```

```
lock := lockheed.NewLock("lockname", lockheed.NewKubeLocker()).
    WithDuration(30 * time.Second).
    WithRenewInterval(9 * time.Second).
    WithTags([]string{"tag1", "tag2"})
lock.Acquire()
defer lock.Release()
```

```
lock := lockheed.NewLock("lockname", lockheed.NewKubeLocker()).
    WithDuration(30 * time.Second).
    WithRenewInterval(9 * time.Second).
    WithResetTags().
    WithForce(lockheed.Condition{
        Operation: lockheed.OperationContains,
        Field:     lockheed.FieldTags,
        Value:     "tag2",
    })
lock.Acquire()
defer lock.Release()
```

## Kubelocker

Kubelocker stores lock state in `ConfigMap` objects of it's designated namespace. 
ConfigMaps are named as `lockheed-<lockname>`. The program implementing this library 
needs respective RBAC rules allowing `ConfigMap` manipulation.