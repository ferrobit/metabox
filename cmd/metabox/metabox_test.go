package main

import (
	"net"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/server"
)

func TestMetabox_PortBusy(t *testing.T) {
	if listener, err := net.Listen("tcp", server.DefaultAddress); err == nil {
		defer listener.Close()
	}
	require.Equal(t, 1, run())
}
