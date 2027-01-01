# Watchers: Frontend–Backend Contract

Contract between clients and the WebSocket server for per-connection user watching (`user.watch.set`, `user.watch.add`, `user.watch.remove`, `user.watch.get`). Internals: [watchers.md](watchers.md).

---

## 1. Ownership Model

- **Client owns**: declaring which user IDs are currently visible on *this specific connection* (tab or device), optionally refcounting overlapping UI views when using add/remove, batching/debouncing calls, staying under `limit`, and reconciling or re-watching after reconnect.
- **Server owns**: resolving per-edge `WatchAccess` (`Presence`, `LastSeen`, `Blocked`), keeping it in sync on every settings/block/friendship change, pushing live transitions (including hiding revoked fields), enforcing `USER_WATCH_MAX_PER_CONN`, rate limiting, and cleaning up on disconnect.

**Delivery is strictly per connection and 100% subscription-driven.**
- Tab A watching `[U1, U2]` receives live updates for `U1` and `U2` only.
- Tab B of the same user watching `[U3]` receives live updates for `U3` only.
- Friends and DM peers are not pushed automatically—if a tab displays them, it watches them.
- **No server-side TTL or sliding/LRU eviction**: watched users stay watched until `user.watch.remove`, an empty `user.watch.set`, a replacing `user.watch.set`, or disconnect.

A client may be designed around `user.watch.set` alone. `user.watch.add` and `user.watch.remove` are optional incremental helpers.

---

## 2. Wire Contract

### `user.watch.set` (full replace + snapshots)

Request:
```json
{"type":"user.watch.set","id":"req-1","data":{"user_ids":["a1b2c3d4e5","f6g7h8i9j0"]}}
```

Reply (when `"id"` is set):
```json
{
  "type": "user.watch.set",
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

- Replaces this connection's watch set with `user_ids`.
- `items` carries the current visible snapshot for each accepted target; `status` and `last_seen_at` are `null` when hidden by visibility settings or blocks.
- Even when both fields are `null`, the target **stays in the connection's watch set** (so future visibility upgrades, unblocks, accepted friend requests, or public profile updates arrive automatically).
- Self user ID, duplicate IDs, and non-existent user IDs are skipped.
- Cap applies to the resulting set size. Replacing 200 users with a different 200 succeeds.
- `{"user_ids":[]}` clears this connection's watch list and replies `{count:0, limit, items:[]}`. The socket stays open.
- Missing `user_ids` or omitted `data` is `validation.invalid_input`.

### `user.watch.add` (incremental + newcomer snapshots)

Request:
```json
{"type":"user.watch.add","id":"req-2","data":{"user_ids":["a1b2c3d4e5","k1l2m3n4o5"]}}
```

Reply:
```json
{
  "type": "user.watch.add",
  "id": "req-2",
  "data": {
    "count": 3,
    "limit": 200,
    "items": [
      {"user_id": "k1l2m3n4o5", "status": "offline", "last_seen_at": null}
    ]
  }
}
```

- Adds `user_ids` that this connection is not already watching.
- Already-watched IDs are ignored: they are not reloaded and are omitted from `items`.
- `items` contains snapshots only for newly added users.
- Re-adding only already-watched IDs succeeds with `items: []` and the same `count`.
- Self user ID, duplicate IDs, and non-existent user IDs are skipped.

### `user.watch.remove`

Request:
```json
{"type":"user.watch.remove","id":"req-3","data":{"user_ids":["a1b2c3d4e5"]}}
```

Reply:
```json
{"type":"user.watch.remove","id":"req-3","data":{"count":1,"limit":200}}
```

- Removes `user_ids` from this connection's watch set. Unknown IDs are ignored. Never returns a limit error.

### `user.watch.get`

Request:
```json
{"type":"user.watch.get","id":"req-4"}
```

Reply:
```json
{"type":"user.watch.get","id":"req-4","data":{"count":1,"limit":200,"user_ids":["f6g7h8i9j0"]}}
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

`user.watch.add` fails when `current_count + new_unique_ids > limit`.
`user.watch.set` fails when the resulting accepted set size would exceed `limit` (`USER_WATCH_MAX_PER_CONN`, default `200`).

- Returns error frame with key `user.watch_limit_exceeded` (code `10018`) and **leaves the socket open**.
- **Atomic**: nothing from the rejected batch is applied; existing watches are unchanged.
- Re-adding already-watched IDs while at `limit` still succeeds (`new_unique_ids == 0`).

| Key | Cause | Socket |
| --- | --- | --- |
| `validation.invalid_input` | Missing `user_ids` on set, empty `user_ids` on add/remove, missing `data`, null element, or malformed hashid | Stays open |
| `user.watch_limit_exceeded` | Add would push the connection over `limit`, or set's resulting set would exceed `limit` | Stays open |
| `rate_limit.exceeded` | Exceeded `10 req/s` (burst `20`) per method on this connection (`retry_after_ms` set) | Stays open |

---

## 5. Client Rules

1. **Set-only client**: keep the union of users visible on this tab. Debounce and send `user.watch.set` with that full union. Send `{"user_ids":[]}` to watch nobody. On reconnect, send one set of the current visible IDs.
2. **Optional add/remove**: keep one `Map<UserID, refCount>` per tab/connection. Send `user.watch.add` on `0 → 1` and `user.watch.remove` on `1 → 0`. Apply add `items` as newcomers only.
3. **Use `items` directly**: apply snapshots from `user.watch.set` or `user.watch.add` into local state (and treat `status: null` / `last_seen_at: null` as hidden in both `items` and push events).
4. **Stay in sync**: compare local set size with the returned `count` / `limit`; if they ever diverge, call `user.watch.get` to reconcile or send `user.watch.set` with the local set.
5. **Reconnect recovery**: watches belong to one socket; on every reconnect, restore the currently visible IDs with `user.watch.set` or `user.watch.add`.
