// © 2026 Extropy Engineering
//
// SPDX-License-Identifier: MIT

//go:build conformance

package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/platform-engineering-labs/formae/pkg/plugin/descriptors"
)

// Keep in sync with the formae pin in schema/pkl/PklProject.
const formaeSchema = "package://hub.platform.engineering/plugins/pkl/schema/pkl/formae/formae@0.90.5"

func TestClusterOwnedResourceMappings(t *testing.T) {
	schemaProject, err := filepath.Abs(filepath.Join("..", "schema", "pkl", "PklProject"))
	if err != nil {
		t.Fatalf("resolve schema project: %v", err)
	}

	extracted, err := descriptors.ExtractSchema(context.Background(), []descriptors.Dependency{
		{Name: "formae", Value: formaeSchema},
		{Name: "kiac", Value: schemaProject},
	})
	if err != nil {
		t.Fatalf("extract descriptors: %v", err)
	}

	types := []string{
		"KIAC::GPU::Compat",
		"KIAC::Cluster::Image",
		"KIAC::Cluster::Verification",
		"KIAC::Cluster::Resume",
	}
	found := map[string]bool{}
	for _, descriptor := range extracted {
		for _, resourceType := range types {
			if descriptor.Type != resourceType {
				continue
			}
			found[resourceType] = true
			if descriptor.Schema.Parent != "KIAC::Cluster::Cluster" {
				t.Errorf("%s Parent = %q, want %q", resourceType, descriptor.Schema.Parent, "KIAC::Cluster::Cluster")
			}
			mappings := descriptor.Schema.ParentMappings
			if len(mappings) != 1 {
				t.Fatalf("expected one parent mapping for %s, got %#v", resourceType, mappings)
			}
			if mappings[0].ParentProperty != "name" {
				t.Errorf("%s ParentProperty = %q, want %q", resourceType, mappings[0].ParentProperty, "name")
			}
			if mappings[0].ChildProperty != "clusterName" {
				t.Errorf("%s ChildProperty = %q, want %q", resourceType, mappings[0].ChildProperty, "clusterName")
			}
			if listMappings := descriptor.ParentResourceTypesWithMappingProperties["KIAC::Cluster::Cluster"]; listMappings != nil {
				t.Errorf("%s should not declare a list mapping, got %#v", resourceType, listMappings)
			}
		}
	}

	for _, resourceType := range types {
		if !found[resourceType] {
			t.Errorf("%s descriptor not found", resourceType)
		}
	}
}

func TestNodeDiscoveryMapping(t *testing.T) {
	schemaProject, err := filepath.Abs(filepath.Join("..", "schema", "pkl", "PklProject"))
	if err != nil {
		t.Fatalf("resolve schema project: %v", err)
	}

	extracted, err := descriptors.ExtractSchema(context.Background(), []descriptors.Dependency{
		{Name: "formae", Value: formaeSchema},
		{Name: "kiac", Value: schemaProject},
	})
	if err != nil {
		t.Fatalf("extract descriptors: %v", err)
	}

	for _, descriptor := range extracted {
		if descriptor.Type != "KIAC::Cluster::Node" {
			continue
		}
		mappings := descriptor.ParentResourceTypesWithMappingProperties["KIAC::Cluster::Cluster"]
		if len(mappings) != 1 {
			t.Fatalf("expected one parent mapping for KIAC::Cluster::Node, got %#v", mappings)
		}
		if mappings[0].ParentProperty != "name" {
			t.Errorf("ParentProperty = %q, want %q", mappings[0].ParentProperty, "name")
		}
		if mappings[0].ListProperty != "clusterName" {
			t.Errorf("ListProperty = %q, want %q", mappings[0].ListProperty, "clusterName")
		}
		return
	}

	t.Fatal("KIAC::Cluster::Node descriptor not found")
}
