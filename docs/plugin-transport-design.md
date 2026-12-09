# Plugin Transport Design: stdio vs go-plugin

Working notes comparing the two candidate transports for Shogun's plugin system.
Scope: Go-first plugin authors, multi-language deferred but not ruled out.
Criteria: robustness, author DX.

## Shared premise

Both approaches assume the same authoring surface, so that DX is decided by the SDK and not by the transport:

```go
type Deploy struct{}

func (p *Deploy) Start(ctx context.Context, cfg Config) error            { return nil }
func (p *Deploy) Run(ctx context.Context, req Request) (Response, error)  { return Response{}, nil }
func (p *Deploy) Close() error                                           { return nil }

func main() { plugin.Serve(&Deploy{}) }
```

`plugin.Serve` owns the transport. Plugin authors never see protobuf, sockets, handshakes, or framing. Everything below is what **Shogun maintainers** write inside that SDK, and what operators inherit.

---

## Approach A: hand-rolled stdio / unix socket + JSON

Host spawns the plugin binary, passes the endpoint (path via argv/env), sends JSON frames, reads JSON frames back.

### Major points

- Transport: unix socket or dedicated fd (e.g. fd 3) for data; stdout/stderr left free for logs.
- Framing: JSON frames with an explicit type field (`log`, `done`, `ping`, `shutdown`).
- Cancellation: context expiry kills the process (process group, not just the child).
- Concurrency: one in-flight call per process; scale by spawning per call or by pooling with a semaphore map.
- Liveness: process signal check, plus an optional application-level ping.
- Version negotiation: a `protocol` integer in the first frame, validated by the SDK.
- Dependencies: none added.

### Pros

- No new dependencies; `go build` stays clean, cross-compilation unaffected.
- Full control over the shutdown sequence: shutdown frame -> grace window -> SIGTERM -> grace -> SIGKILL.
- Hand-testable: `echo '{"action":"x"}' | ./myplugin`.
- No gRPC knowledge required from authors, and no mature gRPC library required from a new language.
- Simple enough to audit end to end.

### Cons

- Shogun owns every framing bug (partial reads, EOF races, backpressure, process-exit races). These are the bugs go-plugin has already paid for.
- No multiplexing; concurrency requires spawn-per-call or a bespoke pool.
- No host callbacks without inventing request correlation.
- JSON schema evolution is manual forever (field deprecation, backwards compatibility).
- Forced fd 3 is awkward in Java/.NET; the portable version of the same design is a unix socket.

### Concerns to keep in mind

- **Never use stdout for protocol data.** A stray `fmt.Println` corrupts the stream irrecoverably. Use a socket or dedicated fd.
- **`exec.CommandContext` kills only the direct child.** Set `SysProcAttr{Setpgid: true}` and signal the process group, or plugins that spawn `docker`/`git` leak grandchildren.
- **Do not inherit `os.Environ()`.** `config.yaml` holds the git deploy key and DB credentials; pass an explicit environment plus the resolved values the plugin needs.
- **Health checking is a pool tax.** It only exists because processes are reused. With spawn-per-call, `Wait()` already tells you the outcome.
- **Graceful shutdown does not cover the deadline case.** A plugin that ignored a cancelled call will usually ignore the shutdown frame. Both paths need their own terminate ladder.
- **Stale process reaping is manual**, same as go-plugin. No advantage is avoided here.

---

## Approach B: hashicorp/go-plugin + gRPC

Plugin is a gRPC server behind a subprocess handshake; host uses `plugin.Client` to launch, negociate, and dispense an interface implementation.

### Major points

- Transport: subprocess prints a one-line handshake to stdout (`1|3|unix|/path/to/socket|grpc`), RPC runs over a unix socket.
- Authoring: SDK wraps the author's struct in a generated gRPC client/server pair; `plugin.Serve` emits the handshake, registers the mandatory gRPC health service, and serves.
- Cancellation: per-call `context.WithTimeout`; the plugin's server-side `ctx` is cancelled. `StartTimeout` covers startup only.
- Concurrency: gRPC plugins serve **singletons** — one instance behind many concurrent calls, multiplexed over HTTP/2.
- Health: `Client().Ping()` on the auto-registered `plugin` health service.
- Versioning: `HandshakeConfig.ProtocolVersion` plus `VersionedPlugins map[int]PluginSet`.
- Dependencies: grpc-go, go-hclog, yamux, protobuf (grpc-go and x/net largely already present transitively via gin).

### Pros

- Framing and process lifecycle are battle-tested across Terraform, Vault, Nomad, Packer, Boundary, Waypoint.
- Generated stubs: authors write Go, not transport code; same story for other gRPC languages.
- Multiplexing enables stateful/cold-boot plugin pools without rebuilding a mux.
- Host callbacks available via the brokers.
- Typed deadline errors (`DEADLINE_EXCEEDED`) distinguish slow from crashed, and the process survives.
- Schema evolution via protobuf field numbers.
- `SecureConfig` checksums and `AutoMTLS` exist if third-party binaries ever matter.
- Interceptors give structured logging / tracing for free.

### Cons

- Adds `go mod` surface and `protoc`-shaped build steps.
- Opaque to debug by hand (handshake line, magic cookie, socket, brokers).
- **Singleton plugins push thread-safety onto the author.** N concurrent calls hit the same struct; this is a DX regression versus spawn-per-call and resists mitigation (serializing in the SDK cancels the multiplexing benefit).
- `Client` is one-shot: it cannot be `Start()`ed twice, even after `Kill()`. Pool entries are `*plugin.Client` and are rebuilt, never revived.
- No per-call deadline on the netrpc path; gRPC only. Do not expose netrpc publicly.
- mTLS over a local socket and `SecureConfig` are mostly redundant/diy-cheap; don't count them as decisive.
- `Reattach` and multiplexing are capabilities, not optimizations — don't adopt the tool for them if no plugin needs them.

### Concerns to keep in mind

- **`DEADLINE_EXCEEDED` cancels the call, not the process.** go-plugin kills nothing for you; a wedged plugin keeps answering `Ping()` while `Run` is stuck. This is the worst failure mode because the pool keeps handing it work.
- **Poison the pool entry on deadline**, don't kill on one slow call: increment a `callsSinceSuccess` counter, discard the entry after a threshold, let cold-boot rebuild.
- **Add a stall watchdog.** If `entry.inflight` has not changed for N minutes, `Kill()` and discard. Call-level accounting is needed; `Ping()` cannot see this.
- **Decide the concurrency contract explicitly.** Either hand authors a locked handle or document "your plugin must be reentrant". Silence here produces subtle data races in third-party plugins.
- **Wire `CleanupClients()` before exit.** Shogun currently blocks on `<-make(chan struct{})` with graceful shutdown still a TODO, so signal handling has to land first or plugins leak on shutdown.
- **Netrpc requires gob registration and is Go-only.** Opt in to gRPC only, using `AllowedProtocols`.
- **Fresh `plugin.Client` per boot**, `Start()` once, dispense once, cache the interface in the pool entry.

---

## Side-by-side

| | stdio / socket | go-plugin + gRPC |
|---|---|---|
| Transport | unix socket, JSON frames | unix socket, HTTP/2 |
| What Shogun writes | framing (~200 lines) | proto + adapter (~150 lines) |
| New dependencies | none | grpc-go, hclog, yamux, protobuf |
| Author toolchain | any language, no gRPC lib | Go, or any gRPC language |
| Cancellation | kill the process | per-call ctx deadline, process survives |
| Stale process reaping | manual | manual (go-plugin kills nothing) |
| Granular shutdown ladder | owned by Shogun | not provided (`Kill()` is abrupt) |
| Liveness | signal check + optional ping | `Ping()` free |
| Concurrency | spawn-per-call or bespoke pool | singleton, multiplexed |
| Thread-safety burden | none on author | on author |
| Host callbacks | invent correlation | brokers |
| Schema evolution | manual | protobuf |
| Debug by hand | easy | opaque |
| Health semantics | Shogun-defined | infra-only, not app state |

---

## Discussion

1. **Deadline and shutdown are separable problems.** Both approaches cancel; neither terminates for you. The terminate ladder (grace -> SIGTERM -> grace -> SIGKILL, process group) has to be written by Shogun in either case, so it is not a differentiator. What differs is that gRPC gives typed deadline errors and cancellation propagation for free, while stdio gives a cleaner seam for a graceful shutdown frame.

2. **The singleton vs spawn-per-call choice is the real DX fork.** go-plugin trades author simplicity for operator capability: one process serves many concurrent calls, so plugins must be reentrant. stdio with spawn-per-call keeps author code single-threaded at the cost of losing multiplexing. This is the one place stdio's DX is genuinely better, and it cannot be fixed from inside the SDK without discarding the multiplexing benefit.

3. **Health checking is a pool tax, not a transport feature.** It exists only because processes are reused. Under spawn-per-call, exit status answers the question. Under pooling, both approaches need application-level accounting (`Ping` for go-plugin, a `ping` frame for stdio) plus a stall watchdog, because infra health and app health diverge.

4. **The stdio failures are Shogun's bugs; the go-plugin failures are framework bugs.** This is a genuine trade, not a rhetorical one. It depends on whether the team would rather own ~200 lines of transport code or an unfamiliar dependency and its upgrade cadence.

5. **"Cross-language" favors go-plugin, contrary to first instinct.** Every language has a maintained gRPC library with generated stubs; hand-written socket framing has to be reimplemented correctly per language and is painful in Java/.NET. For a multi-language goal, gRPC is better DX, not worse.

---

## Recommendation

Ship **go-plugin behind the `plugin.Runner` interface**, given the stated criteria of robustness and author DX and the acceptance of the dependency cost.

```go
// internal/plugin/runner.go — the stable contract
type Runner interface {
    Run(ctx context.Context, req Request) (Response, error)
}

// internal/plugin/goplugin.go — v1 implementation
// internal/plugin/stdio.go    — fallback implementation, same contract
```

Rationale against the stated criteria:

- **Robustness:** battle-tested framing and lifecycle beats hand-rolled framing; generated stubs eliminate a whole class of author error.
- **Author DX:** authors write three methods and run `go build`; the SDK hides gRPC entirely.

Accepted costs: new dependencies, `protoc`-shaped build steps, opaque manual debugging, and the singleton thread-safety contract that must be documented.

Keep the interface narrow so the choice stays reversible. `stdio.go` remains available for single-threaded plugin authors, offline/air-gapped builds, or languages without gRPC, and can be swapped without touching call sites.

### Non-negotiable regardless of transport

- A pool reaper, not just a health probe: deadline and idle detection both need call-level accounting.
- A terminate ladder with a grace window before SIGKILL, signaled to the process group.
- An explicit, documented concurrency contract for plugin authors.
- `CleanupClients()` / `Close()` wired into a shutdown path that does not yet exist in the server.
