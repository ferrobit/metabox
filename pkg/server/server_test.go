package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewHandler_Index(t *testing.T) {
	server := httptest.NewServer(NewHandler())
	defer server.Close()
	{
		response, err := http.Get(server.URL + "/")
		require.NoError(t, err)
		defer response.Body.Close()
		require.Equal(t, http.StatusOK, response.StatusCode)
		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.Contains(t, string(body), "Web server is running.")
	}
	{
		response, err := http.Get(server.URL + "/missing")
		require.NoError(t, err)
		defer response.Body.Close()
		require.Equal(t, http.StatusNotFound, response.StatusCode)
	}
	{
		response, err := http.Post(server.URL+"/", "text/plain", nil)
		require.NoError(t, err)
		defer response.Body.Close()
		require.Equal(t, http.StatusMethodNotAllowed, response.StatusCode)
	}
}

func TestRun_BadAddress(t *testing.T) {
	require.Error(t, Run("bad address"))
}
