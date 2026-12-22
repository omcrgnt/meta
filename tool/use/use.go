// Package use registers tool platform defaults on [unique.Global].
//
// Import once at the tool composition root:
//
//	import _ "github.com/omcrgnt/meta/tool/use"
//
// Pulls in app and logger defaults transitively.
// Telemetry and ops HTTP are omitted: a tool does not export traces by default
// and does not bind :8080.
// Composition stays the catalog idiom: _appResources + app.Run or app.Bootstrap.
// Domain resources remain in the tool catalog.
// Override platform defaults via ecfg-tagged catalog fields, not by editing meta.
package use

import (
	_ "github.com/omcrgnt/app/use"
	_ "github.com/omcrgnt/logger/use"
)
