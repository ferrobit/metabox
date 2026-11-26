package server

import (
	"fmt"
	"net/http"
	"time"

	"orion.io/tools/metabox/web"
)

const (
	DefaultAddress    = ":8800"
	ReadHeaderTimeout = 10 * time.Second
)

func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web.Files))
	return mux
}

func Run(address string) error {
	server := &http.Server{Addr: address, Handler: NewHandler(),
		ReadHeaderTimeout: ReadHeaderTimeout}
	if err := server.ListenAndServe(); err != nil {
		return fmt.Errorf("server.Run failed to listen on '%v': %w", address, err)
	}
	return nil
}
