// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: Apache-2.0

// Package schema embeds the JSON Schemas of the ArkWarden Schema, so a Go
// tool can validate documents against them without a copy of its own.
package schema

import "embed"

// Graph holds the schemas of ArkWarden Graph's snapshot, under graph/.
//
//go:embed graph/*.schema.json
var Graph embed.FS

// GraphNames are the documents the graph schemas describe.
var GraphNames = []string{"snapshot", "node", "edge", "source", "answer"}

// GraphFile is the path of a graph schema in Graph, for example
// "graph/node-v1.schema.json".
func GraphFile(name string) string { return "graph/" + name + "-v1.schema.json" }
