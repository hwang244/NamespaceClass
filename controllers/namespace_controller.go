package controllers

import (
	"context"
	"fmt"
	"maps"

	v1alpha1 "namespaceclass/api/v1alpha1"
	"namespaceclass/internal/labels"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type NamespaceReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func isPruneEnabled(class *v1alpha1.NamespaceClass) bool {
	if class.Spec.Prune == nil {
		return true
	}
	return *class.Spec.Prune
}

func (r *NamespaceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	ns := &corev1.Namespace{}
	if err := r.Get(ctx, req.NamespacedName, ns); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if ns.Annotations == nil {
		ns.Annotations = map[string]string{}
	}
	if ns.Labels == nil {
		ns.Labels = map[string]string{}
	}
	originalAnnotations := maps.Clone(ns.Annotations)

	previousRefs, err := DecodeResourceRefs(ns.Annotations[labels.AppliedResourcesAnnotationKey])
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("decode previous refs on namespace %s: %w", ns.Name, err)
	}

	className := ns.Labels[labels.ClassLabelKey]
	if className == "" {
		if err := r.reconcileWithoutClass(ctx, ns, previousRefs, originalAnnotations); err != nil {
			return ctrl.Result{}, err
		}
		logger.Info("namespace has no class label; cleaned managed resources", "namespace", ns.Name)
		return ctrl.Result{}, nil
	}

	class := &v1alpha1.NamespaceClass{}
	if err := r.Get(ctx, client.ObjectKey{Name: className}, class); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{RequeueAfter: defaultRetry}, fmt.Errorf("class %q not found for namespace %q", className, ns.Name)
		}
		return ctrl.Result{}, err
	}

	desiredObjs, desiredRefs, err := RenderResources(class, ns.Name, string(ns.UID))
	if err != nil {
		return ctrl.Result{}, err
	}
	for i, obj := range desiredObjs {
		policy := PolicyForIndex(class, i)
		if err := ApplyResource(ctx, r.Client, obj, policy); err != nil {
			return ctrl.Result{}, err
		}
	}

	if isPruneEnabled(class) {
		toDelete := DiffResourceRefs(previousRefs, desiredRefs)
		for _, ref := range toDelete {
			if err := DeleteByRef(ctx, r.Client, ref); err != nil {
				return ctrl.Result{}, err
			}
		}
	}

	refsRaw, err := EncodeResourceRefs(desiredRefs)
	if err != nil {
		return ctrl.Result{}, err
	}
	if err := r.persistAppliedSnapshot(ctx, ns, className, refsRaw, originalAnnotations); err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("reconciled namespace class", "namespace", ns.Name, "class", className, "resources", len(desiredRefs))
	return ctrl.Result{}, nil
}

func (r *NamespaceReconciler) reconcileWithoutClass(
	ctx context.Context,
	ns *corev1.Namespace,
	previousRefs []ResourceRef,
	originalAnnotations map[string]string,
) error {
	for _, ref := range previousRefs {
		if err := DeleteByRef(ctx, r.Client, ref); err != nil {
			return err
		}
	}
	delete(ns.Annotations, labels.AppliedClassAnnotationKey)
	delete(ns.Annotations, labels.AppliedResourcesAnnotationKey)
	if maps.Equal(originalAnnotations, ns.Annotations) {
		return nil
	}
	return r.Update(ctx, ns)
}

func (r *NamespaceReconciler) persistAppliedSnapshot(
	ctx context.Context,
	ns *corev1.Namespace,
	className string,
	refsRaw string,
	originalAnnotations map[string]string,
) error {
	ns.Annotations[labels.AppliedClassAnnotationKey] = className
	ns.Annotations[labels.AppliedResourcesAnnotationKey] = refsRaw
	if maps.Equal(originalAnnotations, ns.Annotations) {
		return nil
	}
	return r.Update(ctx, ns)
}

func (r *NamespaceReconciler) requestsForNamespaceClass(ctx context.Context, obj client.Object) []reconcile.Request {
	logger := log.FromContext(ctx)

	class, ok := obj.(*v1alpha1.NamespaceClass)
	if !ok {
		return nil
	}

	nsList := &corev1.NamespaceList{}
	if err := r.List(ctx, nsList, client.MatchingLabels{labels.ClassLabelKey: class.Name}); err != nil {
		logger.Error(err, "list namespaces for class mapping failed", "class", class.Name)
		return nil
	}

	requests := make([]reconcile.Request, 0, len(nsList.Items))
	for i := range nsList.Items {
		requests = append(requests, reconcile.Request{
			NamespacedName: types.NamespacedName{Name: nsList.Items[i].Name},
		})
	}
	return requests
}

func (r *NamespaceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Namespace{}).
		Watches(
			&v1alpha1.NamespaceClass{},
			handler.EnqueueRequestsFromMapFunc(r.requestsForNamespaceClass),
			builder.WithPredicates(predicate.GenerationChangedPredicate{}),
		).
		Complete(r)
}
