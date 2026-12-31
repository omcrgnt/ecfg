# ecfg — developer guide

Status: draft. Generated for org-wide developer automation; review before marking the PR ready.

## Purpose

Typed ENV config loading via `reflect`/`go-types`. Structs are walked to derive leaf fields,
build env keys as `PREFIX_SEGMENTS_...`, parse scalar values, and validate through
protovalidate or the `Validator` interface with Usage hints.
All environment variables are required — no defaults. The pipeline is fail-fast:
the first error stops the walk.

## Core types

| Entity | Role |
| --- | --- |
| `SetPrefix(p string)` / `SetTagKey(key string)` | set global prefix and tag key; empty string restores default |
| `Prefix() string` / `TagKey() string` | get current global prefix and tag key |
| `LoadEnv(reg *unique.Registry) error` | walk registry entries, require custom tag with segment, load all env vars |
| `CatalogSegment(sf reflect.StructField) (string, error)` | read catalog tag (default `"ecfg"`) and return segment value |
| `config.Parse[T any](opts ...Option) (*T, error)` | standalone generic parse of a struct from env |
| `config.WithPrefix(prefix string) Option` | override prefix for standalone parse |
| `DefaultPrefix = "APP"` | default prefix constant |
| `DefaultTagKey = "ecfg"` | default tag key constant |
| Sentinel errors | `ErrMissingEnv`, `ErrEmptyEnv`, `ErrDuplicateEnvKey`, `ErrIncompatibleLeaf`, `ErrEmptyUsage`, `ErrMissingUsage`, `ErrNestedBlockAtDepth1`, `ErrRootFieldKind`, `ErrMissingEcfgTag`, and others |

## Usage

### Registry mode

The spec struct is registered with a custom tag segment and is walked during `app.Bootstrap`.
The catalog field is a wire resource: its `BuildConfig()` method returns a flat spec struct
whose leaf fields are named types implementing `Usage()` and `Validate()`:

```go
type App struct {
    // wire resource field with the catalog tag
    Config MyConfig `ecfg:"SERVICE_ITEM"`
}

// wire resource method: returns flat spec struct
func (a *App) BuildConfig() (app.Materializer, error) { return &MyConfig{}, nil }

type MyConfig struct {
    MaxListLen MaxListLen `ecfg:"MAX_LIST_LEN"`
    Port       Port       `ecfg:"PORT"`
}

// named leaf types with Usage and Validate methods
type MaxListLen int
func (m MaxListLen) Usage() string { return "maximum list length" }
func (m MaxListLen) Validate() error { if m <= 0 { return errors.New("must be positive") }; return nil }

type Port int
func (p Port) Usage() string { return "server listen port" }
func (p Port) Validate() error { if p < 1 || p > 65535 { return errors.New("invalid port") }; return nil }
```

Env keys follow the pattern `<PREFIX>_<ROOTSEG>_<FIELDSEG>` where ROOTSEG is the tag value
on the catalog field and FIELDSEG is the tag value on each leaf field. Example:
tag `"SERVICE_ITEM"` on `Config` → keys `TEST_SERVICE_ITEM_MAX_LIST_LEN`, `TEST_SERVICE_ITEM_PORT`.

### Standalone mode

Parse a struct directly without the registry:

```go
cfg, err := config.Parse[MyConfig](config.WithPrefix("MYAPP"))
```

Field tags at depth 0 define struct blocks; depth 1 fields become leaves with `CamelCase` → `SNAKE_CASE` conversion (or explicit tag):

```go
type MyConfig struct {
    Database DatabaseConfig `ecfg:"DATABASE"`
}

type DatabaseConfig struct {
    DSN  DSN  `ecfg:"DB_DSN"`
    Port Port `ecfg:"PORT"`
}

type DSN string
func (d DSN) Usage() string { return "database connection string" }
func (d DSN) Validate() error { if d == "" { return errors.New("empty DSN") }; return nil }

type Port int
func (p Port) Usage() string { return "server listen port" }
func (p Port) Validate() error { if p < 1 || p > 65535 { return errors.New("invalid port") }; return nil }
```

Env keys: `MYAPP_DATABASE_DB_DSN`, `MYAPP_DATABASE_PORT`.

### Field tags and validation

Go leaf fields must be named types that implement both `Usage() string` and `Validate() error`:

```go
type TimeoutConfig struct {
    Request RequestTimeout `ecfg:"REQUEST_TIMEOUT"`
}

type RequestTimeout time.Duration
func (r RequestTimeout) Usage() string { return "request timeout" }
func (r RequestTimeout) Validate() error { if r <= 0 { return errors.New("must be positive") }; return nil }
```

Proto leaves are wrapped structs with exactly one exported field named `Value` and a `usage` option.

## Rules

1. Every leaf field must have a corresponding environment variable — missing → `ErrMissingEnv`, empty/whitespace → `ErrEmptyEnv`; there are no default values.
2. Spec structs in registry mode must be flat — struct fields at depth ≥ 1 trigger `ErrNestedBlockAtDepth1`. Proto fields are exempt from this rule.
3. A leaf type must implement both `Usage` and `Validator`; missing either → `ErrIncompatibleLeaf`; empty usage text → `ErrEmptyUsage`.
4. Proto leaf fields must be wrapped in a struct with exactly one exported field named `Value` — violation → `ErrInvalidProtoWrapper`; missing usage option → `ErrMissingUsage`.
5. Tag key defaults to `"ecfg"`; the segment value is uppercased up to the first comma.
6. Named types with `Kind() == reflect.Int64` are parsed as `time.Duration` (duration-compatible).

## Integration

- Called from `app.Bootstrap` between the fill and materialize phases.
- Pipeline: `fill → SetPrefix → LoadEnv → materialize → Merge → Transform → sdi.Resolve → (Run) Serve → runner.Runner.Run`.
- Direct dependencies (go.mod): `buf.build/go/protovalidate`, `omcrgnt/proto/gen/go`, `omcrgnt/res`, `golang.org/x/tools`, `google.golang.org/protobuf`.
- `cmd/ecfg-gen` generates `env.template` and `env.md` offline from spec structs.