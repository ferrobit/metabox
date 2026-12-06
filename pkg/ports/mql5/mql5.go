package mql5

import "embed"

const Connector = `metabox\connector`

// NOTE: Sources are the MQL5 programs metabox installs into a MetaTrader 5 terminal by itself: the
// NOTE: connector expert with its UDP library and the include files of the bridge, folders as in
// NOTE: MQL5 of a terminal.
//
//go:embed experts/metabox/connector.mq5 experts/metabox/metabox_udp.dll include/metabox/*.mqh
var Sources embed.FS
