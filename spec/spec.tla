---- MODULE spec ----
\* Unified TLA+ specification for the Keybox secret agent.
\*
\* Models five critical concerns:
\*   (1) Startup: secrets flow disk -> memory -> kernel, then memory zeroed.
\*       Auto mode removes checkpoint after restore (least-secure path hardened).
\*   (2) Shutdown: atomic checkpoint flush with drain timeout.
\*   (3) Concurrency: bounded client access with per-app namespace isolation.
\*   (4) Crash: SIGKILL / power loss never corrupts checkpoint.
\*   (5) Lock/Unlock: locked state persists through shutdown.
\*
\* Workflow mapping (9 SPEC.md workflows -> 4 action groups):
\*   Startup    <- §5 Startup, §10 Checkpoint removal, §13 Systemd
\*   Client ops <- §6 Transport/Handshake, §7 Secret ops, §8 Renewal
\*   Lock/Unlock <- §11 Lock/Unlock
\*   Shutdown   <- §9 Checkpoint flush, §12 Graceful shutdown

EXTENDS Naturals, FiniteSets

CONSTANTS
    Clients,         \* Finite set of client identifiers (app IDs)
    Keys,            \* Finite set of key names
    MaxInflight      \* Agent's global concurrency limit (>= 1)
                     \* Distinct from the per-client limit (1 request per client).
                     \* When MaxInflight < |Clients|, models backpressure.
                     \* When MaxInflight >= |Clients|, per-client limit dominates.

ASSUME /\ IsFiniteSet(Clients)
       /\ IsFiniteSet(Keys)
       /\ Keys /= {}
       /\ MaxInflight \in Nat \ {0}

\* ---------------------------------------------------------------------------
\* Variables
\* ---------------------------------------------------------------------------

VARIABLES
    pc,              \* Agent lifecycle phase
    mode,            \* Persistence mode: "auto" | "pass"
    locked,          \* Agent is locked (survives phase changes)
    appKeys,         \* Per-app keys in kernel: [Clients -> SUBSET Keys]
    inMem,           \* Plaintext secrets in agent heap (MUST be transient)
    onDisk,          \* Encrypted checkpoint exists on disk
    diskOk,          \* Checkpoint integrity (not partial / corrupt)
    socketBound,     \* Unix socket is listening
    connected,       \* Connected clients (subset of Clients)
    inflight,        \* In-flight requests (subset of connected)
    watching,        \* Clients with active WatchRenew registrations
    restarting       \* System is restarting (reboot / container restart)

vars == <<pc, mode, locked, appKeys, inMem, onDisk, diskOk,
          socketBound, connected, inflight, watching, restarting>>

\* ---------------------------------------------------------------------------
\* Derived operators
\* ---------------------------------------------------------------------------

\* Secrets present in at least one app keyring
InKernel == \E c \in Clients : appKeys[c] /= {}

\* All keyrings empty
EmptyKeys == [c \in Clients |-> {}]

\* ---------------------------------------------------------------------------
\* Phase space
\* ---------------------------------------------------------------------------

Phases == {
    \* Startup
    "Init", "Decrypt", "Load", "MemCleared", "SnapHandled",
    \* Operational
    "Ready", "Locked",
    \* Shutdown
    "Draining", "Reading", "Encrypting", "Writing", "Cleaned",
    \* Terminal
    "Exited", "Failed"
}

\* ---------------------------------------------------------------------------
\* Type invariant
\* ---------------------------------------------------------------------------

TypeOK ==
    /\ pc \in Phases
    /\ mode \in {"auto", "pass"}
    /\ locked \in BOOLEAN
    /\ appKeys \in [Clients -> SUBSET Keys]
    /\ inMem \in BOOLEAN
    /\ onDisk \in BOOLEAN
    /\ diskOk \in BOOLEAN
    /\ socketBound \in BOOLEAN
    /\ connected \subseteq Clients
    /\ inflight \subseteq connected
    /\ watching \subseteq connected
    /\ restarting \in BOOLEAN

\* ===========================================================================
\* INITIAL STATE
\* ===========================================================================

Init ==
    /\ pc = "Init"
    /\ mode \in {"auto", "pass"}
    /\ locked = FALSE
    /\ appKeys = EmptyKeys          \* No keys in kernel yet
    /\ inMem = FALSE
    /\ onDisk \in BOOLEAN           \* May have a prior checkpoint
    /\ diskOk \in BOOLEAN           \* May be corrupt from prior crash
    /\ socketBound = FALSE
    /\ connected = {}
    /\ inflight = {}
    /\ watching = {}
    /\ restarting \in BOOLEAN

\* ===========================================================================
\* STARTUP (SPEC.md §5, §10, §13)
\*
\* Secret flow: disk -> memory -> kernel -> memory cleared -> disk removed
\* Auto mode (least secure) is hardened: checkpoint removed after restore
\* when the system is NOT restarting.
\* ===========================================================================

\* Has valid checkpoint -> begin decrypting secrets into memory
StartWithCheckpoint ==
    /\ pc = "Init"
    /\ onDisk /\ diskOk
    /\ pc' = "Decrypt"
    /\ inMem' = TRUE               \* Secrets enter agent memory (plaintext!)
    /\ UNCHANGED <<mode, locked, appKeys, onDisk, diskOk, socketBound,
                   connected, inflight, watching, restarting>>

\* No checkpoint -> empty-state startup
StartWithoutCheckpoint ==
    /\ pc = "Init"
    /\ ~onDisk
    /\ pc' = "SnapHandled"
    /\ UNCHANGED <<mode, locked, appKeys, inMem, onDisk, diskOk, socketBound,
                   connected, inflight, watching, restarting>>

\* Corrupt checkpoint -> fail closed (§14.3 item 9)
StartFailCorrupt ==
    /\ pc = "Init"
    /\ onDisk /\ ~diskOk
    /\ pc' = "Failed"
    /\ UNCHANGED <<mode, locked, appKeys, inMem, onDisk, diskOk, socketBound,
                   connected, inflight, watching, restarting>>

\* Passphrase mode: block until passphrase provided.
\* Socket IS bound so that unlock commands can arrive.
StartPassphraseBlocked ==
    /\ pc = "Init"
    /\ mode = "pass"
    /\ onDisk /\ diskOk
    /\ pc' = "Locked"
    /\ locked' = TRUE
    /\ socketBound' = TRUE
    /\ UNCHANGED <<mode, appKeys, inMem, onDisk, diskOk,
                   connected, inflight, watching, restarting>>

\* Restore: memory -> kernel keyrings.
\* Non-deterministic: restored keys model arbitrary checkpoint content.
\* Each client gets its OWN keyring (namespace isolation by construction).
LoadToKernel ==
    /\ pc = "Decrypt"
    /\ inMem
    /\ pc' = "Load"
    /\ \E restored \in [Clients -> SUBSET Keys] :
        /\ restored /= EmptyKeys     \* At least some data was checkpointed
        /\ appKeys' = restored
    /\ UNCHANGED <<mode, locked, inMem, onDisk, diskOk, socketBound,
                   connected, inflight, watching, restarting>>

\* CRITICAL: wipe plaintext from agent memory after kernel load
ClearMemAfterRestore ==
    /\ pc = "Load"
    /\ InKernel
    /\ pc' = "MemCleared"
    /\ inMem' = FALSE               \* Agent heap zeroed
    /\ UNCHANGED <<mode, locked, appKeys, onDisk, diskOk, socketBound,
                   connected, inflight, watching, restarting>>

\* Auto + not restarting -> remove checkpoint (kernel is sole owner now)
RemoveCheckpoint ==
    /\ pc = "MemCleared"
    /\ ~socketBound                 \* Initial startup path, not unlock-restore
    /\ mode = "auto"
    /\ ~restarting
    /\ pc' = "SnapHandled"
    /\ onDisk' = FALSE              \* Checkpoint deleted from disk
    /\ UNCHANGED <<mode, locked, appKeys, inMem, diskOk, socketBound,
                   connected, inflight, watching, restarting>>

\* Keep checkpoint on disk (passphrase mode OR system restarting)
KeepCheckpoint ==
    /\ pc = "MemCleared"
    /\ ~socketBound                 \* Initial startup path
    /\ (mode = "pass" \/ restarting)
    /\ pc' = "SnapHandled"
    /\ UNCHANGED <<mode, locked, appKeys, inMem, onDisk, diskOk, socketBound,
                   connected, inflight, watching, restarting>>

\* Unlock-restore path done (socket already bound) -> resume serving
FinishUnlockRestore ==
    /\ pc = "MemCleared"
    /\ socketBound                  \* Socket was already bound -> unlock path
    /\ pc' = "Ready"
    /\ locked' = FALSE              \* Unlock completes here
    /\ UNCHANGED <<mode, appKeys, inMem, onDisk, diskOk, socketBound,
                   connected, inflight, watching, restarting>>

\* Bind socket and announce readiness (systemd notify)
BindAndReady ==
    /\ pc = "SnapHandled"
    /\ ~inMem                       \* Memory MUST be clean before serving
    /\ pc' = "Ready"
    /\ socketBound' = TRUE
    /\ UNCHANGED <<mode, locked, appKeys, inMem, onDisk, diskOk,
                   connected, inflight, watching, restarting>>

\* ===========================================================================
\* CLIENT OPS (SPEC.md §6 Transport, §7 Secret ops, §8 Renewal)
\*
\* Each client operates on its OWN namespace only.
\* Complete(c) uses [appKeys EXCEPT ![c] = ...], ensuring isolation:
\*   - only client c's keyring is modified
\*   - all other clients' keyrings are structurally unchanged
\* Peer credential check (SO_PEERCRED) is implicit in Connect.
\* MaxInflight models bounded concurrency / backpressure (§3.7).
\* ===========================================================================

\* Client connects (peer credential + handshake implicit)
Connect(c) ==
    /\ pc = "Ready"
    /\ socketBound
    /\ c \notin connected
    /\ connected' = connected \cup {c}
    /\ UNCHANGED <<pc, mode, locked, appKeys, inMem, onDisk, diskOk,
                   socketBound, inflight, watching, restarting>>

\* Client disconnects (must complete in-flight first)
Disconnect(c) ==
    /\ c \in connected
    /\ c \notin inflight
    /\ connected' = connected \ {c}
    /\ watching' = watching \ {c}   \* Cancel any active WatchRenew
    /\ UNCHANGED <<pc, mode, locked, appKeys, inMem, onDisk, diskOk,
                   socketBound, inflight, restarting>>

\* Client starts a request (bounded concurrency)
Request(c) ==
    /\ pc = "Ready"
    /\ socketBound
    /\ c \in connected
    /\ c \notin inflight
    /\ Cardinality(inflight) < MaxInflight
    /\ inflight' = inflight \cup {c}
    /\ UNCHANGED <<pc, mode, locked, appKeys, inMem, onDisk, diskOk,
                   socketBound, connected, watching, restarting>>

\* Write operation completes (SET / DELETE / RENEW / MOVE / UNLINK).
\* Modifies ONLY the requesting client's keyring.
\* The [EXCEPT ![c]] construct is the structural guarantee of namespace isolation.
\*
\* The client library serializes writes: at most one write in-flight per client.
\* This is already enforced by Request(c) requiring c \notin inflight.
\* If the client library detects a concurrent write attempt, it produces a
\* warning and retries after the in-flight write completes.
WriteComplete(c) ==
    /\ c \in inflight
    /\ \E k \in Keys :
        \/ appKeys' = [appKeys EXCEPT ![c] = appKeys[c] \cup {k}]   \* SET
        \/ appKeys' = [appKeys EXCEPT ![c] = appKeys[c] \ {k}]      \* DELETE
    /\ inflight' = inflight \ {c}
    /\ UNCHANGED <<pc, mode, locked, inMem, onDisk, diskOk,
                   socketBound, connected, watching, restarting>>

\* Read operation completes (GET / INFO / LIST).
\* Kernel state is unchanged — reads never modify any keyring.
\* The client library allows concurrent reads from the same client,
\* but the model conservatively limits each client to 1 inflight request.
\* This is safe because reads do not affect any safety invariant.
ReadComplete(c) ==
    /\ c \in inflight
    /\ inflight' = inflight \ {c}
    /\ UNCHANGED <<pc, mode, locked, appKeys, inMem, onDisk, diskOk,
                   socketBound, connected, watching, restarting>>

\* ===========================================================================
\* WATCHRENEW (SPEC.md §6 — client-side timer-driven renewal)
\*
\* WatchRenew is a client-library feature: a background goroutine per watched
\* key calls a user-supplied callback before TTL expires, then issues a Renew
\* (write) to the agent. Implemented with stdlib time.Timer + goroutine,
\* no external dependency (gocron not needed).
\*
\* From the agent's perspective, WatchFire produces a normal write request.
\* The model verifies that watched renewals respect write serialization,
\* lock state, and shutdown ordering.
\* ===========================================================================

\* Client registers a WatchRenew for one of its keys
WatchRegister(c) ==
    /\ pc = "Ready"
    /\ c \in connected
    /\ c \notin watching
    /\ watching' = watching \cup {c}
    /\ UNCHANGED <<pc, mode, locked, appKeys, inMem, onDisk, diskOk,
                   socketBound, connected, inflight, restarting>>

\* WatchRenew timer fires: issues a write request (same pipeline as Request)
\* Respects write serialization: c must not already be inflight.
WatchFire(c) ==
    /\ pc = "Ready"
    /\ socketBound
    /\ c \in watching
    /\ c \in connected
    /\ c \notin inflight              \* Write serialization
    /\ Cardinality(inflight) < MaxInflight
    /\ inflight' = inflight \cup {c}
    /\ UNCHANGED <<pc, mode, locked, appKeys, inMem, onDisk, diskOk,
                   socketBound, connected, watching, restarting>>

\* Client cancels a WatchRenew (context cancellation or explicit stop)
WatchCancel(c) ==
    /\ c \in watching
    /\ watching' = watching \ {c}
    /\ UNCHANGED <<pc, mode, locked, appKeys, inMem, onDisk, diskOk,
                   socketBound, connected, inflight, restarting>>

\* ===========================================================================
\* LOCK / UNLOCK (SPEC.md §11)
\*
\* locked boolean persists across phase changes (including shutdown).
\* Lock: refuse ops, close connections. Kernel retains secrets.
\* Unlock auto: immediate resume.
\* Unlock pass: rehydrate from checkpoint if kernel is empty.
\* ===========================================================================

\* Lock agent: close all connections, refuse operations
DoLock ==
    /\ pc = "Ready"
    /\ inflight = {}                \* Drain in-flight first
    /\ pc' = "Locked"
    /\ locked' = TRUE
    /\ connected' = {}
    /\ watching' = {}               \* Cancel all watches
    /\ UNCHANGED <<mode, appKeys, inMem, onDisk, diskOk,
                   socketBound, inflight, restarting>>

\* Unlock automatic mode: always immediate (§11.3 item 3)
UnlockAuto ==
    /\ pc = "Locked"
    /\ mode = "auto"
    /\ pc' = "Ready"
    /\ locked' = FALSE
    /\ UNCHANGED <<mode, appKeys, inMem, onDisk, diskOk,
                   socketBound, connected, inflight, watching, restarting>>

\* Unlock passphrase mode: kernel has data or nothing to restore
UnlockPassDirect ==
    /\ pc = "Locked"
    /\ mode = "pass"
    /\ (InKernel \/ ~onDisk)        \* Secrets in kernel, or nothing to restore
    /\ pc' = "Ready"
    /\ locked' = FALSE
    /\ UNCHANGED <<mode, appKeys, inMem, onDisk, diskOk,
                   socketBound, connected, inflight, watching, restarting>>

\* Unlock passphrase mode: kernel empty, rehydrate from checkpoint
UnlockPassRestore ==
    /\ pc = "Locked"
    /\ mode = "pass"
    /\ ~InKernel
    /\ onDisk /\ diskOk
    /\ pc' = "Decrypt"              \* Re-enter restore path
    /\ inMem' = TRUE
    \* locked stays TRUE until FinishUnlockRestore completes
    /\ UNCHANGED <<mode, locked, appKeys, onDisk, diskOk,
                   socketBound, connected, inflight, watching, restarting>>

\* ===========================================================================
\* SHUTDOWN (SPEC.md §9, §12)
\*
\* Secret flow: kernel -> memory -> encrypt -> atomic disk write -> mem cleared
\* Atomic write models: write-to-temp + fsync + atomic rename.
\* On failure: old checkpoint preserved, memory STILL cleared.
\*
\* (E) locked is never changed during shutdown — if the agent was locked
\*     before shutdown, it stays locked. All shutdown actions have
\*     UNCHANGED locked, verified by inspection.
\* ===========================================================================

\* Shutdown signal (SIGTERM / SIGINT / systemd stop)
ShutdownSignal ==
    /\ pc \in {"Ready", "Locked"}
    /\ pc' = "Draining"
    /\ UNCHANGED <<mode, locked, appKeys, inMem, onDisk, diskOk,
                   socketBound, connected, inflight, watching, restarting>>

\* All in-flight drained -> begin flush if kernel has data, else skip
DrainComplete ==
    /\ pc = "Draining"
    /\ inflight = {}
    /\ pc' = IF InKernel THEN "Reading" ELSE "Cleaned"
    /\ connected' = {}              \* Force-close remaining connections
    /\ watching' = {}               \* All watches cancelled
    /\ UNCHANGED <<mode, locked, appKeys, inMem, onDisk, diskOk,
                   socketBound, inflight, restarting>>

\* (D) Drain timeout: inflight requests hang, force-abandon and proceed
DrainTimeout ==
    /\ pc = "Draining"
    /\ inflight /= {}              \* Timeout because drain hasn't completed
    /\ pc' = IF InKernel THEN "Reading" ELSE "Cleaned"
    /\ connected' = {}
    /\ inflight' = {}              \* Abandon in-flight requests
    /\ watching' = {}              \* All watches cancelled
    /\ UNCHANGED <<mode, locked, appKeys, inMem, onDisk, diskOk,
                   socketBound, restarting>>

\* Read secrets from kernel into memory for encryption
FlushRead ==
    /\ pc = "Reading"
    /\ InKernel
    /\ pc' = "Encrypting"
    /\ inMem' = TRUE                \* Plaintext briefly in agent memory
    /\ UNCHANGED <<mode, locked, appKeys, onDisk, diskOk,
                   socketBound, connected, inflight, watching, restarting>>

\* Encrypt plaintext in memory
FlushEncrypt ==
    /\ pc = "Encrypting"
    /\ inMem
    /\ pc' = "Writing"
    /\ UNCHANGED <<mode, locked, appKeys, inMem, onDisk, diskOk,
                   socketBound, connected, inflight, watching, restarting>>

\* ATOMIC checkpoint write (write-to-temp + fsync + rename)
FlushWriteOk ==
    /\ pc = "Writing"
    /\ pc' = "Cleaned"
    /\ onDisk' = TRUE               \* New checkpoint materialized
    /\ diskOk' = TRUE               \* Atomic => always valid
    /\ inMem' = FALSE               \* Wipe memory after write
    /\ UNCHANGED <<mode, locked, appKeys, socketBound,
                   connected, inflight, watching, restarting>>

\* Flush write fails: old checkpoint preserved, memory STILL cleared
FlushWriteFail ==
    /\ pc = "Writing"
    /\ pc' = "Cleaned"
    /\ inMem' = FALSE               \* MUST clear even on failure
    /\ UNCHANGED <<mode, locked, appKeys, onDisk, diskOk,
                   socketBound, connected, inflight, watching, restarting>>

\* Close socket, exit process
CloseAndExit ==
    /\ pc = "Cleaned"
    /\ ~inMem                       \* Memory must be clean
    /\ pc' = "Exited"
    /\ socketBound' = FALSE
    /\ UNCHANGED <<mode, locked, appKeys, inMem, onDisk, diskOk,
                   connected, inflight, watching, restarting>>

\* ===========================================================================
\* CRASH (A): SIGKILL / power loss at any non-terminal phase
\*
\* The process dies instantly. OS reclaims heap (inMem cleared).
\* Disk state is preserved as-is: the atomic write-rename pattern ensures
\* no partial checkpoint can exist. If a temp file was being written,
\* it is simply abandoned (not renamed to checkpoint path).
\* Kernel keyrings (appKeys) become irrelevant — process is dead.
\* ===========================================================================

Crash ==
    /\ pc \notin {"Exited", "Failed"}
    /\ pc' = "Failed"
    /\ socketBound' = FALSE         \* Socket gone with process
    /\ inMem' = FALSE               \* Heap reclaimed by OS
    /\ connected' = {}              \* All connections severed
    /\ inflight' = {}               \* All requests abandoned
    /\ watching' = {}               \* All watches dead with process
    \* Disk preserved: onDisk, diskOk unchanged (atomic write-rename)
    /\ UNCHANGED <<mode, locked, appKeys, onDisk, diskOk, restarting>>

\* ===========================================================================
\* TERMINAL STATES (stuttering to avoid spurious deadlock reports)
\* ===========================================================================

Terminated ==
    /\ pc \in {"Exited", "Failed"}
    /\ UNCHANGED vars

\* ===========================================================================
\* NEXT-STATE RELATION
\* ===========================================================================

Next ==
    \* Startup
    \/ StartWithCheckpoint
    \/ StartWithoutCheckpoint
    \/ StartFailCorrupt
    \/ StartPassphraseBlocked
    \/ LoadToKernel
    \/ ClearMemAfterRestore
    \/ RemoveCheckpoint
    \/ KeepCheckpoint
    \/ FinishUnlockRestore
    \/ BindAndReady
    \* Client operations
    \/ \E c \in Clients : Connect(c)
    \/ \E c \in Clients : Disconnect(c)
    \/ \E c \in Clients : Request(c)
    \/ \E c \in Clients : WriteComplete(c)
    \/ \E c \in Clients : ReadComplete(c)
    \* WatchRenew
    \/ \E c \in Clients : WatchRegister(c)
    \/ \E c \in Clients : WatchFire(c)
    \/ \E c \in Clients : WatchCancel(c)
    \* Lock / Unlock
    \/ DoLock
    \/ UnlockAuto
    \/ UnlockPassDirect
    \/ UnlockPassRestore
    \* Shutdown
    \/ ShutdownSignal
    \/ DrainComplete
    \/ DrainTimeout
    \/ FlushRead
    \/ FlushEncrypt
    \/ FlushWriteOk
    \/ FlushWriteFail
    \/ CloseAndExit
    \* Crash
    \/ Crash
    \* Terminal
    \/ Terminated

\* ===========================================================================
\* SPECIFICATION
\* ===========================================================================

Spec == Init /\ [][Next]_vars /\ WF_vars(Next)

\* ===========================================================================
\* SAFETY INVARIANTS
\* ===========================================================================

\* S1: No plaintext in agent memory when serving
MemCleanAtRest ==
    pc = "Ready" => ~inMem

\* S2: Auto mode removes checkpoint after restore (least-secure mode hardened).
\*     Secrets must NOT linger on disk when the kernel owns them.
AutoModeCleanDisk ==
    (pc = "Ready" /\ mode = "auto" /\ ~restarting /\ InKernel) => ~onDisk

\* S3: Agent writes never corrupt checkpoint (atomic write-rename).
\*     Excluded in Init (may inherit corrupt checkpoint) and Failed
\*     (may have entered Failed from Init via StartFailCorrupt).
\*     Crash preserves onDisk/diskOk (UNCHANGED), so if S3 held
\*     before crash it holds after — verified by construction.
CheckpointNeverCorrupt ==
    pc \notin {"Init", "Failed"} => (onDisk => diskOk)

\* S4: Locked agent has no connected clients
LockedIsolated ==
    pc = "Locked" => connected = {}

\* S5: In-flight requests only during Ready or Draining
InflightBounded ==
    inflight /= {} => pc \in {"Ready", "Draining"}

\* S6: Memory clean at exit
ExitMemClean ==
    pc = "Exited" => ~inMem

\* S7: Socket closed at exit
ExitSocketClosed ==
    pc = "Exited" => ~socketBound

\* S8: Global concurrency bound always respected
ConcurrencyBound ==
    Cardinality(inflight) <= MaxInflight

\* S9: Ready implies unlocked.
\*     All paths to Ready set locked = FALSE (FinishUnlockRestore,
\*     UnlockAuto, UnlockPassDirect) or never set it TRUE (BindAndReady
\*     from startup where locked starts FALSE).
ReadyImpliesUnlocked ==
    pc = "Ready" => ~locked

\* S10: If agent was locked when shutdown started, no clients remain.
\*     DoLock clears connected; ShutdownSignal preserves it;
\*     no Connect is possible (requires pc = "Ready").
LockedShutdownNoClients ==
    (locked /\ pc \in {"Draining", "Reading", "Encrypting",
                        "Writing", "Cleaned"})
        => connected = {}

\* S11: Per-app namespace isolation.
\*     appKeys : [Clients -> SUBSET Keys] provides structural isolation.
\*     Complete(c) uses [EXCEPT ![c]], touching ONLY client c's keyring.
\*     This invariant confirms the function typing is preserved.
NamespaceIsolation ==
    appKeys \in [Clients -> SUBSET Keys]

\* S12: Watched clients must be connected.
\*     WatchRegister requires c \in connected. Disconnect and DoLock
\*     remove from watching. Crash clears watching entirely.
WatchedImpliesConnected ==
    watching \subseteq connected

\* S13: During flush, kernel has data.
\*     DrainComplete/DrainTimeout enter "Reading" only when InKernel holds.
\*     No action modifies appKeys during flush phases (inflight is empty,
\*     so neither WriteComplete nor ReadComplete can fire).
\*
\*     Empty-start-then-shutdown path (no checkpoint, no clients, immediate
\*     shutdown) is valid: DrainComplete sees ~InKernel and jumps straight
\*     to "Cleaned", skipping the flush entirely. The invariant holds
\*     vacuously because pc never enters {"Reading","Encrypting","Writing"}.
FlushHasData ==
    pc \in {"Reading", "Encrypting", "Writing"} => InKernel

\* Combined safety property
Safety ==
    /\ TypeOK
    /\ MemCleanAtRest
    /\ AutoModeCleanDisk
    /\ CheckpointNeverCorrupt
    /\ LockedIsolated
    /\ InflightBounded
    /\ ExitMemClean
    /\ ExitSocketClosed
    /\ ConcurrencyBound
    /\ ReadyImpliesUnlocked
    /\ LockedShutdownNoClients
    /\ NamespaceIsolation
    /\ WatchedImpliesConnected
    /\ FlushHasData

\* ===========================================================================
\* LIVENESS PROPERTIES (under WF_vars(Next))
\* ===========================================================================

\* L1: Agent eventually reaches an operational or terminal state
EventualProgress ==
    <>(pc \in {"Ready", "Locked", "Exited", "Failed"})

\* L2: Once shutdown starts, it eventually reaches a terminal state.
\*     Target includes Failed because Crash can interrupt shutdown.
ShutdownCompletes ==
    (pc = "Draining") ~> (pc \in {"Exited", "Failed"})

====
