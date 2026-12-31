# meta — developer guide

Status: draft. Generated for org-wide developer automation; review before converting the PR.

## Purpose

Meta-import aggregator: a single blank-import replaces manual listing of `*/use` packages in the composition root. Two profiles are provided — `core/use` for services (app + logger + ops HTTP + telemetry) and `tool/use` for CLI tools (app + logger only).

## Core types

The meta module exposes no public types or functions. It is a pure side-effect aggregator via blank-import. The two profiles are summarized below:

| Profile | Blank-imports | Scope |
| --- | --- | --- |
| `core/use` | `app/use`, `logger/use`, `ops/transport/http/use`, `telemetry/use` | Full service: runner, logger, trace provider, ops HTTP (probes, metrics) |
| `tool/use` | `app/use`, `logger/use` | Minimal tool: runner + logger; no ops HTTP or telemetry |

## Usage

Composition root — pick one blank-import:

```go
// Service (full platform defaults)
import _ "github.com/omcrgnt/meta/core/use"
```

```go
// CLI tool (minimal)
import _ "github.com/omcrgnt/meta/tool/use"
```

Idiomatic startup is the same for both profiles: blank-import meta, build a resource catalog, call `app.Run`:

```go
package main

import (
    _ "github.com/omcrgnt/meta/core/use" // or meta/tool/use
    "github.com/omcrgnt/app"
    "github.com/omcrgnt/res/unique"
)

type appResources struct {
    // user resources with ecfg tags
}

func main() {
    err := app.Run(&appResources{}, app.Pipeline{
        Registry:  unique.Global(),
        EnvPrefix: "MYAPP",
    })
    // handle err
}
```

## Rules

1. Place a single `meta/*/use` blank-import in the composition root (`main`), before any catalog construction.
2. Override platform defaults by adding `ecfg`-tagged resources to the catalog in your application.
3. For minimal applications that do not need ops or telemetry, import individual `*/use` packages instead of `meta/core/use`.
4. Import `srv-http` separately only when you need the `Server[T]` type in your catalog.

## Integration

- `core/use` transitively registers in `unique.Global`: `app/use` (`*app.App`, plus `runner/use` → `*runner.Runner`), `logger/use` (Logger + stdout Output), `telemetry/use` (trace provider), `ops/transport/http/use` (probe, metrics, ops HTTP server).
- `srv-http` is not blank-imported directly by meta; its `init` is reached transitively via `ops/transport/http` and registers `HTTPMetrics`. A separate `srv-http` import is needed only for the `Server[T]` type.
- `tool/use` omits `telemetry/use` and `ops/transport/http/use`; add them manually if a tool later needs tracing or an ops endpoint.
- Direct dependencies (`go.mod`): `omcrgnt/app v0.21.1`, `omcrgnt/logger v0.21.1`, `omcrgnt/ops v0.22.0`, `omcrgnt/telemetry v0.21.1`. Remaining omcrgnt packages (`ecfg`, `res`, `runner`, `sdi`, `srv-http`) are indirect.
