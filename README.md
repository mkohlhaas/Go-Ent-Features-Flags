# Go-Ent-Features-Flags

Documentation for Ent code-generation feature flags in this project.

## About this project

This repository is a working example of the Ent **`privacy`** feature flag. It demonstrates how to:

1. Enable the `--feature privacy` flag in `ent/generate.go` so the privacy layer is generated.
2. Define a `User` schema with a privacy policy (`ent/schema/user.go`).
3. Implement viewer context (`ent/viewer/viewer.go`) and privacy rules (`ent/rule/rule.go`).
4. Exercise the privacy rules at runtime via `main.go`.

See `main.go` for a runnable demo mirroring the [ent privacy admin example](https://github.com/ent/ent/blob/master/examples/privacyadmin/example_test.go).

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

### Feature flag stages

| Stage | Meaning |
|-------|---------|
| **Experimental** | In development, actively being tested in the integration environment. |
| **Alpha** | Initial development finished, tested on the Ent team's infra, but breaking changes to the API are expected. |
| **Beta** | Added to the entgo.io documentation; no breaking changes are expected. |
| **Stable** | Running for a while on Ent infra; considered production-ready. |

The stage is informational — it reflects API stability guarantees, not whether the feature works. For example, `privacy` is **Alpha** because its public API may still change before reaching Beta/Stable, even though it works correctly (as shown by `main.go`).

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

This project already has `--feature privacy` enabled in `ent/generate.go`.

## Walkthrough: `main.go`

`main.go` at the repo root runs through the privacy lifecycle:

1. Opens an in-memory SQLite database and runs `client.Schema.Create(ctx)`.
2. Creates a `User` with no viewer context → **denied** (`rule.DenyIfNoViewer()`).
3. Creates a `User` with `viewer.Admin` → **allowed** (`rule.AllowIfAdmin()`).
4. Creates a `User` with `viewer.View` only → **denied** (falls through to `AlwaysDenyRule()`).
5. Queries users with all three contexts → **allowed** (`AlwaysAllowRule()`).
6. Creates a `User` with `privacy.DecisionContext(ctx, privacy.Allow)` → **allowed** (bypasses rules).

Run it:

```bash
go run .
```

Expected output:

```
create without viewer: denied (expected)
create with admin: allowed (expected)
create with view-only: denied (expected)
query count: 1
query count: 1
query count: 1
create with privacy.Allow: allowed (expected)
```

## Checking your installed version

The exact set of flags can vary by Ent version. Confirm what your installed build supports:

```bash
go run -mod=mod entgo.io/ent/cmd/ent generate --help
```
