package dbutil

// TODO(paging): opaque cursors. Return cursors to clients as one encoded string
// instead of raw (ts, id) numbers before the API is public.

// TODO(paging): client-chosen sort. If an endpoint lets the client pick the sort
// column, map the request value through an allowlist (map[string]dbutil.Column).
// Never convert request input with Column(...).

// TODO(paging): both cursors. Every request type with before and after, and the
// around request, must carry the excluded_with rule and a test that setting more than
// one returns InvalidInput.

// TODO(paging): window relations. Load text, attachments, mentions and reactions
// once for all items of a window or page, with the same preloads on every row.

// TODO(paging): unread badges ignore messages hidden with delete for me.
