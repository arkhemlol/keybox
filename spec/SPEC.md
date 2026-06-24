# SPEC.md
_Lightweight, fast, headless agent to manage secrets for your apps on the same host and user._
## 1. Purpose

This document defines a Linux secret agent that stores application secrets in kernel keyrings via the [arkhemlol/keyctl](https://github.com/arkhemlol/keyctl) Go library, exposes a transport-abstracted local IPC API, supports Docker-native deployment, supports optional encrypted persistence across restarts, and provides a client library plus CLI for applications and operators.

The agent is designed for the model:

- one host
- one agent
- multiple applications
- one UNIX user per deployment boundary, with per-application logical isolation inside the agent

## 2. Summary description

### 2.1 Agent

The agent is a foreground process that:

- restores its runtime state at startup
- binds a local transport endpoint
- authenticates local clients by peer credentials and protocol identity
- stores runtime secrets only in kernel keyrings. The agent doesn't maintain a long-lived plaintext secret cache in its own heap
- optionally persists an encrypted checkpoint between restarts
- supports key renewal for expiring credentials
- supports controlled lock/unlock and graceful shutdown

### 2.2 Client library

The client library is a thin Go wrapper over the IPC protocol. It is responsible for:

- endpoint discovery
- handshake
- request framing
- response parsing
- optional retry on transient transport failure
- no secret storage beyond request scope unless explicitly configured by the application

### 2.3 CLI

The CLI is a human/operator front-end over the same client API. It is responsible for:

- listing app namespaces and keys
- putting, reading, deleting, renewing, locking, unlocking, and retiring secrets
- interacting with interactive prompts when unlock is required
- printing tree-formatted inventory views

### 2.4 Naming

- repo: `keybox`
- CLI: `keybox`
- daemon: `keyboxd`
- client: `github.com/arkhemlol/keybox/client`

## 3. High-level considerations

1. The implementation MUST use the [arkhemlol/keyctl](https://github.com/arkhemlol/keyctl) API as the backend key management layer and cover ALL publicly available methods, which library exposes. Any other functionality MUST come from go standard library. There are two exceptions: passphrase (see [3.10](#3_10)), testing and benchmarking libraries could be third-party.
2. The implementation MUST preserve secrets only in kernel keyrings during normal operation.
3. The implementation MUST support automatic recovery after daemon or container restart.
4. The implementation MUST NOT store plaintext secrets on disk.
5. The implementation MUST support a configurable runtime keyring backend. All possible keyring variants are from [arkhemlol/keyctl](https://github.com/arkhemlol/keyctl). Default: `user` keyring.
6. The IPC protocol MUST remain a compact versioned binary schema with explicit length validation.
7. The implementation MUST support bounded concurrency and backpressure. It MUST NOT rely on an unbounded in-memory request queue. The agent MUST use goroutine-per-connection bounded by a configurable counting semaphore (default capacity chosen by implementor, e.g. 64). When all semaphore slots are occupied, new connections block at accept until a slot is freed, providing natural backpressure. There are two distinct buffer layers:
   - **Transport layer**: The client library MUST use buffered I/O (`bufio.Writer`) to coalesce small writes into fewer syscalls. The agent MUST use buffered I/O (`bufio.Reader`/`bufio.Writer`) on each connection.
   - **Storage layer**: The keyctl adapter MUST use the streaming `Flusher` API (`CreateWriter`/`NewWriter`) for key write operations and the `io.Reader` API (`OpenReader`/`NewReader`) for key read operations from [arkhemlol/keyctl](https://github.com/arkhemlol/keyctl), rather than lower-level calls. This avoids duplicating buffer logic already provided by the library.
8. The implementation MUST support TTL for expiring keys and renewal for rotated credentials.
9. The implementation MUST support Docker-native operation with a minimal final image.
10. <a id="3_10"></a> If passphrase-based encryption mode is enabled, use [Argon2id](https://pkg.go.dev/golang.org/x/crypto/argon2#IDKey) with the settings suitable for interactive (terminal) environment. Also try to support non interactive environment. Use [chacha20poly1305](https://pkg.go.dev/golang.org/x/crypto/chacha20poly1305) (AEAD) for envelope encryption if needed. A unique nonce MUST be generated for every encryption operation.
11. The transport layer MUST be abstracted behind a small internal interface so that Unix sockets remain the default implementation while TCP can be added later with minimal code churn.
13. When in Docker-native deployment the implementaion MUST use mounted Unix sockets, not TCP, which Docker uses. A Unix socket can be mounted into cooperating containers through a shared host path or volume.
14. For structural logging implementor MUST use `log/slog` package from Go's standard library.

## 4. Terms

- **Agent**: the daemon process managing secret storage.
- **App**: a logical application namespace identified by app-id.
- **Secret pair**: a key-value pair inside an app namespace.
- **Secret key**: a named secret value inside an app namespace.
- **Runtime store**: live kernel keyrings.
- **Checkpoint**: encrypted persistent snapshot written only between restarts.
- **Master key**: the key used to encrypt/decrypt the checkpoint snapshot in automatic mode.
- **Passphrase mode**: optional mode where human input unlocks the checkpoint snapshot.
- **Automatic mode**: default mode where a machine-bound master key file unlocks the checkpoint snapshot automatically.
- **Unlock**: the process of making the agent able to restore or serve secrets.
- **Lock**: the process of making the agent refuse secret operations and clear volatile state.
- **Transport**: the underlying local IPC mechanism, abstracted as `unix` and optionally `tcp` later.

---

# WORKFLOW SPECIFICATIONS

> The formal state machine model is in [spec.tla](./spec/spec.tla) (verified by TLC model checker). This document provides implementation requirements and details not captured in the formal model.

## 5. Startup and recovery

### 5.1 Name
Startup, recovery, checkpoint removal, and process supervision workflow

### 5.2 Description
This workflow covers process start, configuration loading, master-key acquisition, checkpoint restore, keyring reconstruction, checkpoint removal (automatic mode), endpoint binding, readiness publication, and process supervision (systemd / container runtime).

The agent MUST restore its runtime state before it becomes ready to serve clients. In automatic mode, the checkpoint is removed from disk once restore completes and the system is not restarting. The agent runs in the foreground; `Type=notify` is the preferred systemd integration mode.

### 5.3 Requirements

1. The agent MUST load configuration before any secret operation.
2. The agent MUST resolve the runtime keyring backend before restore:
   - user keyring by default
   - session keyring when configured
   - group keyring when configured and available
3. The agent MUST resolve the persistence mode:
   - automatic mode by default
   - passphrase mode when explicitly configured
4. The agent MUST restore the checkpoint snapshot only if one exists.
5. The agent MUST remove the checkpoint snapshot when the live keyring exists, has latest data from checkpoint, and the server isn't restarting.
6. The agent MUST fail closed if a snapshot exists but cannot be decrypted.
7. The agent MUST recreate app keyrings before restoring their keys.
8. The agent MUST populate kernel keyrings before marking the endpoint ready.
9. The agent MUST emit readiness only after restore is complete and the endpoint is bound.
10. The agent MUST support empty-state startup with no snapshot present.
11. The agent MUST make restoration idempotent.
12. The agent MUST zeroize temporary restore buffers after use.
13. The agent MUST not persist plaintext secret values during startup.
14. When agent is in automatic mode the snapshot MUST be loaded into live keyring immediately upon availability.
15. The snapshot MUST be removed from disk in automatic mode when keyring is available AND snapshot data loaded into keyring AND system isn't restarting.
16. The agent MUST support foreground mode.
17. The agent MUST support readiness notification after restore.
18. The agent MUST not require a PID file for correctness.
19. The agent MUST not require double-fork daemonization.
20. The agent MUST bind and restore before announcing readiness.
21. The agent MUST support clean restart under supervision.
22. The agent MUST provide a minimal systemd unit recommendation.
23. The agent MUST provide a minimal container entrypoint recommendation.

> Formal model: see `spec.tla` actions `StartWithCheckpoint` through `BindAndReady`, plus `Crash`.

### 5.4 Tests

See Appendix A: [W5-TestStartupWithEmptyState](#W5-TestStartupWithEmptyState), [W5-TestStartupRestoresSnapshot](#W5-TestStartupRestoresSnapshot), [W5-TestStartupBlocksUntilUnlock](#W5-TestStartupBlocksUntilUnlock), [W5-TestStartupFailsOnBadSnapshot](#W5-TestStartupFailsOnBadSnapshot), [W5-TestStartupPublishesReadyAfterRestore](#W5-TestStartupPublishesReadyAfterRestore), [W5-TestStartupUsesConfiguredKeyringBackend](#W5-TestStartupUsesConfiguredKeyringBackend), [W5-TestCheckpointRemoved](#W5-TestCheckpointRemoved), [W5-TestForegroundModeNoDaemonize](#W5-TestForegroundModeNoDaemonize), [W5-TestSystemdReadyAfterRestore](#W5-TestSystemdReadyAfterRestore), [W5-TestRestartRebindsEndpoint](#W5-TestRestartRebindsEndpoint), [W5-TestSystemdUnitConfigMinimal](#W5-TestSystemdUnitConfigMinimal), [W5-TestDockerReadyAfterRestore](#W5-TestDockerReadyAfterRestore), [W5-TestDockerRestartRebindsEndpoint](#W5-TestDockerRestartRebindsEndpoint), [W5-TestDockerClientRestartUsesEndpoint](#W5-TestDockerClientRestartUsesEndpoint).

---

## 6. Client operations

### 6.1 Name
Transport, secret operations, renewal, and TTL management workflow

### 6.2 Description
This workflow covers client connection lifecycle (endpoint discovery, handshake, peer credential validation), steady-state secret operations (SET, GET, UNLINK, MOVE, LIST, INFO), key renewal, TTL management, and WatchRenew.

The default transport is a Unix domain socket, abstracted so a future TCP transport can reuse the same protocol. The agent uses kernel keyrings as the live secret store with no separate long-lived cache.

The client library serializes write operations (SET, MOVE, UNLINK, RENEW) — at most one write in-flight per client — while concurrent reads (GET, INFO, LIST) are allowed. This matches the `InflightBounded` and `ConcurrencyBound` invariants in the formal model.

### 6.3 Requirements

**Transport and handshake:**

1. The agent MUST expose a stable default endpoint.
2. The endpoint MUST be configurable by environment and by CLI flags.
3. The configuration format SHOULD support URI-like values such as `unix:/path/to.sock` and future `tcp:host:port`.
4. The client library MUST support endpoint discovery in this order:
   - explicit option
   - environment variable
   - default path
5. The agent MUST validate peer credentials on connect for Unix transport. It must use `SO_PEERCRED` with the `sys/unix` (prefer) or/and `syscall` package from the standard library. There must be a stub for future possible TCP implementation.
6. The agent MUST reject unauthorized peers before processing any request.
7. The first application message MUST be a handshake.
8. The handshake MUST include:
   - protocol version
   - app-id (autogenerated when app uses client library)
   - client capability flags
9. Capability flags is a bitwise mask (implementor must choose reasonable size), covering the following flags:
   - Environment is DOCKER or LINUX // whether the app ran from Docker or from OS (Linux); This field must reserve more bits for possible additional future environments (PODMAN, SWARM, KUBERNETES)
   - client using UNIX_SOCKET or TCP_SOCKET
   - HAS_CLOUD_RENEWAL // whether client has some cloud services which needs automatic renewal
   - reserve some bits to maybe add capabilities later. Unused bits MUST be zeroed explicitly upon receive. The size of the handshake struct and bitmask is well-defined (chosen by implementor)
10. The agent MUST create or open the app namespace during handshake.
11. The agent MUST refuse an unknown protocol version.
12. The agent MUST validate correctness of the protocol during handshake request and refuse if it is not correct.
13. The agent MUST keep the socket permissions restricted to the owning user.
14. The transport abstraction MUST remain small and centered on `net.Conn`/`net.Listener` semantics.

**Secret operations:**

15. SET MUST create or update a named secret in the target app namespace.
16. GET MUST read a named secret from the target app namespace.
17. DELETE MUST remove a named secret from the target app namespace.
18. INFO MUST provide key's info (used mostly to determine ttl).
19. LIST MUST enumerate app namespaces and their keys in tree form.
20. The agent MUST map app-id to a dedicated keyring namespace.
21. The agent MUST keep one logical level of nesting:
    - backend root
    - app keyring
    - keys
22. There can be keys which are moved between the apps (keyrings). Or which belong to several apps simultaneously. The API surface mirrors one from [arkhemlol/keyctl](https://github.com/arkhemlol/keyctl). Implementor MUST ensure no unnecessary duplication of functionality between keyctl library, the agent, cli, client is occured. The agent doesn't track moved, unlinked keys himself, since these functions are already provided in the keyctl library. Still, moved/unlinked keys cannot appear in the app it was moved from, and must ensure there's no hanging keys, keyrings (apps), etc.
23. The agent MUST use raw bytes as secret payloads.
24. The agent MUST bound request sizes and reject oversized frames.
25. The maximum allowed key name length MUST be 255 bytes. The maximum allowed secret value length MUST be 32768 bytes (32 KiB). The maximum IPC frame size MUST be derived from these limits plus the fixed protocol overhead and MUST be enforced by the parser. The handshake frame size MUST be a fixed, well-defined size chosen by the implementor. All size limits MUST be defined as named constants in the protocol package.
26. The agent MUST zeroize temporary payload buffers after write or read completion.
27. The agent MUST not log secret values.
28. The client library MUST support context timeout for each request.
29. The CLI MUST not echo secret values unless explicitly requested by the user and only through secure output paths (secure terminal).
30. The CLI list operation MUST print a tree-style inventory of apps and keys.

**Renewal and TTL:**

31. The agent MUST support TTL on keys. It relies on a backend renewal mechanism in [arkhemlol/keyctl](https://github.com/arkhemlol/keyctl).
32. The agent MUST treat renewal as a first-class operation.
33. The agent MUST preserve app and key identity across renewal.
34. The agent MUST update the persistence checkpoint if it exists according to the configured checkpoint policy.
35. The agent MUST fail renewal if the target key does not exist and creation is not permitted.
36. The agent MUST expose renewal through both client library and CLI.
37. The agent MUST support renewal examples in documentation for common cloud credential patterns.
38. The agent MUST not require restart to renew a key.
39. The agent MUST support automatic renewal initiated by the application.
40. The client library MUST support WatchRenew: a registration that takes a key, a renewal callback (`RenewFunc`), and options including TTL and a pre-expiry margin.
41. The client library MUST run a background goroutine per watched key that calls the renewal callback before the TTL expires and sends the resulting value to the agent as a Renew request.
42. The client library MUST support cancellation of a watched renewal via context cancellation or an explicit stop.
43. The client library MUST surface callback errors to the application (e.g., via an error channel or a callback).
44. The agent MUST NOT have any cloud-provider-specific logic; all external renewal logic MUST reside in the client callback.
45. The CLI MUST NOT expose WatchRenew; it is a programmatic-only API.
46. WatchRenew MUST be implemented using Go's standard library (`time.Timer` + goroutine).

> Formal model: see `spec.tla` actions `Connect`, `Disconnect`, `Request`, `WriteComplete`, `ReadComplete`, `WatchRegister`, `WatchFire`, `WatchCancel`.

### 6.4 Tests

See Appendix A: [W6-TestEndpointResolution](#W6-TestEndpointResolution), [W6-TestPeerCredentialRejection](#W6-TestPeerCredentialRejection), [W6-TestHandshakeVersionMismatch](#W6-TestHandshakeVersionMismatch), [W6-TestProtocolVerified](#W6-TestProtocolVerified), [W6-TestUnusedBytesZeroedInProtocol](#W6-TestUnusedBytesZeroedInProtocol), [W6-TestHandshakeRegistersApp](#W6-TestHandshakeRegistersApp), [W6-TestRestrictedSocketPermissions](#W6-TestRestrictedSocketPermissions), [W6-TestTransportAbstractionUnix](#W6-TestTransportAbstractionUnix), [W6-TestSetGetRoundTrip](#W6-TestSetGetRoundTrip), [W6-TestUpdateExistingSecret](#W6-TestUpdateExistingSecret), [W6-TestUnlinkSecret](#W6-TestUnlinkSecret), [W6-TestMoveSecret](#W6-TestMoveSecret), [W6-TestInfo](#W6-TestInfo), [W6-TestListTreeFormat](#W6-TestListTreeFormat), [W6-TestRejectOversizedFrame](#W6-TestRejectOversizedFrame), [W6-TestNoSecretLogging](#W6-TestNoSecretLogging), [W6-TestRenewalUpdatesPayload](#W6-TestRenewalUpdatesPayload), [W6-TestRenewalRearmsTTL](#W6-TestRenewalRearmsTTL), [W6-TestRenewalPreservesIdentity](#W6-TestRenewalPreservesIdentity), [W6-TestRenewalFailsForMissingKey](#W6-TestRenewalFailsForMissingKey), [W6-TestRenewalViaCLI](#W6-TestRenewalViaCLI), [W6-TestWatchRenewCallbackInvoked](#W6-TestWatchRenewCallbackInvoked), [W6-TestWatchRenewPushesValue](#W6-TestWatchRenewPushesValue), [W6-TestWatchRenewCancellation](#W6-TestWatchRenewCancellation), [W6-TestWatchRenewCallbackError](#W6-TestWatchRenewCallbackError).

---

## 7. Lock and unlock

### 7.1 Name
Lock and unlock workflow

### 7.2 Description
Lock/unlock is an agent-level control-plane feature. Locking clears the agent's in-process state (app registry, connection state, internal indexes) but does NOT destroy data in kernel keyrings. The kernel keyrings survive lock/unlock because they are managed by the kernel, not the agent process. When the agent is unlocked, it reconstructs its internal state by re-scanning the live kernel keyrings.

The `locked` boolean persists through shutdown phases — a locked agent remains locked across checkpoint flush and exit.

### 7.3 Requirements

1. The agent MUST support lock.
2. The agent MUST support unlock.
3. In automatic mode, lock/unlock MUST be available as administrative state transitions.
4. In passphrase mode, unlock MUST require passphrase entry in a secure terminal shell (if the shell is available).
5. The agent MUST clear its in-process metadata on lock (app registry, connection state, internal indexes). Kernel keyrings are NOT cleared.
6. The agent MUST refuse secret operations while locked.
7. The agent MUST preserve the encrypted checkpoint while locked.
8. The agent MUST not expose secret values during lock transitions.
9. The agent MUST allow lock/unlock through both CLI and client API.
10. The agent MUST support an unlock prompt helper for TTY-less environments.
11. The agent MUST support a short-lived unlock session; it MUST NOT cache the unlock material longer than necessary.
12. The agent MUST reconstruct its internal metadata after unlock by re-scanning the live kernel keyrings.

> Formal model: see `spec.tla` actions `DoLock`, `UnlockAuto`, `UnlockPassDirect`, `UnlockPassRestore`. The `locked` boolean persists through shutdown phases.

### 7.4 Tests

See Appendix A: [W7-TestLockClearsVolatileState](#W7-TestLockClearsVolatileState), [W7-TestLockedRefusesRequests](#W7-TestLockedRefusesRequests), [W7-TestUnlockRestoresService](#W7-TestUnlockRestoresService), [W7-TestPassphraseUnlock](#W7-TestPassphraseUnlock), [W7-TestPassphraseUnlockSecureTTY](#W7-TestPassphraseUnlockSecureTTY), [W7-TestAutoUnlockWithMasterKey](#W7-TestAutoUnlockWithMasterKey).

---

## 8. Shutdown and app retirement

### 8.1 Name
Graceful shutdown, checkpoint flush, and app retirement workflow

### 8.2 Description
This workflow covers controlled process exit, draining in-flight requests, writing the encrypted checkpoint, clearing transient buffers, closing the endpoint, and removing application namespaces when requested.

The checkpoint flush occurs only on shutdown events (SIGTERM, SIGINT, fatal error, system reboot). During normal operation the agent MUST NOT write checkpoints. The flush uses atomic write-rename and fsync for crash safety. A configurable drain timeout bounds how long the agent waits for in-flight requests before forced exit.

App retirement is distinct from shutdown — it removes a single app namespace while the agent stays up.

### 8.3 Requirements

**Checkpoint flush:**

1. The agent MUST support automatic mode by default.
2. Automatic mode MUST use a machine-bound, user-bound master key file.
3. The agent MUST support passphrase mode as an optional configuration profile.
4. The agent MUST encrypt checkpoint data before writing it to disk.
5. The agent MUST generate a unique nonce for every checkpoint encryption operation. Nonces MUST NOT be reused.
6. The agent MUST write the checkpoint atomically (write-rename).
7. The agent MUST fsync the checkpoint and its containing directory where supported.
8. The agent MUST never write plaintext secret values to the checkpoint path.
9. To ensure no sensitive or malicious information ever ends up on a disk, the agent MUST zero out any unused bytes in buffers before flushing.
10. The agent MUST flush a checkpoint only on shutdown events: receiving SIGTERM/SIGINT, fatal error exit, or system reboot. The agent MUST NOT flush during normal steady-state operation.
11. The agent MUST include only recoverable state in the checkpoint:
    - app namespaces
    - key names
    - secret payloads encrypted
    - TTL/expiry metadata where needed
12. The agent MUST zeroize plaintext serialization buffers immediately after encryption.
13. The agent MUST support checkpoint versioning.

**Graceful shutdown:**

14. The agent MUST stop accepting new connections during shutdown.
15. The agent MUST drain in-flight requests before exit.
16. The agent MUST flush the checkpoint before exit ONLY IF keyctl is not available OR it is a server restart.
17. The agent MUST clear transient buffers before exit.
18. The agent MUST ensure no random/malicious data from unused bytes in transient buffers ever gets flushed to disk (must be zeroed out) before exit.
19. The agent MUST close the endpoint before final exit.
20. The agent MUST support signal-driven graceful shutdown.
21. The agent MUST not corrupt the checkpoint on mid-shutdown failure.
22. The agent MUST distinguish controlled shutdown from crash termination.
23. The agent SHOULD expose shutdown progress in logs without leaking secrets.

**App retirement:**

24. The agent MUST support explicit app retirement.
25. App retirement MUST remove the app namespace from live keyrings. If key in a current app belongs to another app, the other app still retains the key.
26. App retirement MUST remove the app namespace from the checkpoint on the next flush or immediately if configured.

> Formal model: see `spec.tla` actions `ShutdownSignal` through `CloseAndExit`, `DrainTimeout`, `Crash`.

### 8.4 Tests

See Appendix A: [W8-TestCheckpointIsEncrypted](#W8-TestCheckpointIsEncrypted), [W8-TestCheckpointIsAtomic](#W8-TestCheckpointIsAtomic), [W8-TestCheckpointFsync](#W8-TestCheckpointFsync), [W8-TestFlushZeroizesBuffers](#W8-TestFlushZeroizesBuffers), [W8-TestUnusedBuffersZeroized](#W8-TestUnusedBuffersZeroized), [W8-TestGracefulShutdownFlushesCheckpoint](#W8-TestGracefulShutdownFlushesCheckpoint), [W8-TestGracefulShutdownDrainsInflightRequests](#W8-TestGracefulShutdownDrainsInflightRequests), [W8-TestGracefulShutdownStopsAcceptLoop](#W8-TestGracefulShutdownStopsAcceptLoop), [W8-TestAppRetirementRemovesNamespace](#W8-TestAppRetirementRemovesNamespace), [W8-TestShutdownDoesNotCorruptBlob](#W8-TestShutdownDoesNotCorruptBlob).

---

## 9. Security section

### 9.1 Threat model

The primary threat model is a local, same-host deployment where multiple containers or processes run under the same user boundary. The system is not intended to provide strong protection against a malicious same-UID process that already has full access to the endpoint or the mounted volumes. However, system aims to provide adequate security by narrowing down processes under the same UID and constraining its privilegies.

The implementor MUST assume minimal viable permissions for agent functioning. Those permissions MUST be addressed explicitly in the README.md for host administrator to enforce when creating the user/usergroup to use with the agent and apps.

### 9.2 Attack vectors and required measures

| Attack vector | Required measures |
|---|---|
| Unauthorized endpoint access by another local process | Validate peer credentials; restrict endpoint permissions; |
| Same-UID process impersonation | Use app namespaces; check app-id. |
| Replay or malformed frame injection | Use strict length-prefixed framing; validate bounds before allocation; reject truncated frames. |
| Buffer overflow / underflow in protocol parsing | All reads must be length-checked; no unchecked slice arithmetic; max frame size enforced; parser must fail closed. |
| Memory disclosure of plaintext secrets | Do not keep a long-lived plaintext cache; zeroize temporary buffers; avoid logging secret material. |
| Disk compromise of the checkpoint snapshot | Use encrypted checkpoint; use atomic write; restrict file permissions; verify version and integrity on load. |
| Master key theft from disk in automatic mode | Restrict permissions to 0600; keep key outside world-readable paths; support protected volumes. |
| Passphrase disclosure | Prefer automatic mode; in passphrase mode prompt securely; avoid shell history; never accept passphrase in logs. |
| DoS by request burst | Use bounded concurrency; enforce request timeouts; apply backpressure; reject oversized requests early. |
| Partial crash during flush | Use atomic rename; fsync the file and directory; keep previous checkpoint until the new one is durable. |
| Endpoint path hijacking | Create the endpoint in a controlled directory; verify ownership and permissions; reject unexpected symlink or directory states. |
| Secret leakage through CLI output | Hide values by default; require explicit secure-read mode; avoid shell-unsafe printing. |
| Container restart race during restore | Block readiness until restore finishes; fail closed on invalid checkpoint; never serve before state is coherent. |
| Secret leakage through CLI arguments | Never accept secret values as positional CLI arguments; support TTY prompt with echo disabled, stdin pipe, and file-based input; document security properties of each method. |

### 9.3 Security requirements for implementator

1. All protocol parsing MUST be bounds-checked.
2. All secret payload buffers MUST be cleared after use.
3. All unused bytes in buffers MUST be zeroed out upon receiving and processing.
4. The agent MUST never print or log secret values.
5. The agent MUST validate peer credentials on every connection where supported by the transport.
6. The agent MUST treat the checkpoint as sensitive encrypted material.
7. The agent MUST use strict file permissions for endpoint, checkpoint, and master key.
8. The agent MUST provide backpressure under load.
9. The agent MUST keep readiness gated on successful restore.
10. The agent MUST fail closed on corruption or decryption failure.
11. The agent MUST isolate app namespaces in the backend keyrings.
12. The agent MUST keep the live secret store in kernel keyrings, not in a separate cache.

### 9.4 Security tests

See Appendix A: [W9-TestRejectMalformedFrame](#W9-TestRejectMalformedFrame), [W9-TestRejectOversizedAllocation](#W9-TestRejectOversizedAllocation), [W9-TestZeroizationAfterUse](#W9-TestZeroizationAfterUse), [W9-TestRejectUnusedBytesInBuffers](#W9-TestRejectUnusedBytesInBuffers), [W9-TestNoSecretInLogs](#W9-TestNoSecretInLogs), [W9-TestPeerCredGate](#W9-TestPeerCredGate), [W9-TestPermissions0600](#W9-TestPermissions0600), [W9-TestAtomicCheckpointRecovery](#W9-TestAtomicCheckpointRecovery), [W9-TestUserPermissionBoundary](#W9-TestUserPermissionBoundary), [W9-TestSecretInputNeverInArgs](#W9-TestSecretInputNeverInArgs).

---

## 10. Benchmarking

### 10.1 Name
Benchmarking workflow

### 10.2 Description
This section defines latency and throughput measurement for burst-style traffic from many mock apps. Benchmarks MUST cover both save and retrieve paths.

### 10.3 Requirements

1. Benchmarks MUST measure burst SET latency.
2. Benchmarks MUST measure burst GET latency.
3. Benchmarks MUST cover many mock apps contending on the same agent.
4. Benchmarks MUST report average latency, `ns/op`, and throughput.
5. Benchmarks SHOULD report `MB/s` when payload size is known.
6. Benchmarks SHOULD report allocation counts.
7. Benchmarks MUST compare steady-state hot-path behavior, not just cold-start.
8. Benchmarks MUST be reproducible and runnable under `go test`.
9. Benchmarks SHOULD use the standard `testing` package as the primary harness.
10. If an external benchmark tool is used, it MUST support Unix-domain-socket transport or be easily adapted to generic `net.Conn` inputs.

### 10.4 Tests / benchmarks

See Appendix A: [B10-BenchmarkBurstPutManyApps](#B10-BenchmarkBurstPutManyApps), [B10-BenchmarkBurstGetManyApps](#B10-BenchmarkBurstGetManyApps), [B10-BenchmarkRenewBurstManyApps](#B10-BenchmarkRenewBurstManyApps), [B10-BenchmarkListTreeManyApps](#B10-BenchmarkListTreeManyApps).

### 10.5 Tooling recommendation

Use Go's standard `testing.B.Loop` as the primary benchmark harness because it directly reports `ns/op` and can report `MB/s` through `SetBytes`. Use [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) for benchmark statistics. Add section for local development to `README.md`, explaining how to install necessary tools.

---

# API RECOMMENDATIONS

## 11. Client library API

The client library SHOULD expose a minimal typed API similar to:

```go
type Client struct {
    // unexported fields; use NewClient to construct
}

func NewClient(opts ...Option) (*Client, error)

func (c *Client) Set(ctx context.Context, appID string, key string, value []byte, opts SetOptions) error
func (c *Client) Get(ctx context.Context, appID string, key string) ([]byte, error)
func (c *Client) Unlink(ctx context.Context, appID string, key string) error
func (c *Client) Move(ctx context.Context, srcAppID string, destAppID string, key string, opts MoveOptions) error
func (c *Client) List(ctx context.Context, appID string) (Tree, error)
func (c *Client) Info(ctx context.Context, appID string, key string) (Info, error)
func (c *Client) Renew(ctx context.Context, appID string, key string, value []byte, ttl time.Duration) error
func (c *Client) WatchRenew(ctx context.Context, appID string, key string, fn RenewFunc, opts WatchRenewOptions) error
func (c *Client) Lock(ctx context.Context) error
func (c *Client) Unlock(ctx context.Context, secret []byte) error
func (c *Client) Retire(ctx context.Context, appID string) error
func (c *Client) Close() error
```

Consumers who need to mock the client for testing SHOULD define their own interface matching the methods they use.

### Required client behavior

- support explicit endpoint configuration
- support environment-based discovery
- support context cancellation
- support retry on transient transport errors only
- no caching of secrets

## 12. CLI recommendations

Use Go's standard `flag` package.

The CLI SHOULD expose:

- `keybox serve`
- `keybox set <app> <key>` (value MUST be read from stdin or a file descriptor to avoid exposure in `/proc/*/cmdline` and shell history)
- `keybox get <app> <key>`
- `keybox unlink <app> <key>`
- `keybox move <source_app> <dest_app> <key> [-e|--exclude]`
- `keybox list [<app>]`
- `keybox renew <app> <key> --ttl <duration>`
- `keybox lock`
- `keybox unlock`
- `keybox retire <app>`
- `keybox [-v,--version,-h,--help]`

### Secret input methods

The CLI MUST support the following methods for secret value input, in order of preference:

1. **Interactive TTY prompt (primary)**: When stdin is a TTY, the CLI MUST prompt for the value with echo disabled (similar to password prompts in `ssh-add` or `gpg`). The secret never appears in shell history or `/proc/*/cmdline`.
2. **Stdin pipe (secondary)**: When stdin is a pipe, the CLI MUST read the value from stdin. Usage: `some-command | keybox set app key`. The piped content is not visible in `/proc/*/cmdline`.
3. **File descriptor (tertiary)**: `keybox set app key --from-file /path/to/secret.txt`. The CLI reads the file content as the value. The file SHOULD have 0600 permissions. The file path appears in `/proc/*/cmdline` but the content does not.

The CLI MUST NEVER accept the secret value as a positional command-line argument. Command-line arguments are visible to all users via `/proc/PID/cmdline` and are recorded in shell history. The CLI cannot reliably clear shell history after execution because shells record commands before execution.

For programmatic use, applications use the client library and pass secrets as `[]byte` in-process over the Unix socket — no CLI involvement.

### CLI output rules

- `list` MUST render a tree.
- `get` MUST support secure output modes.
- `unlock` SHOULD prompt interactively when attached to a TTY.
- `unlock` SHOULD support an askpass helper in non-interactive environments.

## 13. Environment variables

Recommended environment variables:

- `KEYBOXD_ADDR`
- `KEYBOXD_APP_ID`
- `KEYBOXD_MODE`
- `KEYBOXD_MASTER_KEY_PATH`
- `KEYBOXD_CHECKPOINT_PATH`
- `KEYBOXD_ASKPASS`

The `KEYBOXD_ADDR` value SHOULD support URI-like schemes such as `unix:/run/agent.sock` now and `tcp:host:port` later.

## 14. Installation model

Recommended installation split:

- daemon: published binary or container image
- client: Go module import
- CLI: same binary as daemon with subcommands

The agent binary and client library MUST share the same protocol versioning scheme.

---

# APPENDIX A: Test registry

All tests are defined in this central registry. Workflow sections reference tests by their link ID.

| Link | Workflow | Test Name | Description |
|---|---|---|---|
| <a id="W5-TestStartupWithEmptyState"></a>[W5-TestStartupWithEmptyState] | §5 | TestStartupWithEmptyState | Agent starts cleanly with no checkpoint snapshot. |
| <a id="W5-TestStartupRestoresSnapshot"></a>[W5-TestStartupRestoresSnapshot] | §5 | TestStartupRestoresSnapshot | Agent restores app keyrings and keys from an encrypted snapshot. |
| <a id="W5-TestStartupBlocksUntilUnlock"></a>[W5-TestStartupBlocksUntilUnlock] | §5 | TestStartupBlocksUntilUnlock | Passphrase mode remains locked until unlocked. |
| <a id="W5-TestStartupFailsOnBadSnapshot"></a>[W5-TestStartupFailsOnBadSnapshot] | §5 | TestStartupFailsOnBadSnapshot | Corrupted snapshot causes closed failure. |
| <a id="W5-TestStartupPublishesReadyAfterRestore"></a>[W5-TestStartupPublishesReadyAfterRestore] | §5 | TestStartupPublishesReadyAfterRestore | Readiness is emitted only after restore and endpoint bind. |
| <a id="W5-TestStartupUsesConfiguredKeyringBackend"></a>[W5-TestStartupUsesConfiguredKeyringBackend] | §5 | TestStartupUsesConfiguredKeyringBackend | Configured keyring backend is used during restore. |
| <a id="W5-TestCheckpointRemoved"></a>[W5-TestCheckpointRemoved] | §5 | TestCheckpointRemoved | Checkpoint removed when agent is started in auto mode, checkpoint exists, keyring available, data from checkpoint is restored into the keyring and the system is not restarting. |
| <a id="W5-TestForegroundModeNoDaemonize"></a>[W5-TestForegroundModeNoDaemonize] | §5 | TestForegroundModeNoDaemonize | The process remains in foreground mode. |
| <a id="W5-TestSystemdReadyAfterRestore"></a>[W5-TestSystemdReadyAfterRestore] | §5 | TestSystemdReadyAfterRestore | Readiness is emitted only after restore completes. |
| <a id="W5-TestRestartRebindsEndpoint"></a>[W5-TestRestartRebindsEndpoint] | §5 | TestRestartRebindsEndpoint | A restarted agent rebinds the endpoint cleanly. |
| <a id="W5-TestSystemdUnitConfigMinimal"></a>[W5-TestSystemdUnitConfigMinimal] | §5 | TestSystemdUnitConfigMinimal | The documented unit uses notify-style readiness and no PID file. |
| <a id="W5-TestDockerReadyAfterRestore"></a>[W5-TestDockerReadyAfterRestore] | §5 | TestDockerReadyAfterRestore | Readiness is emitted only after restore completes in the Docker environment. |
| <a id="W5-TestDockerRestartRebindsEndpoint"></a>[W5-TestDockerRestartRebindsEndpoint] | §5 | TestDockerRestartRebindsEndpoint | A restarted agent in the Docker environment correctly rebinds to endpoint. |
| <a id="W5-TestDockerClientRestartUsesEndpoint"></a>[W5-TestDockerClientRestartUsesEndpoint] | §5 | TestDockerClientRestartUsesEndpoint | A client app after agent's restart in the Docker environment can correctly request agent via socket. |
| <a id="W6-TestEndpointResolution"></a>[W6-TestEndpointResolution] | §6 | TestEndpointResolution | Client resolves endpoint by option, env, then default. |
| <a id="W6-TestPeerCredentialRejection"></a>[W6-TestPeerCredentialRejection] | §6 | TestPeerCredentialRejection | Unauthorized peer is rejected before handshake. |
| <a id="W6-TestHandshakeVersionMismatch"></a>[W6-TestHandshakeVersionMismatch] | §6 | TestHandshakeVersionMismatch | Unknown protocol version is refused. |
| <a id="W6-TestProtocolVerified"></a>[W6-TestProtocolVerified] | §6 | TestProtocolVerified | Unknown protocol fields, or bad format: app_id, capability flags |
| <a id="W6-TestUnusedBytesZeroedInProtocol"></a>[W6-TestUnusedBytesZeroedInProtocol] | §6 | TestUnusedBytesZeroedInProtocol | Zero unused bytes in protocol handshake for security reasons |
| <a id="W6-TestHandshakeRegistersApp"></a>[W6-TestHandshakeRegistersApp] | §6 | TestHandshakeRegistersApp | Handshake creates or opens the app namespace. |
| <a id="W6-TestRestrictedSocketPermissions"></a>[W6-TestRestrictedSocketPermissions] | §6 | TestRestrictedSocketPermissions | Socket permissions are restricted to the owning user. |
| <a id="W6-TestTransportAbstractionUnix"></a>[W6-TestTransportAbstractionUnix] | §6 | TestTransportAbstractionUnix | Unix transport uses the small transport abstraction boundary (supports Unix Sockets or TCP sockets). |
| <a id="W6-TestSetGetRoundTrip"></a>[W6-TestSetGetRoundTrip] | §6 | TestSetGetRoundTrip | A written secret can be read back unchanged. |
| <a id="W6-TestUpdateExistingSecret"></a>[W6-TestUpdateExistingSecret] | §6 | TestUpdateExistingSecret | A second SET updates the existing secret and resets TTL if it was active. |
| <a id="W6-TestUnlinkSecret"></a>[W6-TestUnlinkSecret] | §6 | TestUnlinkSecret | If the key is not linked to any other app, it is destroyed. A destroyed secret is no longer readable. |
| <a id="W6-TestMoveSecret"></a>[W6-TestMoveSecret] | §6 | TestMoveSecret | The destination app (keyring) for the key exists and valid. The moved key is no longer readable from this app. |
| <a id="W6-TestInfo"></a>[W6-TestInfo] | §6 | TestInfo | The info for the key returns correct info (ttl, id, keyring, size). |
| <a id="W6-TestListTreeFormat"></a>[W6-TestListTreeFormat] | §6 | TestListTreeFormat | List renders app and key hierarchy as a tree. |
| <a id="W6-TestRejectOversizedFrame"></a>[W6-TestRejectOversizedFrame] | §6 | TestRejectOversizedFrame | Oversized IPC frames are rejected. |
| <a id="W6-TestNoSecretLogging"></a>[W6-TestNoSecretLogging] | §6 | TestNoSecretLogging | Secret values never appear in logs. |
| <a id="W6-TestRenewalUpdatesPayload"></a>[W6-TestRenewalUpdatesPayload] | §6 | TestRenewalUpdatesPayload | Renewal replaces the payload. |
| <a id="W6-TestRenewalRearmsTTL"></a>[W6-TestRenewalRearmsTTL] | §6 | TestRenewalRearmsTTL | Renewal extends the expiration timer. |
| <a id="W6-TestRenewalPreservesIdentity"></a>[W6-TestRenewalPreservesIdentity] | §6 | TestRenewalPreservesIdentity | Renewal does not change app or key identity. |
| <a id="W6-TestRenewalFailsForMissingKey"></a>[W6-TestRenewalFailsForMissingKey] | §6 | TestRenewalFailsForMissingKey | Missing keys are not silently created during renewal. |
| <a id="W6-TestRenewalViaCLI"></a>[W6-TestRenewalViaCLI] | §6 | TestRenewalViaCLI | The CLI can renew an expiring key. |
| <a id="W6-TestWatchRenewCallbackInvoked"></a>[W6-TestWatchRenewCallbackInvoked] | §6 | TestWatchRenewCallbackInvoked | WatchRenew calls the callback before TTL expires. |
| <a id="W6-TestWatchRenewPushesValue"></a>[W6-TestWatchRenewPushesValue] | §6 | TestWatchRenewPushesValue | WatchRenew sends the callback result to the agent as a Renew. |
| <a id="W6-TestWatchRenewCancellation"></a>[W6-TestWatchRenewCancellation] | §6 | TestWatchRenewCancellation | Cancelling the context stops the watch goroutine. |
| <a id="W6-TestWatchRenewCallbackError"></a>[W6-TestWatchRenewCallbackError] | §6 | TestWatchRenewCallbackError | A failing callback surfaces the error without crashing the watch. |
| <a id="W7-TestLockClearsVolatileState"></a>[W7-TestLockClearsVolatileState] | §7 | TestLockClearsVolatileState | Lock clears agent in-process metadata; kernel keyrings remain intact. |
| <a id="W7-TestLockedRefusesRequests"></a>[W7-TestLockedRefusesRequests] | §7 | TestLockedRefusesRequests | Secret operations fail while locked. |
| <a id="W7-TestUnlockRestoresService"></a>[W7-TestUnlockRestoresService] | §7 | TestUnlockRestoresService | Unlock returns the agent to serving state. |
| <a id="W7-TestPassphraseUnlock"></a>[W7-TestPassphraseUnlock] | §7 | TestPassphraseUnlock | Passphrase mode requires the correct passphrase. |
| <a id="W7-TestPassphraseUnlockSecureTTY"></a>[W7-TestPassphraseUnlockSecureTTY] | §7 | TestPassphraseUnlockSecureTTY | Passphrase mode invokes secure terminal. |
| <a id="W7-TestAutoUnlockWithMasterKey"></a>[W7-TestAutoUnlockWithMasterKey] | §7 | TestAutoUnlockWithMasterKey | Automatic mode unlocks without user input. |
| <a id="W8-TestCheckpointIsEncrypted"></a>[W8-TestCheckpointIsEncrypted] | §8 | TestCheckpointIsEncrypted | Checkpoint does not contain plaintext secrets. |
| <a id="W8-TestCheckpointIsAtomic"></a>[W8-TestCheckpointIsAtomic] | §8 | TestCheckpointIsAtomic | Partial writes do not leave a valid-looking truncated snapshot. |
| <a id="W8-TestCheckpointFsync"></a>[W8-TestCheckpointFsync] | §8 | TestCheckpointFsync | Checkpoint flush performs the required durability steps. |
| <a id="W8-TestFlushZeroizesBuffers"></a>[W8-TestFlushZeroizesBuffers] | §8 | TestFlushZeroizesBuffers | Plaintext serialization buffers are cleared after encryption. |
| <a id="W8-TestUnusedBuffersZeroized"></a>[W8-TestUnusedBuffersZeroized] | §8 | TestUnusedBuffersZeroized | Unusued bytes in buffers must be zeroed. |
| <a id="W8-TestGracefulShutdownFlushesCheckpoint"></a>[W8-TestGracefulShutdownFlushesCheckpoint] | §8 | TestGracefulShutdownFlushesCheckpoint | Shutdown flushes an up-to-date encrypted checkpoint. |
| <a id="W8-TestGracefulShutdownDrainsInflightRequests"></a>[W8-TestGracefulShutdownDrainsInflightRequests] | §8 | TestGracefulShutdownDrainsInflightRequests | In-flight requests complete before exit. |
| <a id="W8-TestGracefulShutdownStopsAcceptLoop"></a>[W8-TestGracefulShutdownStopsAcceptLoop] | §8 | TestGracefulShutdownStopsAcceptLoop | New connections are rejected after shutdown starts. |
| <a id="W8-TestAppRetirementRemovesNamespace"></a>[W8-TestAppRetirementRemovesNamespace] | §8 | TestAppRetirementRemovesNamespace | Retiring an app removes its namespace. Keys belonging to another apps remain in those apps' namespaces. |
| <a id="W8-TestShutdownDoesNotCorruptBlob"></a>[W8-TestShutdownDoesNotCorruptBlob] | §8 | TestShutdownDoesNotCorruptBlob | Interrupted shutdown does not leave a misleading checkpoint. |
| <a id="W9-TestRejectMalformedFrame"></a>[W9-TestRejectMalformedFrame] | §9 | TestRejectMalformedFrame | Malformed frames are rejected without panic. |
| <a id="W9-TestRejectOversizedAllocation"></a>[W9-TestRejectOversizedAllocation] | §9 | TestRejectOversizedAllocation | Parser never allocates beyond configured limits. |
| <a id="W9-TestZeroizationAfterUse"></a>[W9-TestZeroizationAfterUse] | §9 | TestZeroizationAfterUse | Temporary plaintext buffers are cleared after use. |
| <a id="W9-TestRejectUnusedBytesInBuffers"></a>[W9-TestRejectUnusedBytesInBuffers] | §9 | TestRejectUnusedBytesInBuffers | Zero out unused bytes in buffers. This is a top-level test, remove if implemented for each workflow. |
| <a id="W9-TestNoSecretInLogs"></a>[W9-TestNoSecretInLogs] | §9 | TestNoSecretInLogs | Logs contain no secret payloads. |
| <a id="W9-TestPeerCredGate"></a>[W9-TestPeerCredGate] | §9 | TestPeerCredGate | Only authorized peer credentials are accepted. |
| <a id="W9-TestPermissions0600"></a>[W9-TestPermissions0600] | §9 | TestPermissions0600 | Endpoint, checkpoint, and master key files are created with restrictive permissions. |
| <a id="W9-TestAtomicCheckpointRecovery"></a>[W9-TestAtomicCheckpointRecovery] | §9 | TestAtomicCheckpointRecovery | A failed flush does not replace the last valid checkpoint. |
| <a id="W9-TestUserPermissionBoundary"></a>[W9-TestUserPermissionBoundary] | §9 | TestUserPermissionBoundary | Only the owning user or explicitly authorized principal can use the API. |
| <a id="W9-TestSecretInputNeverInArgs"></a>[W9-TestSecretInputNeverInArgs] | §9 | TestSecretInputNeverInArgs | The CLI rejects attempts to pass secret values as command-line arguments. |
| <a id="B10-BenchmarkBurstPutManyApps"></a>[B10-BenchmarkBurstPutManyApps] | §10 | BenchmarkBurstPutManyApps | Measures average SET latency and throughput across many mock apps. |
| <a id="B10-BenchmarkBurstGetManyApps"></a>[B10-BenchmarkBurstGetManyApps] | §10 | BenchmarkBurstGetManyApps | Measures average GET latency and throughput across many mock apps. |
| <a id="B10-BenchmarkRenewBurstManyApps"></a>[B10-BenchmarkRenewBurstManyApps] | §10 | BenchmarkRenewBurstManyApps | Measures renewal latency under burst load. |
| <a id="B10-BenchmarkListTreeManyApps"></a>[B10-BenchmarkListTreeManyApps] | §10 | BenchmarkListTreeManyApps | Measures list/tree rendering cost under many namespaces. |
