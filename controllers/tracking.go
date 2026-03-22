package controllers

import (
	encodingjson "encoding/json"
	"fmt"

	"k8s.io/apimachinery/pkg/runtime/schema"
)

type ResourceRef struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Namespace  string `json:"namespace,omitempty"`
	Name       string `json:"name"`
}

func (r ResourceRef) Key() string {
	return fmt.Sprintf("%s|%s|%s|%s", r.APIVersion, r.Kind, r.Namespace, r.Name)
}

func (r ResourceRef) GroupVersionKind() schema.GroupVersionKind {
	gv, _ := schema.ParseGroupVersion(r.APIVersion)
	return gv.WithKind(r.Kind)
}

func EncodeResourceRefs(in []ResourceRef) (string, error) {
	raw, err := encodingjson.Marshal(in)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func DecodeResourceRefs(in string) ([]ResourceRef, error) {
	if in == "" {
		return nil, nil
	}
	var out []ResourceRef
	if err := encodingjson.Unmarshal([]byte(in), &out); err != nil {
		return nil, err
	}
	return out, nil
}

func DiffResourceRefs(oldRefs, newRefs []ResourceRef) (toDelete []ResourceRef) {
	newSet := make(map[string]struct{}, len(newRefs))
	for _, n := range newRefs {
		newSet[n.Key()] = struct{}{}
	}
	for _, o := range oldRefs {
		if _, ok := newSet[o.Key()]; !ok {
			toDelete = append(toDelete, o)
		}
	}
	return toDelete
}
