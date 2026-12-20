package controller

import (
	"fmt"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kerf-dev/kerf/api/v1alpha1"
	"github.com/kerf-dev/kerf/internal/agent/hubclient"
)

// ownerFor creates a stand-in owner object (a ConfigMap) and returns a controller reference to it.
func ownerFor(t *testing.T, name string) metav1.OwnerReference {
	t.Helper()
	cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: name + "-owner", Namespace: "default"}}
	if err := k8s.Create(testCtx, cm); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = k8s.Delete(testCtx, cm) })
	return *metav1.NewControllerRef(cm, corev1.SchemeGroupVersion.WithKind("ConfigMap"))
}

func wantBlockedCond(name, reason string) func() error {
	return func() error {
		r, err := getRSR(name)
		if err != nil {
			return err
		}
		if c := meta.FindStatusCondition(r.Status.Conditions, v1alpha1.ConditionBlocked); c == nil ||
			c.Status != metav1.ConditionTrue || c.Reason != reason {
			return fmt.Errorf("Blocked condition %+v", c)
		}
		return nil
	}
}

// TestControllerOwnedBlocked: a workload that another controller owns is never patched.
func TestControllerOwnedBlocked(t *testing.T) {
	needEnv(t)
	const name = "operator-owned"
	ref := ownerFor(t, name)
	git := deploymentApply(name, map[string]string{v1alpha1.AnnotationMode: "auto-patch", v1alpha1.AnnotationStrategy: "rollout"}, "500m", "256Mi")
	git.Object["metadata"].(map[string]any)["ownerReferences"] = []any{map[string]any{
		"apiVersion": ref.APIVersion, "kind": ref.Kind, "name": ref.Name, "uid": string(ref.UID), "controller": true}}
	if err := argoApply(t, git, false); err != nil {
		t.Fatal(err)
	}
	setRec(recFor(name, "250m", "200Mi"))

	eventually(t, 20*time.Second, "blocked", wantBlocked(name, v1alpha1.ReasonControllerOwned))
	eventually(t, 5*time.Second, "blocked event", wantEvent(name, hubclient.EventBlocked, v1alpha1.ReasonControllerOwned))
	r, _ := getRSR(name)
	if c := meta.FindStatusCondition(r.Status.Conditions, v1alpha1.ConditionBlocked); !strings.Contains(c.Message, "ConfigMap/"+ref.Name) {
		t.Fatalf("Blocked message does not name the owner: %q", c.Message)
	}
	if d := getDeploy(t, name); cpuReq(d) != "500m" {
		t.Fatalf("template patched despite the block: %s", cpuReq(d))
	}
}

// TestControllerOwnedNoDriftLoop: an applied workload that gets a controller owner (an operator
// that reverts the template) is not re-applied: no patch loop with the operator.
func TestControllerOwnedNoDriftLoop(t *testing.T) {
	needEnv(t)
	const name = "operator-adopted"
	git := deploymentApply(name, map[string]string{v1alpha1.AnnotationMode: "auto-patch", v1alpha1.AnnotationStrategy: "rollout"}, "500m", "256Mi")
	if err := argoApply(t, git, false); err != nil {
		t.Fatal(err)
	}
	setRec(recFor(name, "250m", "200Mi"))
	eventually(t, 20*time.Second, "applied", wantPhase(name, v1alpha1.PhaseApplied))

	// The operator takes the workload over and restores its own values.
	ref := ownerFor(t, name)
	d := getDeploy(t, name)
	d.OwnerReferences = []metav1.OwnerReference{ref}
	d.Spec.Template.Spec.Containers[0].Resources.Requests[corev1.ResourceCPU] = resource.MustParse("500m")
	if err := k8s.Update(testCtx, d, client.FieldOwner("operator")); err != nil {
		t.Fatal(err)
	}
	eventually(t, 20*time.Second, "blocked condition", wantBlockedCond(name, v1alpha1.ReasonControllerOwned))
	gen := getDeploy(t, name).Generation
	time.Sleep(3 * time.Second)
	after := getDeploy(t, name)
	if cpuReq(after) != "500m" || after.Generation != gen {
		t.Fatalf("re-applied after the operator took over: cpu %s, generation %d -> %d", cpuReq(after), gen, after.Generation)
	}
}
