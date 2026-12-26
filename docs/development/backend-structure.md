# Backend module structure

[Gin routes](../../internal/servants/web/routes.go) connect the HTTP layer to handlers, application modules and GORM-backed adapters. See the [development guide](../development.md#adding-or-changing-an-api) for route registration and authorization checks.

```mermaid
flowchart TD
    Routes[Centralized route table] --> Handlers[servants]
    Routes --> HTTP[transport/httpx]
    Requests[model/web request types] --> HTTP
    Handlers --> Compose[servants/base composition]
    Compose --> Views[application/content]
    Compose --> Index[application/searchindex]
    Compose --> DAO[dao adapter selection]
    DAO --> Community[application/community]
    DAO --> Columns[application/columnindex]
    Columns --> ColumnStore[Injected public article store]
    Columns --> ColumnWriter[Injected Meilisearch adapter]
    Columns --> ColumnLock[Injected instance lock]
    Views --> Store[Injected persistence adapter]
    Index --> Store
    Index --> Writer[Injected search writer]
    Index --> Lock[Injected job lock]
    Servers[service HTTP composition] --> Routes
```

## Module responsibilities

| Module | Interface and responsibility | Verification surface |
| --- | --- | --- |
| `internal/service` | Shared HTTP engine policy and address-based server composition. The first registration at an address owns the engine and timeout policy; later registrations reuse it. | Route requests, routing errors, cross-origin headers, and shared-address routing. |
| `internal/transport/httpx` | Binding, authenticated request context, pagination hydration, and response rendering. `New(sentryEnabled)` selects the existing binding behavior. It does not initialize persistence. | Binding and rendering through `Servant`, with and without Sentry. |
| `internal/application/community` | Feed selection, ranking, feedback and points rules. The DAO supplies request-scoped reads and transaction handling. | In-memory tests of ranking and point calculations. |
| `internal/application/content` | Content assembly, viewer enrichment, and the shared post read policy. `New(store)` accepts only the persistence operations this module needs. | `Views` methods with an in-memory adapter, including both post representations, roles, following, guests, and failures. |
| `internal/application/searchindex` | `Put`, `Sync`, and `Delete` hide text projection, full-sync paging, and locking. `Put` enforces the shared search moderation/visibility allowlist on writes (`Indexable`), and search adapters use `SearchResultAllowed` on read hits. `New(store, writer, lock)` accepts the three internal seams. | Single deletion, nil inputs, single and full indexing, paging, repeated runs, errors, cancellation, and batched stale-document cleanup with in-memory adapters. |
| `internal/application/columnindex` | `Sync` and `Search` coordinate public article reconciliation, revision validation, and SQL fallback. `New(store, writer, lock)` accepts adapters selected in `jinzhu.NewDataService`. | In-memory tests for disabled/unavailable search, capped/empty/stale hits, rebuilding, writes, deletion, and recovery. |
| `internal/servants/base` | Composes these capabilities using the existing production adapters, and schedules search work through the existing event manager. | Compilation of existing handlers and the constraint build tag. |
| `internal/model/joint` | Owns the shared JSON pagination envelope. Request and response types no longer import application composition to describe pagination. | Existing response conversion and HTTP envelope tests. |

## Interface contracts

`Views` retains existing in-place enrichment and the distinction between a guest
ID (`-1`) and a logged-in viewer. Raw post visibility is used for authorization;
formatted visibility conversion keeps its existing behavior. No role, moderation,
or following rule is changed by extracting the module.

`searchindex.Sync` uses pages of 1,000 posts and the total returned by the first
page, as before. This is a page-count snapshot, not a transactional database
snapshot: concurrent modifications can still change which rows are returned.
The production writer queues writes, so success means writer acceptance rather
than a guarantee that a remote index is already updated. Store queries partition
persisted rows by `Indexable`: the eligible query returns only non-deleted
searchable rows, and the cleanup query returns every other row, including
soft-deleted posts. Before writing eligible posts, `Sync` enumerates those
cleanup rows—pending, rejected, private/friend, reserved, hidden, or
soft-deleted—and removes their documents in one batched delete per page so
stale entries do not survive a full sync. The searchable visibility allowlist is
`{following, public}` plus `audit_status=approved`; friend follows the legacy
private policy and reserved values are never searchable. Upgrading an existing
Meili index to filter on `audit_status` therefore requires one `SyncSearchIndex`
run: legacy documents lack the attribute until rewritten, and stale ineligible
documents are removed by that same pass. Startup upgrades only missing
filterable attributes and preserves operator-customized searchable and sortable
settings.

An acquired full-sync lock is released on success, failure, or cancellation.
Unlike the former loop, projection failures terminate the job instead of retrying
the same page indefinitely. Store and writer failures are returned to the event
manager; single-post events also return write failures. There is no automatic
retry or rollback of documents already accepted by the writer. Cancellation is
observed between pages; cancellation cannot interrupt a persistence or writer
operation whose existing interface has no context parameter.

`columnindex` owns readiness per composed instance. Publishing and review share
that instance and its injected lock; there is no global index state. Its store
projects only current public articles from PostgreSQL, and its writer owns HTTP,
index settings, and task completion. Initial use rebuilds the independent index.
Failed writes and stale visibility/revisions invalidate readiness so the next
operation rebuilds it. Disabled or unavailable search, empty results, and results
at the 1,000-hit ceiling select the existing SQL keyword query. A database read
failure during synchronization returns an error instead of deleting a document.
The HTTP client timeout and feature/config selection live at composition; tests
exercise reconciliation without importing configuration, GORM, or HTTP.

`httpx.Servant.BindJson` deliberately retains the existing generic `ShouldBind`
behavior, including form binding. Sentry error-detail behavior and successful
request hydration retain their existing contracts. Pagination still reads the
existing bootstrap config through `pkg/app`; the module does not require a
configuration file merely to be imported.

## Extending the structure

Keep shared business behavior in an application module and inject its actual
backing adapters at composition. HTTP handlers should map requests to that
module's interface and render results. Introduce a seam where production and
verification actually need different adapters, rather than wrapping every
function in a new interface.

The existing `core/ms` types still alias GORM record types, and most feature
handlers still use the aggregate `core.DataService`. The application modules
introduced here narrow their own dependencies without pretending that the
entire backend is persistence-independent. These are existing constraints, not
a newly introduced compatibility layer or a second framework.

## Checks

A clean checkout includes `web/dist/.gitkeep` for compilation. Build the [selected client](../INSTALL.md#run-from-source) before testing the UI.

```sh
go build ./...
go test ./...
go build -tags 'migration,embed,constraint' ./...
go test -race ./internal/application/... ./internal/transport/... ./internal/service
```

Use the Go version from [go.mod](../../go.mod) and the golangci-lint version in [CI](../../.github/workflows/ci.yml). See [development checks](../development.md#build-verification-before-a-pr) for lint and integration prerequisites.
