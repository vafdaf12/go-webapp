[parallel]
dev: _dev_api _dev_ui

generate:
    go generate ./api
    go generate ./ui

build:
    pnpm --dir ui build
    go build .

_dev_api:
    go tool air

_dev_ui:
    pnpm --dir ui dev
