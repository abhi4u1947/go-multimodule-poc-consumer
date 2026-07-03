# go-multimodule-poc-consumer

Downstream consumer of the four independent Go modules in
[`go-multimodule-poc`](https://github.com/abhi4u1947/go-multimodule-poc):
`entities/shared-lib`, `entities/shopping-svc`, and the two modules nested
inside shopping-svc's directory tree, `entities/shopping-svc/estargz` and
`entities/shopping-svc/ipfs`.

`main.go` imports all four independently:

```go
import (
	shopping "github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/version"
	estargz  "github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz/version"
	ipfs     "github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/ipfs/version"

	"github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib/logger"
)
```

## CI and staying current with new releases

- [`.github/workflows/ci.yml`](.github/workflows/ci.yml) builds, vets, tests,
  and runs the program on every push/PR to `main`.
- [`.github/dependabot.yml`](.github/dependabot.yml) checks daily for new
  tags on any `github.com/abhi4u1947/go-multimodule-poc/...` module and opens
  a PR bumping `go.mod`/`go.sum`, same as it would for any Go dependency.
- [`.github/workflows/auto-update.yml`](.github/workflows/auto-update.yml)
  is the event-driven complement: `go-multimodule-poc`'s release workflow
  can `repository_dispatch` this repo the moment it tags a new module
  version (see its `notify consumer repo` step), so a PR shows up
  immediately instead of waiting for Dependabot's next scheduled run. It
  also runs on its own daily schedule and via manual dispatch as a fallback,
  bumping all four modules to `@latest` in that case.

> See [`go-multimodule-poc`'s `docs/NOTE-on-tags.md`](https://github.com/abhi4u1947/go-multimodule-poc/blob/claude/go-module-resolution-poc-1780jc/docs/NOTE-on-tags.md)
> for the current state of that repo's release tags — until they're pushed
> to GitHub, `go get`/`go mod tidy` against the *real* remote won't resolve
> yet. The command output below is real, captured against a byte-identical
> local mirror of the same tagged commits (see that note for why, and how
> it doesn't change any of Go's actual behavior).

## Run it

```bash
git clone https://github.com/abhi4u1947/go-multimodule-poc-consumer.git
cd go-multimodule-poc-consumer
go mod tidy
go run .
```

Expected output:

```
2026-07-03T10:32:30Z [INFO] (consumer) module versions: shopping-svc=1.1.0 estargz=0.18.2 ipfs=0.18.2
2026-07-03T10:32:30Z [INFO] (estargz) estargz reader initialized
estargz.Reader (stand-in implementation)
2026-07-03T10:32:30Z [INFO] (ipfs) fetching CID bafy-example
content-for-bafy-example
```

## `go get`

```
$ go get github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib@v1.0.0
go: downloading github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib v1.0.0
go: added github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib v1.0.0

$ go get github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc@v1.1.0
go: downloading github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc v1.1.0
go: downloading github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib v1.1.0
go: upgraded github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib v1.0.0 => v1.1.0
go: added github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc v1.1.0
```

Note the automatic upgrade: `shopping-svc v1.1.0` requires `shared-lib >=
v1.1.0`, which is higher than the `v1.0.0` fetched a moment earlier — Go's
Minimal Version Selection raises the build's selected version the instant
a higher minimum enters the graph. See
[`go-multimodule-poc`'s `docs/version-resolution.md`](https://github.com/abhi4u1947/go-multimodule-poc/blob/claude/go-module-resolution-poc-1780jc/docs/version-resolution.md).

## `go mod tidy`

```
$ go mod tidy -v
(no output on this repo's already-minimal go.mod — nothing to add/remove)
```

Resulting `go.mod`:

```
module github.com/abhi4u1947/go-multimodule-poc-consumer

go 1.24

require (
	github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib v1.1.0
	github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc v1.1.0
	github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz v0.18.2
	github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/ipfs v0.18.2
)
```

and `go.sum` (real content hashes of the tagged commits):

```
github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib v1.1.0 h1:nq7mh1IAdexyQkbTrVqQJ+OOJNIHlasIySWqbkbYF8s=
github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib v1.1.0/go.mod h1:LuvN7kp6upUmjw72d+VlykZ+ewjj23uOl65y0jMO7PM=
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc v1.1.0 h1:nkKlyS6i2uQIKUQmNAWewaviLQjv5cfIPpCfzLznNzU=
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc v1.1.0/go.mod h1:7moB4yBS8zpyBYT3yjLWEG9Lcdc7mdrmRHNO/dxlzYY=
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz v0.18.2 h1:o7dRget40Cg180yHk/HlwZQgA9Sg75KLVz8fdup5LKU=
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz v0.18.2/go.mod h1:uKPVJyAb4SiVM/2ICospAWm3EIBjReXYwK4zSGcMyAI=
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/ipfs v0.18.2 h1:zgE/kLKYLiZbzhA2AyvaixRULEUDnLSh1ivTTQe409s=
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/ipfs v0.18.2/go.mod h1:ccPLUq+O98H1NjwckA9er5COyC1/z5yxgTyuLjUQx3M=
```

## `go list -m all`

```
$ go list -m all
github.com/abhi4u1947/go-multimodule-poc-consumer
github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib v1.1.0
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc v1.1.0
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz v0.18.2
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/ipfs v0.18.2
```

One row per module path, showing the *single* version MVS selected — even
though `estargz`/`ipfs` each only require `shared-lib >= v1.0.0`.

## `go mod graph`

```
$ go mod graph
github.com/abhi4u1947/go-multimodule-poc-consumer github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib@v1.1.0
github.com/abhi4u1947/go-multimodule-poc-consumer github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc@v1.1.0
github.com/abhi4u1947/go-multimodule-poc-consumer github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz@v0.18.2
github.com/abhi4u1947/go-multimodule-poc-consumer github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/ipfs@v0.18.2
github.com/abhi4u1947/go-multimodule-poc-consumer go@1.24
github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib@v1.1.0 go@1.24
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc@v1.1.0 github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib@v1.1.0
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc@v1.1.0 go@1.24
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz@v0.18.2 github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib@v1.0.0
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz@v0.18.2 go@1.24
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/ipfs@v0.18.2 github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib@v1.0.0
github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/ipfs@v0.18.2 go@1.24
```

Unlike `go list -m all`, `go mod graph` prints the **raw requirement
edges** exactly as each module's own `go.mod` states them — note
`estargz`/`ipfs` still show `shared-lib@v1.0.0` here, their own declared
minimum, even though `v1.1.0` is what actually gets built.

## `go mod why`

```
$ go mod why -m github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib
# github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib
github.com/abhi4u1947/go-multimodule-poc-consumer
github.com/abhi4u1947/go-multimodule-poc/entities/shared-lib/logger
```

`-m` asks the module-level question ("is this module needed at all, and
via what path"). Without `-m`, `go mod why` expects a *package* path, and
reports `(main module does not need package ...)` for a module's root if
nothing imports a package living directly at that root — this repo only
imports `shared-lib/logger`, `.../estargz/pkg`, `.../estargz/version`, etc.,
never a package at `shared-lib`'s own root.

## `go list -m -json`

```
$ go list -m -json github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz
{
	"Path": "github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz",
	"Version": "v0.18.2",
	"Time": "2026-07-03T10:14:53Z",
	"Dir": "/root/go/pkg/mod/github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz@v0.18.2",
	"GoMod": "/root/go/pkg/mod/cache/download/github.com/abhi4u1947/go-multimodule-poc/entities/shopping-svc/estargz/@v/v0.18.2.mod",
	"GoVersion": "1.24",
	"Sum": "h1:o7dRget40Cg180yHk/HlwZQgA9Sg75KLVz8fdup5LKU=",
	"GoModSum": "h1:uKPVJyAb4SiVM/2ICospAWm3EIBjReXYwK4zSGcMyAI="
}
```

## Local development against an unpublished `go-multimodule-poc` checkout

See [`go.mod.replace-example`](./go.mod.replace-example) for the exact
`replace` line to append to `go.mod` — it points `shared-lib` at a sibling
checkout on disk instead of the Git-tagged version, with no change to
`require`. Removing that line snaps resolution back to Git. Full
before/after transcript (including a live-patched local copy):
[`go-multimodule-poc`'s `docs/experiments.md#6`](https://github.com/abhi4u1947/go-multimodule-poc/blob/claude/go-module-resolution-poc-1780jc/docs/experiments.md#6-local-development-with-replace-then-removing-it).

## Everything else

All ten remaining experiments the PoC brief asked for — module path
mismatch, incorrect tags, pseudo-versions, nested-module traversal
boundaries, module identity vs. Git tags, and the exact tag ↔ module-path
mapping algorithm — live in `go-multimodule-poc` itself, since they're
about how *that* repo's modules resolve, not about this consumer:
[`docs/experiments.md`](https://github.com/abhi4u1947/go-multimodule-poc/blob/claude/go-module-resolution-poc-1780jc/docs/experiments.md).
