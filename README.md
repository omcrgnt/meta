# meta

Org meta-imports for omcrgnt applications and tools.

## core/use

Standard service platform bundle — one blank import at the composition root:

```go
import _ "github.com/omcrgnt/meta/core/use"
```

Registers (via transitive `*/use` init):

| Package | Defaults |
|---------|----------|
| `app/use` | `*app.App`, `*runner.Runner` |
| `logger/use` | log + stdout |
| `telemetry/use` | trace |
| `ops/transport/http/use` | probe actuator, metrics platform, ops HTTP handler/server |

`srv-http` is not included — import it for `Server[T]` catalog fields; `HTTPMetrics` registers via package `init`.

## tool/use

Tool platform bundle — one blank import at the tool composition root:

```go
import _ "github.com/omcrgnt/meta/tool/use"
```

Registers `app/use` and `logger/use`. Telemetry and ops HTTP are omitted: a tool does not export traces by default and does not bind `:8080`. Add `telemetry/use` in the tool `main` when traces are needed.

A tool keeps the same composition idiom as a service: `_appResources` catalog, `app.Run` or `app.Bootstrap`, blank-import `tool/use`.

## When not to use

Minimal apps without ops or telemetry: import individual `*/use` packages instead of meta.

## Overrides

Platform defaults are replaceable via AppResources catalog + ecfg tags. Do not fork meta for app-specific config.
