package main

import (
	"net"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/server"
)

func TestMetabox_PortBusy(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if listener, err := net.Listen("tcp", server.DefaultAddress); err == nil {
		defer func() { require.NoError(t, listener.Close()) }()
	}
	require.Equal(t, 1, run([]string{"--serve"}))
}

func TestMetabox_BadConfig(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	require.NoError(t, os.Unsetenv("HOME"))
	require.Equal(t, 1, run([]string{"--serve"}))
}

func TestMetabox_BadEngine(t *testing.T) {
	require.Equal(t, 2, run([]string{"--engine", "chrome"}))
	require.Equal(t, 2, run([]string{"--serve", "--engine="}))
}
