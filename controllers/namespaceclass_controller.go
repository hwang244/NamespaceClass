package controllers

import (
	"context"
	"fmt"
	"time"

	v1alpha1 "namespaceclass/api/v1alpha1"
	"namespaceclass/internal/labels"

	corev1 "k8s.io/api/core/v1"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

const defaultRetry = 30 * time.Second

type NamespaceClassReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *NamespaceClassReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	class := &v1alpha1.NamespaceClass{}
	if err := r.Get(ctx, req.NamespacedName, class); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if !class.DeletionTimestamp.IsZero() {
		return r.reconcileDeletingClass(ctx, class)
	}

	if !controllerutil.ContainsFinalizer(class, labels.NamespaceClassFinalizer) {
		controllerutil.AddFinalizer(class, labels.NamespaceClassFinalizer)
		if err := r.Update(ctx, class); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	nsList := &corev1.NamespaceList{}
	if err := r.List(ctx, nsList, client.MatchingLabels{labels.ClassLabelKey: class.Name}); err != nil {
		return ctrl.Result{}, err
	}

	now := metav1.Now()
	class.Status.ObservedGeneration = class.Generation
	class.Status.BoundNamespaces = int32(len(nsList.Items))
	class.Status.LastReconcileTime = &now
	apimeta.SetStatusCondition(&class.Status.Conditions, metav1.Condition{
		Type:               "Ready",
		Status:             metav1.ConditionTrue,
		Reason:             "Reconciled",
		Message:            "NamespaceClass reconciled successfully",
		ObservedGeneration: class.Generation,
		LastTransitionTime: now,
	})
	if err := r.Status().Update(ctx, class); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *NamespaceClassReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.NamespaceClass{}).
		Complete(r)
}

func (r *NamespaceClassReconciler) reconcileDeletingClass(ctx context.Context, class *v1alpha1.NamespaceClass) (ctrl.Result, error) {
	if !controllerutil.ContainsFinalizer(class, labels.NamespaceClassFinalizer) {
		return ctrl.Result{}, nil
	}

	if err := r.setDeletingCondition(ctx, class, "CleanupInProgress", "Cleaning up managed resources before deleting NamespaceClass"); err != nil {
		return ctrl.Result{}, err
	}

	if err := r.cleanupManagedResourcesForClass(ctx, class.Name); err != nil {
		conditionErr := r.setDeletingCondition(ctx, class, "CleanupFailed", fmt.Sprintf("Failed to clean managed resources: %v", err))
		if conditionErr != nil {
			return ctrl.Result{}, conditionErr
		}
		return ctrl.Result{}, err
	}

	controllerutil.RemoveFinalizer(class, labels.NamespaceClassFinalizer)
	if err := r.Update(ctx, class); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *NamespaceClassReconciler) setDeletingCondition(ctx context.Context, class *v1alpha1.NamespaceClass, reason, message string) error {
	now := metav1.Now()
	apimeta.SetStatusCondition(&class.Status.Conditions, metav1.Condition{
		Type:               "Deleting",
		Status:             metav1.ConditionTrue,
		Reason:             reason,
		Message:            message,
		ObservedGeneration: class.Generation,
		LastTransitionTime: now,
	})
	return r.Status().Update(ctx, class)
}

func (r *NamespaceClassReconciler) cleanupManagedResourcesForClass(ctx context.Context, className string) error {
	nsList := &corev1.NamespaceList{}
	if err := r.List(ctx, nsList, client.MatchingLabels{labels.ClassLabelKey: className}); err != nil {
		return err
	}

	for i := range nsList.Items {
		ns := nsList.Items[i].DeepCopy()
		if ns.Annotations == nil {
			ns.Annotations = map[string]string{}
		}

		refs, err := DecodeResourceRefs(ns.Annotations[labels.AppliedResourcesAnnotationKey])
		if err != nil {
			return fmt.Errorf("decode applied resources on namespace %s: %w", ns.Name, err)
		}
		for _, ref := range refs {
			if err := DeleteByRef(ctx, r.Client, ref); err != nil {
				return fmt.Errorf("delete managed resource for namespace %s: %w", ns.Name, err)
			}
		}

		delete(ns.Annotations, labels.AppliedClassAnnotationKey)
		delete(ns.Annotations, labels.AppliedResourcesAnnotationKey)
		if err := r.Update(ctx, ns); err != nil {
			return fmt.Errorf("update namespace %s cleanup annotations: %w", ns.Name, err)
		}
	}
	return nil
}
