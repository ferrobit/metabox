package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/desk"
	"orion.io/tools/metabox/pkg/market/import/symbols"
)

func Serve(ctx context.Context, address string, catalog *catalog.Catalog,
	dictionary *symbols.Database, terminals *desk.Manager) error {
	server := &http.Server{Addr: address, Handler: NewHandler(catalog, dictionary, terminals),
		ReadHeaderTimeout: ReadHeaderTimeout}
	stopped := make(chan error, 1)
	go func() {
		<-ctx.Done()
		stopped <- server.Shutdown(context.Background())
	}()
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server.Serve failed to listen on '%v': %w", address, err)
	} else if err = <-stopped; err != nil {
		return fmt.Errorf("server.Serve failed to shut down '%v': %w", address, err)
	}
	return nil
}
