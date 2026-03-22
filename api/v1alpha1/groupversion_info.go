package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

var (
	// GroupVersion is group/version used to register these objects.
	GroupVersion = schema.GroupVersion{Group: "akuity.io", Version: "v1alpha1"}

	// SchemeBuilder is used to add go types to the GroupVersionKind scheme.
	SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion}
	// AddToScheme applies all registered types to a scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)

func init() {
	SchemeBuilder.Register(&NamespaceClass{}, &NamespaceClassList{})
}

// NamespaceClassStatusCondition mirrors standard Kubernetes condition shape.
type NamespaceClassStatusCondition = metav1.Condition
