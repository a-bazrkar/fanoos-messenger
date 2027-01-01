# User watchers

In-memory per-connection subscription registry storing **who each WebSocket connection is watching** along with the **resolved `WatchAccess`** for that edge.

Presence (`user.presence_changed`), last seen (`user.last_seen_updated`), and future profile updates are broadcast **per connection** straight from memory with zero DB queries on publish. Wire contract & client rules: [watchers-contract.md](watchers-contract.md). WebSocket transport: [websocket.md](websocket.md).

---

## 1. Under the hood

`subscription.Registry[K comparable, M any]` (`internal/packages/subscription`) keeps two maps and a metadata version counter behind one `sync.RWMutex`:

```go
type connEntry[K comparable] struct {
	viewer  K
	targets map[K]struct{}
}

type edge[K comparable, M any] struct {
	viewer K
	meta   M
}

type Registry[K comparable, M any] struct {
	mu         sync.RWMutex
	maxPerConn int
	version    uint64
	byConn     map[string]*connEntry[K]     // connID -> viewer + watched targets
	byTarget   map[K]map[string]edge[K, M]  // target -> connID -> {viewer, meta}
}
```

In `internal/service`, `K = id.User` and `M = domain.WatchAccess`:

```go
type WatchAccess struct {
	Presence bool
	LastSeen bool
	Blocked  bool
}
```

Why this shape:

- **Zero DB queries on publish**: `MatchingConns(target, pred)` takes `RLock` and returns matching `connID`s directly (`a.Presence`, `a.LastSeen`, `!a.Blocked`), which `Hub.SendToConns` delivers via an `O(1)` `byID` lookup.
- **Per-connection isolation**: each browser tab or device keeps its own watch list in `byConn[connID]`, so Tab A and Tab B only receive events for what is actually on their own screen.
- **All watched users stay in the set**: even when `WatchAccess{Presence: false, LastSeen: false}` (or `Blocked: true`), the edge remains in `byConn` / `byTarget`. Public profile fields and future access upgrades (unblock, friend accept, visibility widened) take effect automatically without the client watching again.
- **Memory reclamation**: empty inner maps (`byTarget[target]`, `byConn[connID]`) are deleted immediately on remove, empty set, replace, or disconnect.

### Closing the two concurrency races

1. **Late `user.watch.add` / `user.watch.set` handler vs. closing socket**: `Hub.remove(conn)` always runs before `onDisconnect` (`HandleDisconnect` → `UnsubscribeConn`). `Subscribe` and `Replace` invoke `alive()` (`sessions.HasConn(userID, connID)`) **while holding `Registry.mu`**, so a late handler running after disconnect sees `alive() == false` and becomes a no-op. Lock order is strictly `Registry.mu` → `Hub.mu.RLock` (never reversed).
2. **Stale `WatchAccess` vs. concurrent block / friendship / settings write**: add and set snapshot `ver := watchers.Version()` *before* reading DB and pass `ver` into `Subscribe` / `Replace`. Every mutator (`UpdateSettings`, `BlockUser`, `UnblockUser`, `AcceptFriendRequest`, `RemoveFriendship`) bumps `version` atomically under `Registry.mu` *after* its DB write commits (`BumpAndTargetViewers` / `BumpAndHasPair` / `UpdateTarget` / `UpdatePair`). If a concurrent write happened mid-resolve, the registry returns `ErrStale` and the service re-reads fresh DB state and retries.

---

## 2. Implementation flow

### Wiring (`cmd/command/server.go`)

```go
watchers := subscription.New[id.User, domain.WatchAccess](cfg.Watch.MaxPerConn)
```

Mounted in `internal/transport/ws/router.go` with per-connection rate limiting (`10/s`, burst `20`):

- `user.watch.set` → `h.SetWatchedUsers`
- `user.watch.add` → `h.AddWatchedUsers`
- `user.watch.remove` → `h.RemoveWatchedUsers`
- `user.watch.get` → `h.GetWatchedUsers`

### Set (`Service.SetWatchedUsers`)

1. Dedup and skip self. An empty resulting list clears this connection's watches and returns `{count:0, limit, items:[]}`. The socket stays open.
2. If the unique requested IDs exceed `limit`, return `user.watch_limit_exceeded` before DB work.
3. Snapshot `ver := s.watchers.Version()`.
4. Batch-load the full requested set in 4 indexed queries:
   - `UserSettings.GetByUserIDs`
   - `UserPresence.GetByUserIDs`
   - `UserFriendship.ListAcceptedFriendIDs(viewer)`
   - `UserBlock.ListBlockedUserIDs(viewer)`
5. Resolve `WatchAccess` and build visible `WatchSnapshot`s for each existing target.
6. Call `watchers.Replace(connID, viewer, items, ver, alive)` (retrying on `ErrStale`, mapping `ErrLimit` → `user.watch_limit_exceeded`).
7. Return `{count, limit, items}` for the resulting set.

### Add (`Service.AddWatchedUsers`)

1. Dedup and skip self, then drop IDs this connection is already watching.
2. If nothing new remains, return the current count and `items: []`.
3. Resolve only the newcomers with the same 4 queries, then `watchers.Subscribe`.
4. Return `{count, limit, items}` where `items` contains snapshots for newly added users only.

### Live access sync & transitions (`internal/service/shared_watch.go`)

- **`UpdateSettings`** (when visibility changes): calls `syncSettings` (bumps version + fetches watching viewers; skips DB if none), re-resolves `WatchAccess` via `UpdateTarget`, and pushes transition frames before any `PresenceMode` publish.
- **`BlockUser`**: calls `syncBlock` (0 DB queries; updates both directions via `UpdatePair` to `WatchAccess{Blocked: true}` and pushes `null` to any connection that previously had `Presence` or `LastSeen`).
- **`UnblockUser`, `AcceptFriendRequest`, `SendFriendRequest` (auto-accept), `RemoveFriendship`**: calls `syncPair` (bumps version + checks both directions via `BumpAndHasPair`; skips DB if neither is watching), re-resolves `WatchAccess` via `UpdatePair`, and pushes transitions.

Transition pushes (`publishTransitions`):
- `Presence`: `true → false` pushes `user.presence_changed` with `status: null`; `false → true` pushes current effective status.
- `LastSeen`: `true → false` pushes `user.last_seen_updated` with `last_seen_at: null`; `false → true` pushes current `last_seen_at` (when non-nil).

### Publish & disconnect

- **Publish**: `publishPresence` / `publishLastSeen` read `MatchingConns` and call `Publisher.PublishEventToConns` → `Hub.SendToConns` (zero DB queries).
- **Disconnect**: `HandleDisconnect` calls `watchers.UnsubscribeConn(connID)` unconditionally at the top, even when the user still has other tabs open. `websocket.Conn.exit()` fires `onDisconnect` only for connections that actually completed connect, and exactly once.
