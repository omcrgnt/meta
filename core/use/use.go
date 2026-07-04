// Package use registers org-wide platform defaults on [unique.Global].
//
// Import once at the app composition root:
//
//	import _ "github.com/omcrgnt/meta/core/use"
//
// Pulls in app, logger, telemetry, and ops HTTP transport defaults transitively.
// Domain resources and srv-http Server types remain in the app catalog.
// Override platform defaults via ecfg-tagged catalog fields, not by editing meta.
package use

import (
	_ "github.com/omcrgnt/app/use"
	_ "github.com/omcrgnt/logger/use"
	_ "github.com/omcrgnt/ops/transport/http/use"
	_ "github.com/omcrgnt/telemetry/use"
)
