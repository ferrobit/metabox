package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"sync"

	"orion.io/tools/metabox/pkg/robots"
	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/blocks"
	"orion.io/tools/metabox/pkg/synapse/standard"
)

type synapseHandler struct {
	mutex   sync.Mutex
	path    string
	schemes string
	values  map[string]json.RawMessage
}

const (
	SynapseFolder   = "synapse"
	SynapseDefaults = "defaults.json"
	SynapseSchemes  = "schemes"
	SynapseFileSize = 16 << 20
)

// NOTE: SchemeFolder is where the schemes of the scheme editor are kept. metabox tells it to the
// NOTE: robots before the saved terminals are loaded: their scheme robots are created then.
func SchemeFolder(directory string) string {
	if directory == "" {
		return ""
	}
	return filepath.Join(directory, SynapseFolder, SynapseSchemes)
}

func addSynapseRoutes(mux *http.ServeMux, directory string) {
	api := &synapseHandler{schemes: SchemeFolder(directory)}
	if directory != "" {
		api.path = filepath.Join(directory, SynapseFolder, SynapseDefaults)
	}
	robots.SetSchemeFolder(api.schemes)
	mux.HandleFunc("GET /api/synapse/blocks", api.listBlocks)
	mux.HandleFunc("PUT /api/synapse/blocks/{name}/defaults", api.setDefaults)
	mux.HandleFunc("DELETE /api/synapse/blocks/{name}/defaults", api.resetDefaults)
	mux.HandleFunc("GET /api/synapse/schemes", api.listSchemes)
	mux.HandleFunc("GET /api/synapse/schemes/{name}", api.readScheme)
	mux.HandleFunc("PUT /api/synapse/schemes/{name}", api.writeScheme)
	mux.HandleFunc("DELETE /api/synapse/schemes/{name}", api.removeScheme)
	mux.HandleFunc("POST /api/synapse/parse", api.parseScheme)
	mux.HandleFunc("GET /api/synapse/standard", api.listStandard)
	mux.HandleFunc("GET /api/synapse/standard/{name}", api.readStandard)
}

func writeCatalog(writer http.ResponseWriter, registry *synapse.Registry) {
	if catalog, err := registry.Catalog(); err != nil {
		writeError(writer, fmt.Errorf("failed to describe blocks: %w", err))
	} else {
		writeJSON(writer, http.StatusOK, catalog)
	}
}

func (self *synapseHandler) listBlocks(writer http.ResponseWriter, request *http.Request) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if registry, err := self.registry(); err != nil {
		writeError(writer, err)
	} else {
		writeCatalog(writer, registry)
	}
}

func (self *synapseHandler) setDefaults(writer http.ResponseWriter, request *http.Request) {
	var body json.RawMessage
	if !readBody(writer, request, &body) {
		return
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.change(writer, request.PathValue("name"), body)
}

func (self *synapseHandler) resetDefaults(writer http.ResponseWriter, request *http.Request) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.change(writer, request.PathValue("name"), nil)
}

func (self *synapseHandler) change(writer http.ResponseWriter, name string, data json.RawMessage) {
	if registry, err := self.registry(); err != nil {
		writeError(writer, err)
	} else if err = registry.SetDefaults(name, data); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if err = synapse.WriteDefaults(self.path, registry.Defaults()); err != nil {
		writeError(writer, err)
	} else {
		self.values = registry.Defaults()
		writeCatalog(writer, registry)
	}
}

func (self *synapseHandler) registry() (*synapse.Registry, error) {
	if self.values == nil {
		if values, err := synapse.ReadDefaults(self.path); err != nil {
			return nil, err
		} else {
			self.values = values
		}
	}
	if registry, err := blocks.NewRegistry(); err != nil {
		return nil, fmt.Errorf("failed to create block registry: %w", err)
	} else if err = registry.LoadDefaults(self.values); err != nil {
		return nil, fmt.Errorf("failed to load block defaults '%v': %w", self.path, err)
	} else {
		return registry, nil
	}
}

func (self *synapseHandler) listSchemes(writer http.ResponseWriter, request *http.Request) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if schemes, err := synapse.ReadSchemes(self.schemes); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, schemes)
	}
}

func (self *synapseHandler) readScheme(writer http.ResponseWriter, request *http.Request) {
	name := request.PathValue("name")
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if err := synapse.CheckSchemeName(name); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if scheme, err := synapse.ReadScheme(self.schemes, name); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, scheme)
	}
}

func (self *synapseHandler) writeScheme(writer http.ResponseWriter, request *http.Request) {
	var scheme synapse.Scheme
	name := request.PathValue("name")
	if !readBody(writer, request, &scheme) {
		return
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if err := synapse.CheckSchemeName(name); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if err = scheme.Check(); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if err = synapse.WriteScheme(self.schemes, name, scheme); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, scheme)
	}
}

func (self *synapseHandler) removeScheme(writer http.ResponseWriter, request *http.Request) {
	name := request.PathValue("name")
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if err := synapse.CheckSchemeName(name); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if err = synapse.RemoveScheme(self.schemes, name); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, map[string]string{})
	}
}

// NOTE: The page reads a scheme file (.msh) itself and sends its text here: the answer is the
// scheme the editor can take and what is wrong with the file, or no scheme when it is not one.
func (self *synapseHandler) parseScheme(writer http.ResponseWriter, request *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, SynapseFileSize))
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if registry, err := self.registry(); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, synapse.ParseScheme(registry, data))
	}
}

func (self *synapseHandler) listStandard(writer http.ResponseWriter, request *http.Request) {
	if list, err := standard.List(); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, list)
	}
}

// NOTE: The standard schemes are built into the program: the only scheme it cannot read is one it
// does not have.
func (self *synapseHandler) readStandard(writer http.ResponseWriter, request *http.Request) {
	if scheme, err := standard.Read(request.PathValue("name")); err != nil {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": err.Error()})
	} else {
		writeJSON(writer, http.StatusOK, scheme)
	}
}
