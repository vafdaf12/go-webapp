# start dev servers for API and frontend
[parallel]
dev: _dev_api _dev_ui

# generate Go boilerplate and frontend API bindings
generate:
    go generate ./api
    go generate ./ui

# build final project binary
build: generate
    pnpm --dir ui build
    go build .

# runs project-wide format
format:
    go fmt
    pnpm --dir ui format

_dev_api:
    go tool air

_dev_ui:
    pnpm --dir ui dev
