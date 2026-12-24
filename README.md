# Go-Ent-Features-Flags

Documentation for Ent code-generation feature flags in this project.

## How to find feature flags

Ent feature flags are **not** defined in `ent/generate.go`. That file only contains a `//go:generate` directive that invokes the Ent code generator:

```go
package ent

//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate ./schema
```

Feature flags are passed to `ent generate` via the `--feature` flag. There are three ways to discover which flags exist:

### 1. CLI help

From the project root:

```bash
go run -mod=mod entgo.io/ent/cmd/ent generate --help
```

Look for the `--feature` flag description. It accepts feature names such as `privacy`, `entql`, `sql/upsert`, etc.

### 2. Ent source code

The authoritative list lives in the Ent module cache:

```
$(go env GOMODCACHE)/entgo.io/ent@v0.14.6/entc/gen/feature.go
```

Open `feature.go` to see every registered `Feature` and its `Name`, `Stage`, and `Description`. The `AllFeatures` slice at the bottom enumerates all public flags.

### 3. Official documentation

- [Feature Flags](https://entgo.io/docs/feature-flags/)
- [Code Generation](https://entgo.io/docs/code-gen/)

## Available feature flags (ent v0.14.6)

| Flag | Stage | Default | What it enables |
|------|-------|---------|-----------------|
| [`privacy`](https://entgo.io/docs/privacy/) | Alpha | false | Privacy layer for queries and mutations |
| `intercept` | Alpha | false | Interceptors helper package |
| `entql` | Experimental | false | Dynamic runtime filtering (EntQL) |
| `namedges` | Experimental | false | Preload edges with custom names |
| `bidiedges` | Experimental | false | Two-way references when eager-loading edges |
| `schema/snapshot` | Experimental | false | Auto-solve schema merge conflicts |
| `sql/schemaconfig` | Stable | false | Alternate SQL schema names per model |
| `sql/lock` | Experimental | false | Row-level locks (`FOR UPDATE` / `FOR SHARE`) |
| `sql/modifier` | Experimental | false | Custom SQL modifiers |
| `sql/execquery` | Experimental | false | Raw SQL `ExecContext` / `QueryContext` API |
| `sql/upsert` | Experimental | false | Upsert / bulk-upsert (`ON CONFLICT`) |
| `sql/versioned-migration` | Experimental | false | Versioned migrations |
| `sql/globalid` | Experimental | false | Globally unique IDs across tables |

There is also one internal (not user-facing) flag: `sql/multischema` (Beta), enabled automatically by the storage driver.

## How to enable a flag

Add `--feature <name>` to the `//go:generate` directive in `ent/generate.go`:

```go
package ent

//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate --feature privacy --feature entql ./schema
```

You can repeat `--feature` or comma-separate names:

```go
//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate --feature privacy,entql ./schema
```

Then regenerate code:

```bash
go generate ./...
```

## Checking your installed version

The exact set of flags can vary by Ent version. Confirm what your installed build supports:

```bash
go run -mod=mod entgo.io/ent/cmd/ent generate --help
```
