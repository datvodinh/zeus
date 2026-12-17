package artifact

import _ "embed"

// BridgePath is the bridge's address on a page's own host: a page that keeps data loads it, and then has
// bridge.rows (docs/product/artifacts.md, Live pages).
const BridgePath = "/lib/bridge.js"

// BridgeJS is the bridge itself, served by the broker beside the pinned libraries.
//
//go:embed bridge.js
var BridgeJS []byte
