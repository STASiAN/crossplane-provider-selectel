package config

import (
	"context"
	"reflect"
	"sync"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const errCreateResultUnknown = "cannot determine creation result: the provider restarted before the ID of the new " +
	"object was recorded, so the object may exist in Selectel. If it does, set the crossplane.io/external-name " +
	"annotation to its ID; if it does not, remove the crossplane.io/external-create-succeeded and " +
	"crossplane.io/external-create-pending annotations to create it"

// createGuard refuses to reconcile a managed resource whose creation was
// started by another provider process and whose ID was never recorded.
//
// The managed reconciler has such a check of its own, but it does not work for
// asynchronous creation: upjet starts the creation in the background and
// returns at once, so the reconciler records external-create-succeeded before
// Selectel has answered. The ID lives only in the memory of the process until
// a later reconciliation writes the external name. If the process dies in
// between, the next one finds no external name, takes the object for missing
// and creates a duplicate, leaving the first one unmanaged.
//
// The guard remembers the managed resources this process has seen before their
// creation. One that has external-create-succeeded, has no external name and
// is not among them was being created by a process that is gone. Timestamps
// are not compared, so neither clock skew nor a provider pod that waits for
// the leader election matters.
type createGuard struct {
	mu sync.Mutex
	// own holds the managed resources without an external name that this
	// process creates or is about to create.
	own map[types.UID]struct{}
}

func newCreateGuard() *createGuard {
	return &createGuard{own: map[types.UID]struct{}{}}
}

// Initialize implements managed.Initializer. It runs at the start of every
// reconciliation, before the external object is observed.
func (g *createGuard) Initialize(_ context.Context, mg resource.Managed) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if meta.GetExternalName(mg) != "" {
		delete(g.own, mg.GetUID())
		return nil
	}
	if _, ok := g.own[mg.GetUID()]; ok {
		return nil
	}
	if !meta.GetExternalCreateSucceeded(mg).IsZero() {
		return errors.New(errCreateResultUnknown)
	}
	if !meta.WasDeleted(mg) {
		g.own[mg.GetUID()] = struct{}{}
	}
	return nil
}

// GuardCreateResult adds a createGuard to every resource whose ID is assigned
// by Selectel. The resources with an ID built from their arguments (see
// deterministicID) do not need it: the next process derives the same ID and
// finds the object.
func GuardCreateResult() ujconfig.ResourceOption {
	return func(r *ujconfig.Resource) {
		if !idFromProvider(r.ExternalName) {
			return
		}
		g := newCreateGuard()
		r.InitializerFns = append(r.InitializerFns, func(client.Client) managed.Initializer { return g })
	}
}

// idFromProvider reports whether the ID is known only from the external name,
// that is whether e takes GetIDFn from ujconfig.IdentifierFromProvider.
func idFromProvider(e ujconfig.ExternalName) bool {
	return reflect.ValueOf(e.GetIDFn).Pointer() == reflect.ValueOf(ujconfig.IdentifierFromProvider.GetIDFn).Pointer()
}
