# PLAN.md

This plan is test-first. For each workflow, write the tests first, confirm they fail for the right reason, then implement the minimal code to make them pass, then refactor. Keep SPEC.md and PLAN.md synchronized when workflows change for any reason.

## 0. Repository foundation

- [x] Define the Go module, package layout, and build targets.
  - [x] Implement the initial module structure and entrypoints.
  - [x] Add Dockerfile with initial config. 
  - [x] Add Makefile with commands for tests, benchmarks, air, production build.
- [x] Define shared domain types for app IDs, key names, request/response frames, errors, config, and endpoint addressing.
  - [x] Write tests for zero-value safety, serialization invariants, and error classification.
  - [x] Implement the shared types and error helpers.
- [ ] Implement protocol framing and bounds-checked binary parsing.
  - [ ] Write tests for valid frames, truncated frames, oversized frames, length mismatches, malformed headers, and schema ordering.
  - [ ] Implement the parser/encoder with strict bounds checks and versioned message types.
  - [ ] Define named constants for max key name length (255 bytes), max secret value length (32 KiB), max frame size, and fixed handshake frame size.
- [ ] Implement the transport abstraction layer around `net.Listener` and `net.Conn`.
  - [ ] Write tests for Unix transport selection, endpoint parsing, and future TCP-capable abstraction seams.
  - [ ] Implement the internal transport interface and Unix transport backend.
- [ ] Implement bounded concurrency control with a configurable counting semaphore.
  - [ ] Write tests for semaphore-based connection limiting, backpressure under full capacity, and slot release on disconnect.
  - [ ] Implement the semaphore-guarded accept loop and buffered I/O on connections.
- [ ] Implement the `keyctl` backend adapter layer around [arkhemlol/keyctl](https://github.com/arkhemlol/keyctl).
  - [ ] Write tests for backend selection (session, user, user session, group), keyring creation/opening, get/set/unlink, list, info, TTL, permissions, move/link, reader/writer, and constructor helpers.
  - [ ] Write tests that key writes use the streaming `Flusher` API (`CreateWriter`/`NewWriter`) and key reads use the `io.Reader` API (`OpenReader`/`NewReader`) from keyctl, not lower-level calls.
  - [ ] Implement the lean adapter with a narrow internal interface so the rest of the code never depends on keyctl directly. Use keyctl's streaming `Flusher` for write operations and `io.Reader` for read operations to avoid duplicating buffer logic.
- [ ] Implement config loading and validation.
  - [ ] Write tests for defaults, env overrides, invalid values, and mode selection.
  - [ ] Implement configuration parsing and validation.
- [ ] Implement a zeroization helper for transient buffers.
  - [ ] Write tests that ensure buffers are overwritten after use.
  - [ ] Implement the helper and apply it in all secret-handling paths.
- [ ] Implement a zeroization helper for not used bytes in buffers.
  - [ ] Write tests that ensure not used bytes in buffers are zeroed after use.
  - [ ] Implement the helper and apply it in all secret-handling paths.
- [ ] Implement logging conventions that never emit secret payloads.
  - [ ] Write tests that verify secret values do not appear in logs.
  - [ ] Implement structured logging wrappers (log/slog) and redaction rules.

## 5. Workflow: startup and recovery

*Merged: SPEC.md §5 startup, §10 checkpoint removal, §13 process supervision.*
*spec.tla actions: StartWithCheckpoint, StartWithoutCheckpoint, StartFailCorrupt, StartPassphraseBlocked, LoadToKernel, ClearMemAfterRestore, RemoveCheckpoint, KeepCheckpoint, FinishUnlockRestore, BindAndReady, Crash.*

- [ ] Write startup/recovery tests first.
  - [ ] [W5-TestStartupWithEmptyState](#W5-TestStartupWithEmptyState)
  - [ ] [W5-TestStartupRestoresSnapshot](#W5-TestStartupRestoresSnapshot)
  - [ ] [W5-TestStartupBlocksUntilUnlock](#W5-TestStartupBlocksUntilUnlock)
  - [ ] [W5-TestStartupFailsOnBadSnapshot](#W5-TestStartupFailsOnBadSnapshot)
  - [ ] [W5-TestStartupPublishesReadyAfterRestore](#W5-TestStartupPublishesReadyAfterRestore)
  - [ ] [W5-TestStartupUsesConfiguredKeyringBackend](#W5-TestStartupUsesConfiguredKeyringBackend)
  - [ ] [W10-TestCheckpointRemoved](#W10-TestCheckpointRemoved)
  - [ ] [W13-TestSystemdReadyAfterRestore](#W13-TestSystemdReadyAfterRestore)
  - [ ] Test endpoint bind failure handling.
  - [ ] [W13-TestRestartRebindsEndpoint](#W13-TestRestartRebindsEndpoint)
  - [ ] [W13-TestSystemdUnitConfigMinimal](#W13-TestSystemdUnitConfigMinimal)
  - [ ] [W13-TestForegroundModeNoDaemonize](#W13-TestForegroundModeNoDaemonize)
  - [ ] [W13-TestDockerReadyAfterRestore](#W13-TestDockerReadyAfterRestore)
  - [ ] [W13-TestDockerRestartRebindsEndpoint](#W13-TestDockerRestartRebindsEndpoint)
  - [ ] [W13-TestDockerClientRestartUsesEndpoint](#W13-TestDockerClientRestartUsesEndpoint)
  - [ ] Test crash during startup leaves checkpoint intact (spec.tla `Crash` action).
- [ ] Implement configuration loading and backend resolution at process start.
- [ ] Implement master-key acquisition for automatic mode.
- [ ] Implement passphrase acquisition path for optional passphrase mode.
- [ ] Implement checkpoint probing, version and protocol validation.
- [ ] Implement checkpoint decrypt-and-restore logic.
- [ ] Implement app keyring reconstruction before key restore.
- [ ] Implement readiness gating so the agent is not ready until restore is complete.
- [ ] Implement zeroization of restore buffers and failure cleanup.
- [ ] Implement checkpoint removal for automatic mode when live keyring is available, has the latest data, and the system is not restarting.
  - [ ] Test snapshot is not removed in passphrase mode.
  - [ ] Test snapshot is not removed when keyring is not available or not ready.
  - [ ] Test snapshot is not removed when no data was restored from the latest snapshot since last start.
  - [ ] Test snapshot is not removed when system is restarting or agent is shutting down.
- [ ] Implement foreground canonical runtime mode.
- [ ] Implement readiness notification for systemd-compatible supervision.
- [ ] Implement restart-safe endpoint binding logic.
- [ ] Implement clean failure on endpoint busy/perms errors.
- [ ] Implement minimal systemd unit configuration and documentation.
- [ ] Implement minimal container entrypoint documentation.
- [ ] Implement crash safety: verify checkpoint survives intact when process dies at any phase (spec.tla `Crash` — OS reclaims heap, disk state preserved by atomic write-rename pattern).

## 6. Workflow: client operations

*Merged: SPEC.md §6 transport/handshake, §7 secret operations, §8 key renewal.*
*spec.tla actions: Connect, Disconnect, Request, WriteComplete, ReadComplete.*

- [ ] Write transport discovery and handshake tests first.
  - [ ] [W6-TestEndpointResolution](#W6-TestEndpointResolution)
  - [ ] [W6-TestPeerCredentialRejection](#W6-TestPeerCredentialRejection)
  - [ ] [W6-TestHandshakeVersionMismatch](#W6-TestHandshakeVersionMismatch)
  - [ ] [W6-TestProtocolVerified](#W6-TestProtocolVerified)
  - [ ] [W6-TestHandshakeRegistersApp](#W6-TestHandshakeRegistersApp)
  - [ ] [W6-TestRestrictedSocketPermissions](#W6-TestRestrictedSocketPermissions)
  - [ ] [W6-TestTransportAbstractionUnix](#W6-TestTransportAbstractionUnix)
  - [ ] [W6-TestUnusedBytesZeroedInProtocol](#W6-TestUnusedBytesZeroedInProtocol)
- [ ] Write tests for the steady-state secret operations.
  - [ ] [W7-TestSetGetRoundTrip](#W7-TestSetGetRoundTrip)
  - [ ] [W7-TestUpdateExistingSecret](#W7-TestUpdateExistingSecret)
  - [ ] [W7-TestUnlinkSecret](#W7-TestUnlinkSecret)
  - [ ] [W7-TestInfo](#W7-TestInfo)
  - [ ] [W7-TestMoveSecret](#W7-TestMoveSecret)
  - [ ] [W7-TestListTreeFormat](#W7-TestListTreeFormat)
  - [ ] [W7-TestRejectOversizedFrame](#W7-TestRejectOversizedFrame)
  - [ ] [W7-TestNoSecretLogging](#W7-TestNoSecretLogging)
- [ ] Write renewal and TTL tests.
  - [ ] [W8-TestRenewalUpdatesPayload](#W8-TestRenewalUpdatesPayload)
  - [ ] [W8-TestRenewalRearmsTTL](#W8-TestRenewalRearmsTTL)
  - [ ] [W8-TestRenewalPreservesIdentity](#W8-TestRenewalPreservesIdentity)
  - [ ] [W8-TestRenewalFailsForMissingKey](#W8-TestRenewalFailsForMissingKey)
  - [ ] [W8-TestRenewalViaCLI](#W8-TestRenewalViaCLI)
  - [ ] [W8-TestWatchRenewCallbackInvoked](#W8-TestWatchRenewCallbackInvoked)
  - [ ] [W8-TestWatchRenewPushesValue](#W8-TestWatchRenewPushesValue)
  - [ ] [W8-TestWatchRenewCancellation](#W8-TestWatchRenewCancellation)
  - [ ] [W8-TestWatchRenewCallbackError](#W8-TestWatchRenewCallbackError)
- [ ] Implement endpoint-path and URI parsing logic.
- [ ] Implement Unix socket binding and permission setup.
- [ ] Implement peer-credential validation on connect.
- [ ] Implement handshake request/response types and version and protocol correctness negotiation.
- [ ] Implement app-id registration.
- [ ] Implement connection admission control and rejection paths.
- [ ] Implement client-side endpoint discovery helpers.
- [ ] Keep the transport interface small and future TCP-ready without enabling TCP in v1.
- [ ] Implement per-app namespace isolation: each client operates on its own keyring (`appKeys[c]`), writes use `[EXCEPT ![c]]` to guarantee structural isolation (spec.tla `NamespaceIsolation` invariant).
- [ ] Implement app-namespace resolution and keyring lookup.
- [ ] Implement set/create-or-update semantics.
- [ ] Implement get semantics with raw byte payloads.
- [ ] Implement unlink semantics.
- [ ] Implement info semantics.
- [ ] Implement move semantics.
- [ ] Implement list semantics that emit app/key trees.
- [ ] Implement request size limits and response size limits.
- [ ] Implement write/read operation split: client serializes writes (SET/DELETE/RENEW/MOVE/UNLINK — at most one write in-flight per client, warning + retry on conflict), reads (GET/INFO/LIST) are concurrent and never modify any keyring (spec.tla `WriteComplete` vs `ReadComplete`).
- [ ] Implement request timeouts and context cancellation on the client.
- [ ] Implement CLI rendering for tree output, including aligned columns where useful.
- [ ] Implement secure CLI output rules for secret values.
- [ ] Implement TTL handling using the backend keyctl timeout support.
- [ ] Implement renewal as update-plus-rearm semantics.
- [ ] Implement renewal authorization checks.
- [ ] Implement client and CLI renewal commands.
- [ ] Implement WatchRenew with stdlib `time.Timer` + goroutine per watched key (no gocron dependency).
- [ ] Implement client-side WatchRenew with background goroutine, timer, and callback invocation (stdlib only).
- [ ] Implement WatchRenew cancellation via context.
- [ ] Implement WatchRenew error reporting to the application.
- [ ] Implement documentation examples for rotating cloud credentials.
- [ ] Implement handling for expired keys and expiry-related errors.

## 7. Workflow: lock and unlock

*SPEC.md §11.*
*spec.tla actions: DoLock, UnlockAuto, UnlockPassDirect, UnlockPassRestore.*

- [ ] Write lock/unlock tests first.
  - [ ] [W11-TestLockClearsVolatileState](#W11-TestLockClearsVolatileState)
  - [ ] [W11-TestLockedRefusesRequests](#W11-TestLockedRefusesRequests)
  - [ ] [W11-TestUnlockRestoresService](#W11-TestUnlockRestoresService)
  - [ ] [W11-TestPassphraseUnlock](#W11-TestPassphraseUnlock)
  - [ ] [W11-TestAutoUnlockWithMasterKey](#W11-TestAutoUnlockWithMasterKey)
  - [ ] [W11-TestPassphraseUnlockSecureTTY](#W11-TestPassphraseUnlockSecureTTY)
- [ ] Implement agent lock state and request gating.
- [ ] Implement in-process metadata clearing on lock (app registry, connection state, internal indexes). Kernel keyrings are NOT cleared.
- [ ] Implement unlock flow for automatic mode (re-scan live kernel keyrings).
- [ ] Implement unlock flow for passphrase mode (re-scan live kernel keyrings after passphrase verification).
- [ ] Implement CLI unlock prompt behavior.
- [ ] Implement askpass-style unlock helper support.
- [ ] Implement short-lived unlock-session handling.
- [ ] Implement locked state persistence through shutdown: `locked` boolean stays TRUE if the agent was locked when shutdown started — all shutdown actions have `UNCHANGED locked` in spec.tla (invariant `LockedShutdownNoClients`).

## 8. Workflow: shutdown and app retirement

*Merged: SPEC.md §9 checkpoint flush, §12 graceful shutdown.*
*spec.tla actions: ShutdownSignal, DrainComplete, DrainTimeout, FlushRead, FlushEncrypt, FlushWriteOk, FlushWriteFail, CloseAndExit.*

- [ ] Write shutdown, checkpoint-flush, and app-retirement tests first.
  - [ ] [W9-TestCheckpointIsEncrypted](#W9-TestCheckpointIsEncrypted)
  - [ ] [W9-TestCheckpointIsAtomic](#W9-TestCheckpointIsAtomic)
  - [ ] [W9-TestCheckpointFsync](#W9-TestCheckpointFsync)
  - [ ] [W9-TestFlushZeroizesBuffers](#W9-TestFlushZeroizesBuffers)
  - [ ] [W9-TestUnusedBuffersZeroized](#W9-TestUnusedBuffersZeroized)
  - [ ] [W12-TestGracefulShutdownFlushesCheckpoint](#W12-TestGracefulShutdownFlushesCheckpoint)
  - [ ] [W12-TestGracefulShutdownDrainsInflightRequests](#W12-TestGracefulShutdownDrainsInflightRequests)
  - [ ] [W12-TestGracefulShutdownStopsAcceptLoop](#W12-TestGracefulShutdownStopsAcceptLoop)
  - [ ] [W12-TestAppRetirementRemovesNamespace](#W12-TestAppRetirementRemovesNamespace)
  - [ ] [W12-TestShutdownDoesNotCorruptBlob](#W12-TestShutdownDoesNotCorruptBlob)
- [ ] Implement shutdown signal handling (SIGTERM / SIGINT / systemd stop).
- [ ] Implement accept-loop stop and in-flight draining.
- [ ] Implement drain timeout: forced abandonment of hanging in-flight requests when drain deadline expires (spec.tla `DrainTimeout` — clears `inflight` and `connected`, proceeds to flush or exit).
- [ ] Implement checkpoint snapshot construction from live keyrings.
- [ ] Implement encryption for checkpoint blobs.
  - [ ] Implement automatic-mode master-key encryption path.
  - [ ] Implement passphrase-mode encryption path if enabled.
- [ ] Implement atomic write/rename and durability steps (write-to-temp + fsync + rename).
- [ ] Implement versioned checkpoint encoding.
- [ ] Implement checkpoint integrity checks on read.
- [ ] Implement final checkpoint flush on shutdown.
- [ ] Implement endpoint close and process exit sequencing.
- [ ] Implement explicit app retirement.
- [ ] Implement removal of app data from live backend state and checkpoint state (if present).
- [ ] Implement shutdown timeout and forced-exit policy.
- [ ] Implement crash safety: verify interrupted shutdown does not corrupt checkpoint (atomic write-rename ensures partial writes are abandoned, not renamed — spec.tla `Crash` preserves `onDisk`/`diskOk` via UNCHANGED).

## 9. Security hardening

- [ ] Write security tests first.
  - [ ] [W14-TestRejectMalformedFrame](#W14-TestRejectMalformedFrame)
  - [ ] [W14-TestRejectOversizedAllocation](#W14-TestRejectOversizedAllocation)
  - [ ] [W14-TestZeroizationAfterUse](#W14-TestZeroizationAfterUse)
  - [ ] [W14-TestNoSecretInLogs](#W14-TestNoSecretInLogs)
  - [ ] [W14-TestPeerCredGate](#W14-TestPeerCredGate)
  - [ ] [W14-TestPermissions0600](#W14-TestPermissions0600)
  - [ ] [W14-TestAtomicCheckpointRecovery](#W14-TestAtomicCheckpointRecovery)
  - [ ] [W14-TestUserPermissionBoundary](#W14-TestUserPermissionBoundary)
  - [ ] [W14-TestRejectUnusedBytesInBuffers](#W14-TestRejectUnusedBytesInBuffers)
  - [ ] [W14-TestSecretInputNeverInArgs](#W14-TestSecretInputNeverInArgs)
- [ ] Implement strict parser validation everywhere.
- [ ] Implement secret buffer zeroization in all code paths.
- [ ] Implement unused buffer values zeroization in all code paths.
- [ ] Implement log redaction and secret-free diagnostics.
- [ ] Implement permission checks for endpoint and persistence files.
- [ ] Implement backpressure and bounded concurrency to prevent burst DoS.
- [ ] Implement fail-closed behavior on corruption, invalid auth, or decryption failure.
- [ ] Strengthen file and directory permissions in initialization code.
- [ ] Add explicit tests for user, file, and endpoint permissions on all public APIs.

## 10. Benchmarking

- [ ] Write benchmark harnesses first using Go's standard `testing` package.
  - [ ] [B15-BenchmarkBurstPutManyApps](#B15-BenchmarkBurstPutManyApps)
  - [ ] [B15-BenchmarkBurstGetManyApps](#B15-BenchmarkBurstGetManyApps)
  - [ ] Benchmark burst UNLINK traffic from many mock apps.
  - [ ] [B15-BenchmarkRenewBurstManyApps](#B15-BenchmarkRenewBurstManyApps)
  - [ ] [B15-BenchmarkListTreeManyApps](#B15-BenchmarkListTreeManyApps)
  - [ ] Benchmark average latency, `ns/op`, `MB/s`, and allocation behavior.
- [ ] Ensure benchmark fixtures are suitable to use with benchstat.
- [ ] Implement high-concurrency client workers for SET and GET paths.
- [ ] Implement throughput accounting via `SetBytes`.

## 11. Client library

- [ ] Write client library tests first.
  - [ ] Test endpoint discovery.
  - [ ] Test request/response round-trips.
  - [ ] Test timeouts and cancellation.
  - [ ] Test transient reconnect behavior.
  - [ ] Test no implicit secret caching.
  - [ ] Test permission failures are surfaced distinctly.
  - [ ] [W8-TestWatchRenewCallbackInvoked](#W8-TestWatchRenewCallbackInvoked)
- [ ] Implement the client struct, constructor (`NewClient`), and transport layer.
- [ ] Implement context-aware calls for all operations.
- [ ] Implement environment-variable and option-based endpoint discovery.
- [ ] Implement typed errors for protocol, auth, and transport failures.
- [ ] Implement WatchRenew as a client-side convenience that wraps Renew with a background timer and callback.

## 12. CLI

- [ ] Write CLI tests first.
  - [ ] Test set/get/delete/list/move/info/renew/lock/unlock/retire commands.
  - [ ] Test tree-form list output.
  - [ ] Test helper cli commands help/version.
  - [ ] Test secure secret output handling.
  - [ ] Test interactive unlock prompting.
  - [ ] Test permission failures produce useful operator errors.
  - [ ] [W14-TestSecretInputNeverInArgs](#W14-TestSecretInputNeverInArgs)
  - [ ] Test TTY prompt reads secret with echo disabled.
  - [ ] Test stdin pipe reads secret value.
  - [ ] Test --from-file reads secret from file.
- [ ] Implement command parsing and subcommands.
- [ ] Implement cli helper commands.
- [ ] Implement secure input/output handling.
- [ ] Implement tree rendering for list output.
- [ ] Implement askpass and TTY prompt integration.
- [ ] Implement exit-code conventions and operator-friendly error messages.
- [ ] Implement TTY prompt with echo disabled for interactive secret input.
- [ ] Implement stdin pipe reading for non-interactive secret input.
- [ ] Implement --from-file flag for file-based secret input.
- [ ] Ensure CLI never accepts secret values as positional arguments.

## 13. Environment variables, process model, and installation

- [ ] Write tests for environment and process-model behavior.
  - [ ] Test env var precedence.
  - [ ] Test readiness gate in supervisor mode.
  - [ ] Test endpoint URI parsing for `unix:` and future `tcp:` formats.
- [ ] Implement environment-variable parsing for endpoint, app ID, mode, master key path, checkpoint path, and askpass helper.
- [ ] Implement minimal container entrypoint behavior.
- [ ] Implement release documentation for Docker-native installation and socket mounting.

## 14. Documentation examples

- [ ] Write documentation tests/examples for common operational workflows.
  - [ ] Test and document startup in automatic mode.
  - [ ] Test and document passphrase mode.
  - [ ] Test and document a renewable cloud credential flow.
  - [ ] Test and document graceful shutdown and recovery.
  - [ ] Test and document app retirement.
  - [ ] Test and document Docker-side Unix-socket mounting.
- [ ] Implement README and usage examples matching the final API.
- [ ] Implement cloud-renewal examples for common providers using the renewal command and TTL handling.
- [ ] Implement explicit notes about upstream keyctl API parity and future API additions.

## Appendix: Test registry

This table is copied from SPEC.md Appendix A. It is the single source of truth for test names and descriptions. All test references in the plan above use link IDs from this table.

| Link | Workflow | Test Name | Description |
|---|---|---|---|
| W5-TestStartupWithEmptyState | §5 | TestStartupWithEmptyState | Agent starts cleanly with no checkpoint snapshot. |
| W5-TestStartupRestoresSnapshot | §5 | TestStartupRestoresSnapshot | Agent restores app keyrings and keys from an encrypted snapshot. |
| W5-TestStartupBlocksUntilUnlock | §5 | TestStartupBlocksUntilUnlock | Passphrase mode remains locked until unlocked. |
| W5-TestStartupFailsOnBadSnapshot | §5 | TestStartupFailsOnBadSnapshot | Corrupted snapshot causes closed failure. |
| W5-TestStartupPublishesReadyAfterRestore | §5 | TestStartupPublishesReadyAfterRestore | Readiness is emitted only after restore and endpoint bind. |
| W5-TestStartupUsesConfiguredKeyringBackend | §5 | TestStartupUsesConfiguredKeyringBackend | Configured keyring backend is used during restore. |
| W6-TestEndpointResolution | §6 | TestEndpointResolution | Client resolves endpoint by option, env, then default. |
| W6-TestPeerCredentialRejection | §6 | TestPeerCredentialRejection | Unauthorized peer is rejected before handshake. |
| W6-TestHandshakeVersionMismatch | §6 | TestHandshakeVersionMismatch | Unknown protocol version is refused. |
| W6-TestProtocolVerified | §6 | TestProtocolVerified | Unknown protocol fields, or bad format: app_id, capability flags |
| W6-TestUnusedBytesZeroedInProtocol | §6 | TestUnusedBytesZeroedInProtocol | Zero unused bytes in protocol handshake for security reasons |
| W6-TestHandshakeRegistersApp | §6 | TestHandshakeRegistersApp | Handshake creates or opens the app namespace. |
| W6-TestRestrictedSocketPermissions | §6 | TestRestrictedSocketPermissions | Socket permissions are restricted to the owning user. |
| W6-TestTransportAbstractionUnix | §6 | TestTransportAbstractionUnix | Unix transport uses the small transport abstraction boundary (supports Unix Sockets or TCP sockets). |
| W7-TestSetGetRoundTrip | §6 | TestSetGetRoundTrip | A written secret can be read back unchanged. |
| W7-TestUpdateExistingSecret | §6 | TestUpdateExistingSecret | A second SET updates the existing secret and resets TTL if it was active. |
| W7-TestUnlinkSecret | §6 | TestUnlinkSecret | If the key is not linked to any other app, it is destroyed. A destroyed secret is no longer readable. |
| W7-TestMoveSecret | §6 | TestMoveSecret | The destination app (keyring) for the key exists and valid. The moved key is no longer readable from this app. |
| W7-TestInfo | §6 | TestInfo | The info for the key returns correct info (ttl, id, keyring, size). |
| W7-TestListTreeFormat | §6 | TestListTreeFormat | List renders app and key hierarchy as a tree. |
| W7-TestRejectOversizedFrame | §6 | TestRejectOversizedFrame | Oversized IPC frames are rejected. |
| W7-TestNoSecretLogging | §6 | TestNoSecretLogging | Secret values never appear in logs. |
| W8-TestRenewalUpdatesPayload | §6 | TestRenewalUpdatesPayload | Renewal replaces the payload. |
| W8-TestRenewalRearmsTTL | §6 | TestRenewalRearmsTTL | Renewal extends the expiration timer. |
| W8-TestRenewalPreservesIdentity | §6 | TestRenewalPreservesIdentity | Renewal does not change app or key identity. |
| W8-TestRenewalFailsForMissingKey | §6 | TestRenewalFailsForMissingKey | Missing keys are not silently created during renewal. |
| W8-TestRenewalViaCLI | §6 | TestRenewalViaCLI | The CLI can renew an expiring key. |
| W8-TestWatchRenewCallbackInvoked | §6 | TestWatchRenewCallbackInvoked | WatchRenew calls the callback before TTL expires. |
| W8-TestWatchRenewPushesValue | §6 | TestWatchRenewPushesValue | WatchRenew sends the callback result to the agent as a Renew. |
| W8-TestWatchRenewCancellation | §6 | TestWatchRenewCancellation | Cancelling the context stops the watch goroutine. |
| W8-TestWatchRenewCallbackError | §6 | TestWatchRenewCallbackError | A failing callback surfaces the error without crashing the watch. |
| W9-TestCheckpointIsEncrypted | §8 | TestCheckpointIsEncrypted | Checkpoint does not contain plaintext secrets. |
| W9-TestCheckpointIsAtomic | §8 | TestCheckpointIsAtomic | Partial writes do not leave a valid-looking truncated snapshot. |
| W9-TestCheckpointFsync | §8 | TestCheckpointFsync | Checkpoint flush performs the required durability steps. |
| W9-TestFlushZeroizesBuffers | §8 | TestFlushZeroizesBuffers | Plaintext serialization buffers are cleared after encryption. |
| W9-TestUnusedBuffersZeroized | §8 | TestUnusedBuffersZeroized | Unused bytes in buffers must be zeroed. |
| W10-TestCheckpointRemoved | §5 | TestCheckpointRemoved | Checkpoint removed when agent is started in auto mode, checkpoint exists, keyring available, data from checkpoint is restored into the keyring and the system is not restarting. |
| W11-TestLockClearsVolatileState | §7 | TestLockClearsVolatileState | Lock clears agent in-process metadata; kernel keyrings remain intact. |
| W11-TestLockedRefusesRequests | §7 | TestLockedRefusesRequests | Secret operations fail while locked. |
| W11-TestUnlockRestoresService | §7 | TestUnlockRestoresService | Unlock returns the agent to serving state. |
| W11-TestPassphraseUnlock | §7 | TestPassphraseUnlock | Passphrase mode requires the correct passphrase. |
| W11-TestPassphraseUnlockSecureTTY | §7 | TestPassphraseUnlockSecureTTY | Passphrase mode invokes secure terminal. |
| W11-TestAutoUnlockWithMasterKey | §7 | TestAutoUnlockWithMasterKey | Automatic mode unlocks without user input. |
| W12-TestGracefulShutdownFlushesCheckpoint | §8 | TestGracefulShutdownFlushesCheckpoint | Shutdown flushes an up-to-date encrypted checkpoint. |
| W12-TestGracefulShutdownDrainsInflightRequests | §8 | TestGracefulShutdownDrainsInflightRequests | In-flight requests complete before exit. |
| W12-TestGracefulShutdownStopsAcceptLoop | §8 | TestGracefulShutdownStopsAcceptLoop | New connections are rejected after shutdown starts. |
| W12-TestAppRetirementRemovesNamespace | §8 | TestAppRetirementRemovesNamespace | Retiring an app removes its namespace. Keys belonging to another apps remain in those apps' namespaces. |
| W12-TestShutdownDoesNotCorruptBlob | §8 | TestShutdownDoesNotCorruptBlob | Interrupted shutdown does not leave a misleading checkpoint. |
| W13-TestForegroundModeNoDaemonize | §5 | TestForegroundModeNoDaemonize | The process remains in foreground mode. |
| W13-TestSystemdReadyAfterRestore | §5 | TestSystemdReadyAfterRestore | Readiness is emitted only after restore completes. |
| W13-TestRestartRebindsEndpoint | §5 | TestRestartRebindsEndpoint | A restarted agent rebinds the endpoint cleanly. |
| W13-TestSystemdUnitConfigMinimal | §5 | TestSystemdUnitConfigMinimal | The documented unit uses notify-style readiness and no PID file. |
| W13-TestDockerReadyAfterRestore | §5 | TestDockerReadyAfterRestore | Readiness is emitted only after restore completes in the Docker environment. |
| W13-TestDockerRestartRebindsEndpoint | §5 | TestDockerRestartRebindsEndpoint | A restarted agent in the Docker environment correctly rebinds to endpoint. |
| W13-TestDockerClientRestartUsesEndpoint | §5 | TestDockerClientRestartUsesEndpoint | A client app after agent's restart in the Docker environment can correctly request agent via socket. |
| W14-TestRejectMalformedFrame | §9 | TestRejectMalformedFrame | Malformed frames are rejected without panic. |
| W14-TestRejectOversizedAllocation | §9 | TestRejectOversizedAllocation | Parser never allocates beyond configured limits. |
| W14-TestZeroizationAfterUse | §9 | TestZeroizationAfterUse | Temporary plaintext buffers are cleared after use. |
| W14-TestRejectUnusedBytesInBuffers | §9 | TestRejectUnusedBytesInBuffers | Zero out unused bytes in buffers. This is a top-level test, remove if implemented for each workflow. |
| W14-TestNoSecretInLogs | §9 | TestNoSecretInLogs | Logs contain no secret payloads. |
| W14-TestPeerCredGate | §9 | TestPeerCredGate | Only authorized peer credentials are accepted. |
| W14-TestPermissions0600 | §9 | TestPermissions0600 | Endpoint, checkpoint, and master key files are created with restrictive permissions. |
| W14-TestAtomicCheckpointRecovery | §9 | TestAtomicCheckpointRecovery | A failed flush does not replace the last valid checkpoint. |
| W14-TestUserPermissionBoundary | §9 | TestUserPermissionBoundary | Only the owning user or explicitly authorized principal can use the API. |
| W14-TestSecretInputNeverInArgs | §9 | TestSecretInputNeverInArgs | The CLI rejects attempts to pass secret values as command-line arguments. |
| B15-BenchmarkBurstPutManyApps | §10 | BenchmarkBurstPutManyApps | Measures average SET latency and throughput across many mock apps. |
| B15-BenchmarkBurstGetManyApps | §10 | BenchmarkBurstGetManyApps | Measures average GET latency and throughput across many mock apps. |
| B15-BenchmarkRenewBurstManyApps | §10 | BenchmarkRenewBurstManyApps | Measures renewal latency under burst load. |
| B15-BenchmarkListTreeManyApps | §10 | BenchmarkListTreeManyApps | Measures list/tree rendering cost under many namespaces. |

## 15. Final verification

- [ ] Run all unit tests, integration tests, and race-sensitive tests.
- [ ] Verify all workflows pass end-to-end from clean start to shutdown and recovery.
- [ ] Verify the final binary works in a minimal container image.
- [ ] Verify the client library and CLI remain protocol-compatible with the daemon.