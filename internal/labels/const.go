package labels

const (
	// Namespace label to select a class.
	ClassLabelKey = "namespaceclass.akuity.io/name"
	// Finalizer used on NamespaceClass objects.
	NamespaceClassFinalizer = "namespaceclass.akuity.io/finalizer"
	// Labels injected onto managed resources.
	ManagedByLabelKey            = "namespaceclass.akuity.io/managed-by"
	ManagedByLabelValue          = "namespaceclass-controller"
	ManagedNamespaceUIDLabelKey  = "namespaceclass.akuity.io/namespace-uid"
	ManagedNamespaceNameLabelKey = "namespaceclass.akuity.io/namespace-name"
	ManagedClassNameLabelKey     = "namespaceclass.akuity.io/class-name"
	// Annotations written onto Namespace to track apply history.
	AppliedClassAnnotationKey     = "namespaceclass.akuity.io/applied-class"
	AppliedResourcesAnnotationKey = "namespaceclass.akuity.io/applied-resources"
)
