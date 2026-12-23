# Go

What the plugin generates for `lang=go` (the default). Setup is in [Getting started → Go](getting-started.md#go-setup); the parameters are in [parameters.md](parameters.md).

## The handler model

Around each handler the server runs what [the standard methods](../README.md#the-standard-methods)
lists: the name's shape; List's parent, `ParentCheck` and `page_size`; Create's id,
parent, OUTPUT_ONLY clearing, REQUIRED, `ParentCheck`, `Validate`,
`BeforeCreate`, `validate_only`, `AfterCreate`; Update's mask and, with the
stored record read through the service's own Get handler, its etag,
IMMUTABLE fields, the merge, REQUIRED and `allow_missing`; Delete's and
Undelete's etag, deleted state, `allow_missing`, `force` and `validate_only`.
An Update handler receives the merged record carrying the caller's etag and
the canonical mask; handlers that write enforce the etag in the write.
Handlers return `servicex.ErrNotFound`, `ErrAlreadyExists`, `ErrConflict`
and `ErrInvalidArgument` (or errors wrapping them) for the standard
outcomes, rendered with the standard reasons (runtime-go's
[`grpc/servicex`](https://github.com/the-protobuf-project/runtime-go/tree/main/grpc/servicex)).
With `store=true` the translator also maps the repositories' reference errors.

## What it generates

For each proto package, into `<proto package path>/<go package>svc/`. The
handler model's `<service>.svc.go` holds `<S>Handlers` in place of
`<S>Repositories`; `feeds.svc.go` and `adapters.svc.go` need `store=true`:

| File | What |
|---|---|
| `<service>.svc.go` | `<S>Server` implementing the gRPC server interface; `<S>Repositories` (the store repositories it persists through); `<S>Hooks` and `Nop<S>Hooks`. |
| `register.svc.go` | `Servers` and `RegisterAll(Servers) []grpc.Option` (runtime-go): every server on gRPC, its grpc-gateway handlers and its `Serve<S>MCP`; `RegisterGRPC` for a standalone server. |
| `feeds.svc.go` | For resources with `(service.v1.event)`: CloudEvents type constants, `<R>EventType`, `<R>StateEventType`, `<R>FeedSpec(repo) events.FeedSpec[*R]`, `<R>Feed`, `<R>Watch(repo) *events.Watch[*R]` (see [Change feeds](#change-feeds)), `EventTypes()`. |
| `errors.svc.go`, `errors.svc.md` | For enums with `(service.v1.error_domain)`: `ErrorDomain`, `Reason…` constants, sentinels, `Kinds()`, `Reasons()`, `NewTranslator()`, `Retryable()`, a `New<Reason>` constructor per reason; and the Markdown table for your error reference, between `protoc-gen-service:errors` markers. |
| `adapters.svc.go` | For resources with `(service.v1.adapter)`: `EventStore` (runtime-go `events.Store`) over webhook, delivery and feed cursor repositories; `IdempotencyStore` (`idempotency.Store`) over an idempotency key repository. |

The shared runtime (options, the `problem.Translator` wiring, request
checks) is runtime-go's `grpc/servicex`, and the store helpers (feed query
translation, store errors) are runtime-go's `database/repox`. Before
service v0.4.2 each run generated its own `servicex/`; regenerating removes
it.

## Hooks and custom methods

```go
type siteHooks struct {
	directoryv1svc.NopOrganizationalUnitsHooks // implement only what you need
	orgs directory.OrganizationRepository
}

// A site must belong to a live organization.
func (h siteHooks) ValidateOrganizationalUnit(ctx context.Context, _ servicex.Op, m *directoryv1.OrganizationalUnit, paths []string) error {
	if !servicex.Touches(paths, "organization") {
		return nil
	}
	org, err := h.orgs.Get(ctx, m.GetOrganization())
	if err != nil {
		return servicex.NotFoundAs(err, "directory.acme.example/Organization", m.GetOrganization())
	}
	if org.GetDeleteTime() != nil {
		return servicex.Blocked("ORGANIZATION_DELETED", "directory.acme.example/Organization", org.GetName(),
			"organization "+org.GetName()+" is deleted", "Restore it with UndeleteOrganization")
	}
	return nil
}

// Custom methods, and replacements of standard ones: embed and define.
type calendars struct {
	*calendarv1svc.CalendarsServer
}

func (s *calendars) QueryFreeBusy(ctx context.Context, req *calendarv1.QueryFreeBusyRequest) (*calendarv1.QueryFreeBusyResponse, error) {
	out := &calendarv1.QueryFreeBusyResponse{}
	err := s.Options().Run(ctx, "Calendars", "QueryFreeBusy", func(ctx context.Context) error { /* … */ return nil })
	return out, err
}

srv := grpc.NewHybridServer(opts, append(
	directoryv1svc.RegisterAll(directoryv1svc.Servers{
		OrganizationalUnits: directoryv1svc.NewOrganizationalUnitsServer(
			directoryv1svc.OrganizationalUnitsRepositories{OrganizationalUnits: repos.OrganizationalUnits},
			siteHooks{orgs: repos.Organizations},
			servicex.WithTranslator(bookingv1svc.NewTranslator()), servicex.WithTracer(traced)),
	}),
	grpc.WithValidation())...)
```

Hooks return `*problem.Problem` values (`servicex.BadField`, `Missing`,
`Blocked`, or a generated `New<Reason>`), errors wrapping a registered
sentinel, or gRPC statuses; the server's `problem.Translator` renders them.

## The application shell

`app=<name>` also generates everything a service built over these servers
otherwise writes by hand, so that a project starts with only its business
logic to write. It never generates that logic: it provisions a typed slot
for each piece and wires whatever fills it.

| Package | What |
|---|---|
| `app/config` | `AppConfig` with only the sections the run uses (`[server]`, `[database.postgres]`, `[cache]`, `[cdn]`, `[webhooks]` with a webhook store, `[retention]` with soft-deletable resources), validated; the embedded `<name>.release.toml`, the `<name>.dev.toml` profile (from the working directory, or embedded with `<NAME>_PROFILE=dev`), then `<NAME>_SECTION__KEY` environment variables; `Layers` and `Section` for the application's own sections. |
| `app/telemetry` | The process pipeline (OTLP from `<NAME>_OTLP_ENDPOINT`), the logging helpers, `Meter`. |
| `app/database` | The shared `Connection`: Postgres with pool bounds, error translation and a quiet logger, the pool monitor, the cache provider, and `Observe` for anything that must hear every write. |
| `app/server` | `Repositories` (every repository of the run on one connection); `Translator`/`ServerOptions` (every package's error kinds, each server keeping its own domain, and the tracer); `New` (every server, with what the `Provision` gives); `Interceptors` (hints, then idempotency with an idempotency-key store); `Options`/`Register` (every package's `RegisterAll`); the hybrid server with TLS, CORS, MCP and shutdown from config; background work (webhook delivery, the soft-delete purger, the pool monitor); `NewGRPCServer` for a bufconn test. |
| `app`, `cmd/<name>` | `App` and `Main`; the command is one line. |
| `errors.md` | The error reference of every package, in one document. |

What an application provisions, over `Deps` (config, connection, repositories):

```go
func provision(d *server.Deps) (server.Provision, error) {
	return server.Provision{
		Hooks: server.Hooks{Organizations: orgHooks{repos: d.Repos}},  // around standard methods
		Logic: server.Logic{Calendars: freeBusy{repos: d.Repos}},       // custom methods: required
		Override: func(s *server.Services) server.Overrides { ... },     // replace any server
		Options:    []grpc.Option{grpc.WithUnaryInterceptors(auth)},     // the hybrid server
		Extensions: []server.Extension{caldav},                          // mounts, background, cleanup
	}, nil
}

func main() { app.Main(app.Options{Provider: provision}) }
```

Every custom method, unary or streaming, is a method of a generated
`<S>Logic` interface, run through the server's tracer and translator. A
streaming method takes grpc-go's stream (`grpc.ServerStreamingServer[Resp]`,
`grpc.ClientStreamingServer[Req, Resp]`, `grpc.BidiStreamingServer[Req, Resp]`)
whose `Context` is the traced one; an error it returns reaches the client as a
translated status. A custom method with no
`Logic` (and no override) stops the assembly at startup with the list of what
is missing; the generated `cmd/<name>` is a skeleton and opts out with
`Provision{Unimplemented: true}`, serving those as UNIMPLEMENTED.

## Change feeds

A resource with `(service.v1.event)` is read two ways from `feeds.svc.go`:

- **Webhooks, across replicas.** `<R>Feed(repo)` is an `events.Feed` for
  runtime-go's dispatcher, which reads the records themselves ordered by
  `update_time` from a stored cursor and needs an `events.Store` (the
  `(service.v1.adapter)` records). The app shell runs it under `[webhooks]`.
- **An in-process change stream.** `<R>Watch(repo)` is an `events.Watch`: a
  `repox.ChangeObserver` that hears the name of every `<R>` a repository or
  Batch on the connection commits, filters it by the resource's pattern
  (`calendars/*/events/*`) and pushes it to bounded per-subscriber queues. It
  needs no store. It is the business logic of a server-streaming Watch RPC.

```go
func provision(d *server.Deps) (server.Provision, error) {
	watch := calendarv1svc.EventWatch(d.Repos.Calendar.Events)
	d.Conn.Observe(watch) // hears every write through d.Repos
	return server.Provision{Logic: server.Logic{Activity: activity{events: d.Repos.Calendar.Events, watch: watch}}}, nil
}

func (a activity) WatchCalendar(req *activityv1.WatchCalendarRequest, stream grpc.ServerStreamingServer[activityv1.WatchCalendarResponse]) error {
	ctx := stream.Context()
	names, overflowed, cancel := a.watch.Subscribe(ctx) // 1. subscribe
	defer cancel()
	if err := a.snapshot(ctx, req.GetCalendar(), stream); err != nil { // 2. then the snapshot
		return err
	}
	for name := range names { // 3. then every change, until the client hangs up
		if overflowed() { // names were dropped: the client resubscribes
			return status.Error(codes.Unavailable, "the watch fell behind; subscribe again")
		}
		if !strings.HasPrefix(name, req.GetCalendar()+"/") { // the watch hears every calendar
			continue
		}
		u, err := a.watch.Read(ctx, name) // re-read: what is stored, u.Deleted for a delete
		if err != nil {
			return err
		}
		if err := stream.Send(toResponse(u)); err != nil {
			return err
		}
	}
	return ctx.Err()
}
```

The pattern is snapshot, then changes:

1. **Subscribe first**, then read the snapshot. A write that commits while the
   snapshot is read is delivered too, at worst twice; the other order could
   miss it.
2. **Re-read every name** with `Read`. A name is reported after a commit
   whether or not it succeeded, so the stream sends what is stored and is
   never told about a write that did not land. A soft delete reads as
   `Deleted` with the record, a hard delete or purge as `Deleted` without one.
   A repeat is the same record again; compare etags to drop it.
3. **Check `overflowed()` after each receive.** A full queue drops names rather
   than block the writer, and `overflowed()` reports that once. End the
   stream then: the client subscribes again and replaces what it holds with
   the new snapshot. (Resending the snapshot on the open stream works only if
   the client knows it replaces its state: a list of live records cannot tell
   it about a delete it missed.)

**A Watch is single-process.** It hears only the writes made through this
process's connection: not another replica's, and not SQL run beside the
repositories. Behind a load balancer with several replicas, a client
subscribed to one replica does not see writes that land on another. Until
runtime-go has a poll-based catch-up over `update_time`, run a service that
streams changes as one replica, or use the webhook feed, which reads the
records and has no such limit. `examples/integration/watch_test.go` serves
`WatchCalendar` this way end to end. The Rust target generates the feeds but
no watch.

