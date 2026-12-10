// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: Apache-2.0

package schema

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const idPrefix = "https://raw.githubusercontent.com/arkwarden-io/arkwarden-schema/main/"

// TestGraphSchemas compiles every graph schema, checks that its $id is the
// address it is published at, and validates the examples beside it.
func TestGraphSchemas(t *testing.T) {
	c := jsonschema.NewCompiler()
	c.AssertFormat() // format: date-time is an annotation unless asserted
	ids := map[string]string{}
	for _, name := range GraphNames {
		path := GraphFile(name)
		raw, err := Graph.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var meta struct {
			ID     string `json:"$id"`
			Schema string `json:"$schema"`
		}
		if err := json.Unmarshal(raw, &meta); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if meta.ID != idPrefix+path {
			t.Errorf("%s: $id is %q, want %q", path, meta.ID, idPrefix+path)
		}
		if meta.Schema != "https://json-schema.org/draft/2020-12/schema" {
			t.Errorf("%s: $schema is %q, want draft 2020-12", path, meta.Schema)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if err := c.AddResource(meta.ID, doc); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		ids[name] = meta.ID
	}
	compiled := map[string]*jsonschema.Schema{}
	for name, id := range ids {
		s, err := c.Compile(id)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		compiled[name] = s
	}

	examples, err := filepath.Glob("graph/examples/*.json")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, path := range examples {
		// graph/examples/node-resource.json is validated against node-v1.
		name, _, _ := strings.Cut(filepath.Base(path), "-")
		name = strings.TrimSuffix(name, ".json")
		s, ok := compiled[name]
		if !ok {
			t.Errorf("%s: no schema named %q", path, name)
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		v, err := jsonschema.UnmarshalJSON(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if err := s.Validate(v); err != nil {
			t.Errorf("%s: %v", path, err)
		}
		seen[name] = true
	}
	for _, name := range GraphNames {
		if !seen[name] {
			t.Errorf("no example under graph/examples/ for %s", name)
		}
	}
}

// TestGraphSchemasRefuse checks that the schemas refuse what they are closed
// against: a member they do not name, a value outside a closed enum and a
// malformed timestamp.
func TestGraphSchemasRefuse(t *testing.T) {
	c := jsonschema.NewCompiler()
	c.AssertFormat() // format: date-time is an annotation unless asserted
	for _, name := range GraphNames {
		raw, err := Graph.ReadFile(GraphFile(name))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if err := c.AddResource(idPrefix+GraphFile(name), doc); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name, example, schema string
		mutate                func(map[string]any)
	}{
		{"unknown member on a node", "node-managed-resource", "node", func(m map[string]any) { m["attributes"] = "x" }},
		{"unknown node kind", "node-managed-resource", "node", func(m map[string]any) { m["kind"] = "gadget" }},
		{"unknown source kind", "source-inventory", "source", func(m map[string]any) { m["kind"] = "gadget" }},
		{"malformed source timestamp", "source-inventory", "source", func(m map[string]any) { m["collected_at"] = "yesterday" }},
		{"malformed manifest timestamp", "snapshot-manifest", "snapshot", func(m map[string]any) { m["created_at"] = "2026-13-45" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := os.ReadFile("graph/examples/" + tc.example + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			tc.mutate(m)
			s, err := c.Compile(idPrefix + GraphFile(tc.schema))
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Validate(m); err == nil {
				t.Errorf("a %s validated, want it refused", tc.name)
			}
		})
	}
}
