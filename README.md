# Go Web App Template

This repository sets up the boilerplate for a Vite app and Go API embedded into a single binary. It is largely inspired by how the [PocketBase Project](https://ganigeorgiev.com/pocketbase/pocketbase) implements its frontend, with some tweaks to polish the developer experience.

## Development

Development is managed using [`justfile`](https://github.com/casey/just). Run `just --list` to see the list of project scripts


**Important Files:**

- `openapi.yaml` - OpenAPI specification for the app serving as the entry point for all API changes.
- `api/impl.go` - Implementation of the API boilerplate
- `ui/src/api/*` - Generated API type definitions and client definition
