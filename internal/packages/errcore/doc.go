// Package errcore is the error engine.
// Application codes and client messages live outside this package.
//
// Startup:
//
//	errcore.MustRegisterCategories(errs.Categories()...)
//	errcore.MustLoad(errs.Catalogs()...)
//	errcore.SetDebug(cfg.Debug)
//
// Happy path — construct, return, transport writes once:
//
//	return errcore.New(ctx, errs.UserNotFoundKey)
//	return errcore.Wrap(ctx, errs.DatabaseQueryFailedKey, err)
//
//	// HTTP
//	transport.AbortWithError(c, log, err)
//
//	// WebSocket (caller already holds the write goroutine)
//	class := classify.Classify(err)
//	classify.Log(log, class, ctx, classify.Scope{Transport: "websocket"})
//	_ = transport.Respond(conn, class)
//
// MustLoad requires the reserved keys internal.unexpected_error and
// internal.panic_recovered. This package does not invent their message,
// category, or alert flag.
//
// How to add an error: define code+key in the app catalog, add an exported
// method that returns Definition on a catalog already listed in Catalogs.
package errcore
