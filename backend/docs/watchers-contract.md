# Watchers: Frontend–Backend Contract

Contract between clients and the WebSocket server for per-connection user watching (`user.subscribe`, `user.unsubscribe`, `user.clear`, `user.list`). Internals: [watchers.md](watchers.md).

---

## 1. Ownership Model

- **Client owns**: declaring which user IDs are currently visible on *this specific connection* (tab or device), refcounting overlapping UI views, batching/debouncing calls, staying under `limit`, and reconciling or re-subscribing after reconnect.
- **Server owns**: resolving per-edge `WatchAccess` (`Presence`, `LastSeen`, `Blocked`), keeping it in sync on every settings/block/friendship change, pushing live transitions (including hiding revoked fields), enforcing `USER_WATCH_MAX_PER_CONN`, rate limiting, and cleaning up on disconnect.

**Delivery is strictly per connection and 100% subscription-driven.**
- Tab A watching `[U1, U2]` receives live updates for `U1` and `U2` only.
- Tab B of the same user watching `[U3]` receives live updates for `U3` only.
- Friends and DM peers are not pushed automatically—if a tab displays them, it subscribes to them.
- **No server-side TTL or sliding/LRU eviction**: watched users stay watched until `user.unsubscribe`, `user.clear`, or disconnect.

---

## 2. Wire Contract

### `user.subscribe` (incremental + initial snapshot)

Request:
```json
{"type":"user.subscribe","id":"req-1","data":{"user_ids":["a1b2c3d4e5","f6g7h8i9j0"]}}
```

Reply (when `"id"` is set):
```json
{
  "type": "user.subscribe",
  "id": "req-1",
  "data": {
    "count": 2,
    "limit": 200,
    "items": [
      {"user_id": "a1b2c3d4e5", "status": "online", "last_seen_at": 1700000000000},
      {"user_id": "f6g7h8i9j0", "status": null, "last_seen_at": null}
    ]
  }
}
```

- Adds `user_ids` to this connection's watch set and refreshes metadata for any IDs already watched.
- `items` carries the current visible snapshot for each existing target; `status` and `last_seen_at` are `null` when hidden by visibility settings or blocks.
- Even when both fields are `null`, the target **stays in the connection's watch set** (so future visibility upgrades, unblocks, accepted friend requests, or public profile updates arrive automatically).
- Self user ID, duplicate IDs, and non-existent user IDs are skipped.

### `user.unsubscribe`

Request:
```json
{"type":"user.unsubscribe","id":"req-2","data":{"user_ids":["a1b2c3d4e5"]}}
```

Reply:
```json
{"type":"user.unsubscribe","id":"req-2","data":{"count":1,"limit":200}}
```

- Removes `user_ids` from this connection's watch set. Unknown IDs are ignored. Never returns a limit error.

### `user.clear`

Request:
```json
{"type":"user.clear","id":"req-3"}
```

Reply:
```json
{"type":"user.clear","id":"req-3","data":{"count":0,"limit":200}}
```

- Clears all watched users on this connection (recovery escape hatch if client/server state ever drifts).

### `user.list`

Request:
```json
{"type":"user.list","id":"req-4"}
```

Reply:
```json
{"type":"user.list","id":"req-4","data":{"count":1,"limit":200,"user_ids":["f6g7h8i9j0"]}}
```

- Returns the exact `user_ids` the server currently holds for this connection so the client can verify or reconcile sync state.

---

## 3. Push Events & Live Privacy Transitions

| Event | Normal payload | Revoked/hidden payload |
| --- | --- | --- |
| `user.presence_changed` | `{"user_id": "...", "status": "online" \| "dnd" \| "offline"}` | `{"user_id": "...", "status": null}` |
| `user.last_seen_updated` | `{"user_id": "...", "last_seen_at": 1700000000000}` | `{"user_id": "...", "last_seen_at": null}` |

When a watched target changes visibility settings, blocks/unblocks the viewer, or friends/unfriends the viewer:
- **Access revoked (`true → false`)**: server immediately pushes `status: null` and/or `last_seen_at: null` to every watching connection so the UI clears the badge/timestamp immediately.
- **Access granted (`false → true`)**: server immediately pushes the current effective `status` and/or `last_seen_at` to every watching connection.

---

## 4. Cap, Errors & Rate Limits

When `current_count + new_unique_ids > limit` (`USER_WATCH_MAX_PER_CONN`, default `200`):
- Returns error frame with key `user.watch_limit_exceeded` (code `10018`) and **leaves the socket open**.
- **Atomic**: nothing from the rejected batch is added; existing watches are unchanged.
- Re-subscribing to already-watched IDs while at `limit` still succeeds (`new_unique_ids == 0`).

| Key | Cause | Socket |
| --- | --- | --- |
| `validation.invalid_input` | Empty `user_ids`, missing `data`, null element, or malformed hashid | Stays open |
| `user.watch_limit_exceeded` | Batch would push connection over `limit` | Stays open |
| `rate_limit.exceeded` | Exceeded `10 req/s` (burst `20`) per method on this connection (`retry_after_ms` set) | Stays open |

---

## 5. Client Rules

1. **Central per-tab refcounted store**: keep one `Map<UserID, refCount>` per tab/connection. Send `user.subscribe` on `0 → 1` and `user.unsubscribe` on `1 → 0`.
2. **Unsubscribe before subscribe on scroll**: when a virtualized list scrolls, batch and debounce (~100–250 ms) and send `user.unsubscribe` for leaving rows *before* `user.subscribe` for entering rows so freed slots are available first.
3. **Use `items` directly**: apply the `items` snapshot from `user.subscribe`'s reply straight into local state (and treat `status: null` / `last_seen_at: null` as hidden in both `items` and push events).
4. **Stay in sync**: compare local set size with the returned `count` / `limit`; if they ever diverge, call `user.list` to reconcile or `user.clear` + `user.subscribe` to reset cleanly.
5. **Reconnect recovery**: watches belong to one socket; on every reconnect, re-send `user.subscribe` for all currently refcounted IDs (which also refreshes their snapshots in one round-trip).
