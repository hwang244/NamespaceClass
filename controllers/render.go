package controllers

import (
	"fmt"

	v1alpha1 "namespaceclass/api/v1alpha1"
	"namespaceclass/internal/labels"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func RenderResources(class *v1alpha1.NamespaceClass, namespaceName, namespaceUID string) ([]*unstructured.Unstructured, []ResourceRef, error) {
	out := make([]*unstructured.Unstructured, 0, len(class.Spec.Resources))
	refs := make([]ResourceRef, 0, len(class.Spec.Resources))

	for idx, res := range class.Spec.Resources {
		if len(res.Manifest.Raw) == 0 {
			return nil, nil, fmt.Errorf("class %s resource[%d] is empty", class.Name, idx)
		}

		u := &unstructured.Unstructured{}
		if err := u.UnmarshalJSON(res.Manifest.Raw); err != nil {
			return nil, nil, fmt.Errorf("class %s resource[%d] invalid manifest: %w", class.Name, idx, err)
		}

		if u.GetName() == "" {
			return nil, nil, fmt.Errorf("class %s resource[%d] missing metadata.name", class.Name, idx)
		}
		if u.GetAPIVersion() == "" || u.GetKind() == "" {
			return nil, nil, fmt.Errorf("class %s resource[%d] missing apiVersion/kind", class.Name, idx)
		}

		// NamespaceClass resources are always rendered into the reconciled namespace.
		u.SetNamespace(namespaceName)

		lbls := u.GetLabels()
		if lbls == nil {
			lbls = map[string]string{}
		}
		lbls[labels.ManagedByLabelKey] = labels.ManagedByLabelValue
		lbls[labels.ManagedClassNameLabelKey] = class.Name
		lbls[labels.ManagedNamespaceNameLabelKey] = namespaceName
		lbls[labels.ManagedNamespaceUIDLabelKey] = namespaceUID
		u.SetLabels(lbls)

		out = append(out, u)
		refs = append(refs, ResourceRef{
			APIVersion: u.GetAPIVersion(),
			Kind:       u.GetKind(),
			Namespace:  u.GetNamespace(),
			Name:       u.GetName(),
		})
	}

	return out, refs, nil
}

func PolicyForIndex(class *v1alpha1.NamespaceClass, index int) v1alpha1.NamespaceClassApplyPolicy {
	if index < 0 || index >= len(class.Spec.Resources) {
		return v1alpha1.ApplyPolicyApply
	}
	policy := class.Spec.Resources[index].ApplyPolicy
	if policy == "" {
		return v1alpha1.ApplyPolicyApply
	}
	return policy
}
