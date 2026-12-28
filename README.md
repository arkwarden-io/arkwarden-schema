<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/arkwarden-io/.github/main/brand/logo-white.svg">
  <img alt="ArkWarden" src="https://raw.githubusercontent.com/arkwarden-io/.github/main/brand/logo-black.svg" width="240">
</picture>

# ArkWarden Schema

The open vocabulary of the ArkWarden tools: JSON Schemas (draft 2020-12) that name the kinds of thing in a cloud estate and its Terraform, and how they relate. They are Apache-2.0, so any tool, open or not, can validate the documents or generate types from them.

ArkWarden Graph writes an estate in this vocabulary. Together the kinds and relations make an ontology: a typed model with named kinds of thing and named ways they relate, so that questions about an estate have exact answers. Graph answers those questions in cited, read-only SQL. ArkWarden Diagram draws them.

## Graph

Under [`graph/`](graph/), the documents of an [ArkWarden Graph](https://github.com/arkwarden-io/arkwarden-graph) snapshot:

| Schema | Describes |
| --- | --- |
| [`snapshot-v1.schema.json`](graph/snapshot-v1.schema.json) | `manifest.json`: the format version, the snapshot id (a content hash), the parent, the label, the hash and row count of every table, the redaction mode and what was covered |
| [`node-v1.schema.json`](graph/node-v1.schema.json) | A row of `nodes.parquet`: a resource, module call, state root, account or placeholder, with identifiers and no attribute values |
| [`edge-v1.schema.json`](graph/edge-v1.schema.json) | A row of `edges.parquet`: a typed link between two nodes, with its confidence and basis |
| [`source-v1.schema.json`](graph/source-v1.schema.json) | A row of `sources.parquet`: where facts came from, and when |
| [`answer-v1.schema.json`](graph/answer-v1.schema.json) | The citation record of an answer: the query, the snapshot, the result hash and the limits |

The vocabulary in brief:

- **Kinds of node:** `resource`, `module_call`, `state_root`, `account`, and `external` (something referenced but not read).
- **Whether Terraform manages it:** `managed`, `other_iac`, `unmanaged`, `unknown`, or `missing` (a state holds it, and an inventory that listed its place in full does not).
- **Kinds of edge:** `depends_on`, `contained_in`, `defined_in`, `reads_state_of`, `can_assume`, `can_read` and `can_write`.
- **Confidence of a node or an edge:** `observed`, `computed` or `inferred`.

The row schemas describe the columns of the Parquet tables and also their JSON Lines form, so a tool without a Parquet reader can validate rows. Two columns differ between the forms: an empty string is left out of the JSON, and the tags, a map in JSON, are a list of key and value pairs sorted by key in Parquet. [`graph/examples/`](graph/examples/) has one valid document of each.

No schema has a place for an attribute value or a secret: a node or edge with a member the schema does not name is refused.

## Versioning

The major version is in the schema's name and in the manifest's `format`. The v1 schemas are closed: a member or an enum value they do not name is refused (an edge's `kind` and `basis` are checked for form only). Within a major, a change only adds members, columns and kinds, and it ships in a new minor schema file; every consumer updates to it before any producer emits what it adds. A reader validates a document against the schema of the version it declares and rejects a higher major. Each schema's `$id` is its name and the address it is published at on `main`, which moves; to depend on a fixed copy, pin a release tag, such as `v0.1.1`, in the raw URL or in `go get`.

One change went in before this rule held: `redaction.key_fingerprint` was added to `snapshot-v1` in place, after `v0.1.0`. Nothing read that schema yet, so it ships in `v0.1.1` instead of a new minor file. Pin `v0.1.1` or later; `v0.1.0` refuses a snapshot that carries the fingerprint. From `v0.1.1` on, the rule above holds without exception.

## Use

Validate with any draft 2020-12 validator, pointing it at the raw file. Go programs can import the module, which embeds the files:

```go
import schema "github.com/arkwarden-io/arkwarden-schema"

raw, _ := schema.Graph.ReadFile(schema.GraphFile("node")) // graph/node-v1.schema.json
```

`go test ./...` compiles every schema and validates the examples.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Contributions need a signed [CLA](CLA.md). Report vulnerabilities privately, as [SECURITY.md](SECURITY.md) says.

## Licence

[Apache-2.0](LICENSE).
