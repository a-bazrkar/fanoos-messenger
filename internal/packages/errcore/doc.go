// Package errcore is the error engine.
// Application codes and client messages live outside this package.
// Startup calls MustRegisterCategories, MustLoad, and SetDebug.
// MustLoad requires the reserved keys internal.unexpected_error and internal.panic_recovered.
// This package does not invent their message, category, or alert flag.
package errcore
