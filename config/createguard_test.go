package config

import (
	"context"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource/fake"
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

func managedWithUID(uid string) *fake.Managed {
	return &fake.Managed{ObjectMeta: metav1.ObjectMeta{Name: uid, UID: types.UID(uid)}}
}

// TestCreateGuardRestart follows an object whose provider is killed after the
// creation was started and before its ID was recorded.
func TestCreateGuardRestart(t *testing.T) {
	ctx := context.Background()
	first := newCreateGuard()
	mg := managedWithUID("a")

	if err := first.Initialize(ctx, mg); err != nil {
		t.Fatalf("before the creation: %v", err)
	}
	// The reconciler records this as soon as the creation is started.
	meta.SetExternalCreatePending(mg, time.Now())
	meta.SetExternalCreateSucceeded(mg, time.Now())
	if err := first.Initialize(ctx, mg); err != nil {
		t.Fatalf("the process that creates the object must go on: %v", err)
	}

	second := newCreateGuard()
	for range 2 {
		if err := second.Initialize(ctx, mg); err == nil {
			t.Fatal("another process must not go on without the ID")
		}
	}

	// The two ways out that the error names.
	adopted := mg.DeepCopyObject().(*fake.Managed)
	meta.SetExternalName(adopted, "id")
	if err := second.Initialize(ctx, adopted); err != nil {
		t.Errorf("with the external name set: %v", err)
	}
	meta.RemoveAnnotations(mg, meta.AnnotationKeyExternalCreateSucceeded, meta.AnnotationKeyExternalCreatePending)
	if err := second.Initialize(ctx, mg); err != nil {
		t.Errorf("with the annotations removed: %v", err)
	}
}

// TestCreateGuardDeleted checks that an object under deletion is held back as
// well: letting it go would leave the object in Selectel unmanaged.
func TestCreateGuardDeleted(t *testing.T) {
	mg := managedWithUID("a")
	now := metav1.Now()
	mg.SetDeletionTimestamp(&now)
	if err := newCreateGuard().Initialize(context.Background(), mg); err != nil {
		t.Errorf("never created: %v", err)
	}
	meta.SetExternalCreateSucceeded(mg, time.Now())
	if err := newCreateGuard().Initialize(context.Background(), mg); err == nil {
		t.Error("creation result unknown: want an error")
	}
}

func TestCreateGuardForgets(t *testing.T) {
	g := newCreateGuard()
	mg := managedWithUID("a")
	if err := g.Initialize(context.Background(), mg); err != nil {
		t.Fatal(err)
	}
	meta.SetExternalName(mg, "id")
	if err := g.Initialize(context.Background(), mg); err != nil {
		t.Fatal(err)
	}
	if len(g.own) != 0 {
		t.Errorf("got %d remembered objects, want none", len(g.own))
	}
}

// TestGuardCreateResult checks that every resource is guarded but the ones
// whose ID the next process derives again.
func TestGuardCreateResult(t *testing.T) {
	for name, pc := range map[string]*ujconfig.Provider{
		"cluster":    GetProvider(),
		"namespaced": GetProviderNamespaced(),
	} {
		for tf, r := range pc.Resources {
			want := 1
			if tf == "selectel_vpc_keypair_v2" {
				want = 0
			}
			if got := len(r.InitializerFns); got != want {
				t.Errorf("%s: %s has %d initializers, want %d", name, tf, got, want)
			}
		}
	}
}
