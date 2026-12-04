package classify

import (
	"maps"
	"sync/atomic"
)

// MetadataRedactor rewrites metadata before it is stored and before it is logged.
// Classify and Log both call it, so the function may run twice for one error.
type MetadataRedactor func(map[string]any) map[string]any

var metadataRedactor atomic.Pointer[MetadataRedactor]

// SetMetadataRedactor installs fn for the process.
// Nil clears it. A nil redactor leaves the map unchanged.
func SetMetadataRedactor(fn MetadataRedactor) {
	if fn == nil {
		metadataRedactor.Store(nil)
		return
	}
	metadataRedactor.Store(&fn)
}

// Redact replaces each exact metadata key with "[redacted]" before it is logged.
// Keys you never put in WithMetadata are left unchanged. No keys clears the redactor.
func Redact(keys ...string) {
	set := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		if key == "" {
			continue
		}
		set[key] = struct{}{}
	}
	if len(set) == 0 {
		SetMetadataRedactor(nil)
		return
	}
	SetMetadataRedactor(func(meta map[string]any) map[string]any {
		if len(meta) == 0 {
			return meta
		}
		out := maps.Clone(meta)
		for key := range set {
			if _, ok := out[key]; ok {
				out[key] = "[redacted]"
			}
		}
		return out
	})
}

// applyMetadataRedactor runs the process redactor. A nil redactor returns meta unchanged.
func applyMetadataRedactor(meta map[string]any) map[string]any {
	fnp := metadataRedactor.Load()
	if fnp == nil || *fnp == nil {
		return meta
	}
	return (*fnp)(meta)
}
