package controllers

import (
	"context"
	"fmt"

	v1alpha1 "namespaceclass/api/v1alpha1"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const fieldOwner = "namespaceclass-controller"

func ApplyResource(ctx context.Context, c client.Client, obj *unstructured.Unstructured, policy v1alpha1.NamespaceClassApplyPolicy) error {
	if policy == "" {
		policy = v1alpha1.ApplyPolicyApply
	}

	switch policy {
	case v1alpha1.ApplyPolicyCreateOnly:
		return createIfMissing(ctx, c, obj)
	case v1alpha1.ApplyPolicyApply:
		return applyServerSide(ctx, c, obj)
	default:
		return fmt.Errorf("unsupported apply policy %q for %s %s/%s", policy, obj.GroupVersionKind().String(), obj.GetNamespace(), obj.GetName())
	}
}

func createIfMissing(ctx context.Context, c client.Client, obj *unstructured.Unstructured) error {
	existing := &unstructured.Unstructured{}
	existing.SetGroupVersionKind(obj.GroupVersionKind())
	err := c.Get(ctx, client.ObjectKeyFromObject(obj), existing)
	if err == nil {
		return nil
	}
	if client.IgnoreNotFound(err) == nil {
		return c.Create(ctx, obj.DeepCopy())
	}
	return fmt.Errorf("get %s %s/%s: %w", obj.GroupVersionKind().String(), obj.GetNamespace(), obj.GetName(), err)
}

func applyServerSide(ctx context.Context, c client.Client, obj *unstructured.Unstructured) error {
	if err := c.Patch(ctx, obj.DeepCopy(), client.Apply, client.FieldOwner(fieldOwner)); err != nil {
		if apierrors.IsConflict(err) {
			return fmt.Errorf("apply conflict on %s %s/%s: %w", obj.GroupVersionKind().String(), obj.GetNamespace(), obj.GetName(), err)
		}
		return fmt.Errorf("apply %s %s/%s: %w", obj.GroupVersionKind().String(), obj.GetNamespace(), obj.GetName(), err)
	}
	return nil
}

func DeleteByRef(ctx context.Context, c client.Client, ref ResourceRef) error {
	u := &unstructured.Unstructured{}
	u.SetGroupVersionKind(ref.GroupVersionKind())
	u.SetNamespace(ref.Namespace)
	u.SetName(ref.Name)
	if err := c.Delete(ctx, u); err != nil {
		return client.IgnoreNotFound(err)
	}
	return nil
}
