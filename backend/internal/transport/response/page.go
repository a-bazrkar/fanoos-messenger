package response

// Page is one list page a client sees. Items are newest-first.
type Page[T any] struct {
	Items   []T  `json:"items"`
	HasMore bool `json:"has_more"`
}
