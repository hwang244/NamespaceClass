# NamespaceClass Controller

NamespaceClass Controller is a Kubernetes controller that applies class-defined resource templates into namespaces.

## Overview

This project introduces a cluster-scoped CRD named `NamespaceClass`.
A namespace opts in to a class via label:

`namespaceclass.akuity.io/name: <class-name>`

The controller reconciles resources defined in that class into the target namespace.

## Architecture

### Main resources

1. `NamespaceClass` (custom resource)
- Holds reusable templates in `spec.resources[].manifest`
- Supports per-template apply policy (`Apply`, `CreateOnly`)
- Supports stale-resource pruning with `spec.prune`

2. `Namespace` (built-in resource)
- Selects a class through label `namespaceclass.akuity.io/name`

### Controllers

1. `NamespaceReconciler`
- Watches `Namespace`
- Watches `NamespaceClass` and maps class changes to affected namespaces
- Renders templates into concrete objects for a namespace
- Applies resources (`Apply` uses SSA, `CreateOnly` is create-if-missing)
- Prunes stale managed resources when `spec.prune=true`
- Persists applied resource snapshot in namespace annotations

2. `NamespaceClassReconciler`
- Watches `NamespaceClass`
- Maintains status fields (`observedGeneration`, `boundNamespaces`, `conditions`)
- Manages finalizer-based delete workflow
- Cleans managed resources before allowing class deletion

## Reconcile interaction flow

### End-to-end flow

```mermaid
flowchart LR
  A["NamespaceClass change"] --> B["NamespaceReconciler watch + map"]
  B --> C["Enqueue affected Namespaces"]
  C --> D["NamespaceReconciler Reconcile(namespace)"]
  D --> E["Render templates"]
  E --> F["Apply or CreateOnly"]
  F --> G["Prune stale refs when enabled"]
  G --> H["Update applied snapshot annotations"]
```

### NamespaceReconciler logic

```mermaid
flowchart TD
  A["Reconcile Namespace"] --> B{"Has class label?"}
  B -- "No" --> C["Delete previously tracked resources"]
  C --> D["Clear applied annotations"]
  D --> Z["Done"]

  B -- "Yes" --> E["Get NamespaceClass"]
  E --> F["Render desired resources"]
  F --> G["Apply each object by applyPolicy"]
  G --> H{"prune=true?"}
  H -- "Yes" --> I["Delete refs not in desired set"]
  H -- "No" --> J["Skip prune"]
  I --> K["Write applied snapshot"]
  J --> K
  K --> Z
```

### NamespaceClassReconciler delete path

```mermaid
flowchart TD
  A["Reconcile NamespaceClass"] --> B{"DeletionTimestamp set?"}
  B -- "No" --> C{"Finalizer exists?"}
  C -- "No" --> D["Add finalizer and return"]
  C -- "Yes" --> E["Update status (Ready, observedGeneration, boundNamespaces)"]
  E --> Z["Done"]

  B -- "Yes" --> F{"Finalizer exists?"}
  F -- "No" --> Z
  F -- "Yes" --> G["Set Deleting condition"]
  G --> H["Cleanup managed resources"]
  H --> I{"Cleanup success?"}
  I -- "No" --> J["Set CleanupFailed condition and return error"]
  I -- "Yes" --> K["Remove finalizer"]
  K --> Z
```

## Repository layout

```text
.
├── api/v1alpha1/                # CRD Go type definitions
├── cmd/main.go                  # controller manager entrypoint
├── controllers/                 # reconcilers and helper logic
├── internal/labels/             # shared keys (labels, annotations, finalizer)
├── config/
│   ├── crd/                     # CRD manifests
│   ├── rbac/                    # service account, role, role binding
│   ├── manager/                 # deployment for controller manager
│   ├── default/                 # install bundle (crd + rbac + manager)
│   └── samples/                 # sample NamespaceClass and Namespace manifests
└── namespace-class.md           # original problem statement
```

## `config/` layout and usage

1. `config/crd`
- Installs the `NamespaceClass` CRD

2. `config/rbac`
- Grants controller permissions

3. `config/manager`
- Deploys the controller process

4. `config/default`
- Aggregates install manifests through kustomize

5. `config/samples`
- Provides example classes and namespace binding

## User onboarding and integration

### 1) Install controller manifests

```bash
kubectl apply -k config/default
```

### 2) Create or apply a NamespaceClass

Examples:
- `config/samples/namespaceclass_v1alpha1_public-network.yaml`
- `config/samples/namespaceclass_v1alpha1_internal-network.yaml`

### 3) Bind a namespace to a class

Set label on namespace:

```yaml
metadata:
  labels:
    namespaceclass.akuity.io/name: public-network
```

Example:
- `config/samples/core_v1_namespace_web-portal.yaml`

### 4) Apply sample resources

```bash
kubectl apply -k config/samples
```

### 5) Verify reconciliation

```bash
kubectl get namespaceclass
kubectl get ns web-portal -o yaml
kubectl get sa -n web-portal
kubectl get networkpolicy -n web-portal
```

## Local development

```bash
make tidy
make build
make run
```

## Current scope

- Implemented: watch+map fan-out, SSA apply, create-only behavior, pruning, finalizer delete control, basic status updates.
- Pending hardening: tighter RBAC, more test coverage, stricter rules for cluster-scoped template objects.
