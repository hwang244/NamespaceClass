package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// NamespaceClassApplyPolicy defines how controller applies a managed resource.
type NamespaceClassApplyPolicy string

const (
	// ApplyPolicyApply means create when absent and update when present.
	ApplyPolicyApply NamespaceClassApplyPolicy = "Apply"
	// ApplyPolicyCreateOnly means create once and skip updates for existing resources.
	ApplyPolicyCreateOnly NamespaceClassApplyPolicy = "CreateOnly"
)

// NamespaceClassResourceTemplate declares one managed resource template.
type NamespaceClassResourceTemplate struct {
	// Name is a stable logical identifier used for readability/debugging.
	// +optional
	Name string `json:"name,omitempty"`
	// Manifest is an arbitrary Kubernetes resource template.
	Manifest runtime.RawExtension `json:"manifest"`
	// ApplyPolicy controls whether reconciler updates existing resources.
	// +kubebuilder:default=Apply
	// +kubebuilder:validation:Enum=Apply;CreateOnly
	// +optional
	ApplyPolicy NamespaceClassApplyPolicy `json:"applyPolicy,omitempty"`
}

// NamespaceClassSpec declares a class as a list of arbitrary Kubernetes resource templates.
type NamespaceClassSpec struct {
	// Resources are templates that will be rendered into target namespaces.
	Resources []NamespaceClassResourceTemplate `json:"resources,omitempty"`
	// Prune controls whether resources removed from class spec should be deleted.
	// +kubebuilder:default=true
	// +optional
	Prune *bool `json:"prune,omitempty"`
}

// NamespaceClassStatus reports reconcile status for this class.
type NamespaceClassStatus struct {
	// ObservedGeneration is the latest reconciled metadata.generation.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// BoundNamespaces is how many namespaces currently point to this class.
	// +optional
	BoundNamespaces int32 `json:"boundNamespaces,omitempty"`
	// LastReconcileTime records last successful reconcile timestamp.
	// +optional
	LastReconcileTime *metav1.Time `json:"lastReconcileTime,omitempty"`
	// Conditions follows Kubernetes condition conventions.
	// +optional
	Conditions []NamespaceClassStatusCondition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

type NamespaceClass struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   NamespaceClassSpec   `json:"spec,omitempty"`
	Status NamespaceClassStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type NamespaceClassList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []NamespaceClass `json:"items"`
}

func (in *NamespaceClass) DeepCopyInto(out *NamespaceClass) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	out.Spec = NamespaceClassSpec{}
	if in.Spec.Prune != nil {
		prune := *in.Spec.Prune
		out.Spec.Prune = &prune
	}
	if len(in.Spec.Resources) > 0 {
		out.Spec.Resources = make([]NamespaceClassResourceTemplate, len(in.Spec.Resources))
		for i := range in.Spec.Resources {
			out.Spec.Resources[i].Name = in.Spec.Resources[i].Name
			out.Spec.Resources[i].ApplyPolicy = in.Spec.Resources[i].ApplyPolicy
			if in.Spec.Resources[i].Manifest.Raw != nil {
				out.Spec.Resources[i].Manifest.Raw = make([]byte, len(in.Spec.Resources[i].Manifest.Raw))
				copy(out.Spec.Resources[i].Manifest.Raw, in.Spec.Resources[i].Manifest.Raw)
			}
		}
	}
	out.Status.ObservedGeneration = in.Status.ObservedGeneration
	out.Status.BoundNamespaces = in.Status.BoundNamespaces
	if in.Status.LastReconcileTime != nil {
		t := in.Status.LastReconcileTime.DeepCopy()
		out.Status.LastReconcileTime = t
	}
	if len(in.Status.Conditions) > 0 {
		out.Status.Conditions = make([]NamespaceClassStatusCondition, len(in.Status.Conditions))
		for i := range in.Status.Conditions {
			in.Status.Conditions[i].DeepCopyInto(&out.Status.Conditions[i])
		}
	}
}

func (in *NamespaceClass) DeepCopy() *NamespaceClass {
	if in == nil {
		return nil
	}
	out := new(NamespaceClass)
	in.DeepCopyInto(out)
	return out
}

func (in *NamespaceClass) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}

func (in *NamespaceClassList) DeepCopyInto(out *NamespaceClassList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ListMeta.DeepCopyInto(&out.ListMeta)
	if len(in.Items) > 0 {
		out.Items = make([]NamespaceClass, len(in.Items))
		for i := range in.Items {
			in.Items[i].DeepCopyInto(&out.Items[i])
		}
	}
}

func (in *NamespaceClassList) DeepCopy() *NamespaceClassList {
	if in == nil {
		return nil
	}
	out := new(NamespaceClassList)
	in.DeepCopyInto(out)
	return out
}

func (in *NamespaceClassList) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}
