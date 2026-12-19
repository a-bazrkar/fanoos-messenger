package response

// Builder maps loaded models onto client-facing response shapes.
type Builder struct{}

// NewBuilder returns a response builder.
func NewBuilder() *Builder {
	return &Builder{}
}
