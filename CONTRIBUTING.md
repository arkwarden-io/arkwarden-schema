# Contributing to ArkWarden Schema

By participating in this project you agree to abide by the [Code of Conduct](CODE_OF_CONDUCT.md).

## Contributor License Agreement (required)

All contributions are accepted under the [Contributor License Agreement](CLA.md). Signing is
automated by the **CLA Assistant** workflow: on your first pull request, comment

> I have read the CLA Document and I hereby sign the CLA

once, and it covers all your future pull requests.

## Submitting a change

1. Fork the repository and create a branch.
2. Within a major version a change only adds: a member, a column or a kind. A change that removes or
   renames one, or narrows what a schema accepts, is a new major (`node-v2.schema.json`).
3. Add or update an example under `graph/examples/` (named `<document>-<what>.json`) for what you
   change, and run `go test ./...`.
4. Open a pull request with a [Conventional Commits](https://www.conventionalcommits.org/) title.

ArkWarden Graph carries a copy of these schemas; a change lands here first, then in Graph.
