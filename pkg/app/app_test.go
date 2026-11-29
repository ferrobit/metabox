package app_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/app"
	"orion.io/tools/metabox/pkg/gui/web"
)

func TestName_Web(t *testing.T) {
	data, err := web.Files.ReadFile("appname.js")
	require.NoError(t, err)
	require.Contains(t, string(data), `const APP_NAME = "`+app.Name+`";`)
	data, err = web.Files.ReadFile("index.html")
	require.NoError(t, err)
	require.Contains(t, string(data), "<title>"+app.Name+"</title>")
	require.NotContains(t, string(data), ">"+app.ID+"<")
}
