package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/desk"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/robots"
)

type deskHandler struct {
	terminals *desk.Manager
}

type metatraderRecord struct {
	MetaTrader config.MetaTrader `json:"metatrader"`
	Defaults   config.MetaTrader `json:"defaults"`
}

const (
	DeskListLimit   = 200
	DeskRequestSize = 1 << 20
)

func addDeskRoutes(mux *http.ServeMux, terminals *desk.Manager) {
	api := &deskHandler{terminals: terminals}
	terminals.SetOutput(postOutput)
	mux.HandleFunc("GET /api/desk/kinds", api.listKinds)
	mux.HandleFunc("GET /api/desk/robots", api.listRobots)
	mux.HandleFunc("GET /api/desk/terminals", api.listTerminals)
	mux.HandleFunc("POST /api/desk/demo", api.addDemo)
	mux.HandleFunc("POST /api/desk/import", api.importTerminals)
	mux.HandleFunc("GET /api/settings/metatrader", api.readMetaTrader)
	mux.HandleFunc("PUT /api/settings/metatrader", api.updateMetaTrader)
	mux.HandleFunc("POST /api/desk/terminals", api.addTerminal)
	mux.HandleFunc("GET /api/desk/terminals/{id}", api.readTerminal)
	mux.HandleFunc("PUT /api/desk/terminals/{id}", api.updateTerminal)
	mux.HandleFunc("DELETE /api/desk/terminals/{id}", api.removeTerminal)
	mux.HandleFunc("POST /api/desk/terminals/{id}/start", api.startTerminal)
	mux.HandleFunc("POST /api/desk/terminals/{id}/pause", api.pauseTerminal)
	mux.HandleFunc("POST /api/desk/terminals/{id}/restart", api.restartTerminal)
	mux.HandleFunc("POST /api/desk/terminals/{id}/step", api.stepTerminal)
	mux.HandleFunc("PUT /api/desk/terminals/{id}/breaks", api.setBreaks)
	mux.HandleFunc("POST /api/desk/terminals/{id}/trade", api.trade)
	mux.HandleFunc("GET /api/desk/terminals/{id}/plots", api.readPlots)
	mux.HandleFunc("GET /api/desk/terminals/{id}/spectra", api.readSpectra)
	mux.HandleFunc("GET /api/desk/terminals/{id}/symbols/{symbol}", api.readSymbol)
	mux.HandleFunc("GET /api/desk/terminals/{id}/symbols/{symbol}/quotes", api.readQuotes)
	mux.HandleFunc("GET /api/desk/terminals/{id}/symbols/{symbol}/candles", api.readCandles)
	mux.HandleFunc("POST /api/desk/terminals/{id}/robots", api.attachRobot)
	mux.HandleFunc("PUT /api/desk/terminals/{id}/robots/{robot}", api.changeRobot)
	mux.HandleFunc("DELETE /api/desk/terminals/{id}/robots/{robot}", api.removeRobot)
	mux.HandleFunc("POST /api/desk/terminals/{id}/robots/{robot}/start", api.startRobot)
	mux.HandleFunc("POST /api/desk/terminals/{id}/robots/{robot}/stop", api.stopRobot)
	mux.HandleFunc("GET /api/desk/terminals/{id}/robots/{robot}/state", api.readState)
}

func readBody(writer http.ResponseWriter, request *http.Request, target any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, DeskRequestSize)).
		Decode(target); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return false
	}
	return true
}

func trimSnapshot(snapshot desk.Snapshot) desk.Snapshot {
	snapshot.Deals = snapshot.Deals[max(0, len(snapshot.Deals)-DeskListLimit):]
	snapshot.Journal = snapshot.Journal[max(0, len(snapshot.Journal)-DeskListLimit):]
	return snapshot
}

func writeSnapshot(writer http.ResponseWriter, status int, snapshot desk.Snapshot, err error) {
	if err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, status, trimSnapshot(snapshot))
	}
}

func (self *deskHandler) listKinds(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, desk.Kinds())
}

func (self *deskHandler) listRobots(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, robots.Catalog())
}

func (self *deskHandler) listTerminals(writer http.ResponseWriter, request *http.Request) {
	result := self.terminals.Terminals()
	for index := range result {
		result[index] = trimSnapshot(result[index])
	}
	writeJSON(writer, http.StatusOK, result)
}

// NOTE: addDemo gives the demo terminals of the desk and adds them first when there are none.
func (self *deskHandler) addDemo(writer http.ResponseWriter, request *http.Request) {
	if result, err := self.terminals.Demo(); err != nil {
		writeError(writer, err)
	} else {
		for index := range result {
			result[index] = trimSnapshot(result[index])
		}
		writeJSON(writer, http.StatusOK, result)
	}
}

// NOTE: importTerminals looks for the MetaTrader terminals of the system and gives all of them.
func (self *deskHandler) importTerminals(writer http.ResponseWriter, request *http.Request) {
	if result, err := self.terminals.Import(); err != nil {
		writeError(writer, err)
	} else {
		for index := range result.Terminals {
			result.Terminals[index] = trimSnapshot(result.Terminals[index])
		}
		writeJSON(writer, http.StatusOK, result)
	}
}

func (self *deskHandler) readMetaTrader(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, metatraderRecord{MetaTrader: self.terminals.MetaTrader(),
		Defaults: config.DefaultMetaTrader()})
}

func (self *deskHandler) updateMetaTrader(writer http.ResponseWriter, request *http.Request) {
	var body config.MetaTrader
	if !readBody(writer, request, &body) {
		return
	} else if result, err := self.terminals.SetMetaTrader(body); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, metatraderRecord{MetaTrader: result,
			Defaults: config.DefaultMetaTrader()})
	}
}

func (self *deskHandler) addTerminal(writer http.ResponseWriter, request *http.Request) {
	var settings desk.Settings
	if readBody(writer, request, &settings) {
		snapshot, err := self.terminals.Add(settings)
		writeSnapshot(writer, http.StatusCreated, snapshot, err)
	}
}

func (self *deskHandler) readTerminal(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := self.terminals.Terminal(request.PathValue("id"))
	writeSnapshot(writer, http.StatusOK, snapshot, err)
}

func (self *deskHandler) updateTerminal(writer http.ResponseWriter, request *http.Request) {
	var settings desk.Settings
	if readBody(writer, request, &settings) {
		snapshot, err := self.terminals.Update(request.PathValue("id"), settings)
		writeSnapshot(writer, http.StatusOK, snapshot, err)
	}
}

func (self *deskHandler) removeTerminal(writer http.ResponseWriter, request *http.Request) {
	if err := self.terminals.Remove(request.PathValue("id")); err != nil {
		writeError(writer, err)
	} else {
		writer.WriteHeader(http.StatusNoContent)
	}
}

func (self *deskHandler) startTerminal(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := self.terminals.SetActive(request.PathValue("id"), true)
	writeSnapshot(writer, http.StatusOK, snapshot, err)
}

func (self *deskHandler) pauseTerminal(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := self.terminals.SetActive(request.PathValue("id"), false)
	writeSnapshot(writer, http.StatusOK, snapshot, err)
}

func (self *deskHandler) restartTerminal(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := self.terminals.Restart(request.PathValue("id"))
	writeSnapshot(writer, http.StatusOK, snapshot, err)
}

// NOTE: stepTerminal pauses the replay and plays `ticks` ticks of it (1 without the parameter).
func (self *deskHandler) stepTerminal(writer http.ResponseWriter, request *http.Request) {
	count := 1
	if text := request.URL.Query().Get("ticks"); text != "" {
		var err error
		if count, err = strconv.Atoi(text); err != nil {
			writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid ticks"})
			return
		}
	}
	snapshot, err := self.terminals.Step(request.PathValue("id"), count)
	writeSnapshot(writer, http.StatusOK, snapshot, err)
}

// NOTE: setBreaks takes the whole list of the breakpoints of a terminal. Only `breaks` of the
// NOTE: body is taken.
func (self *deskHandler) setBreaks(writer http.ResponseWriter, request *http.Request) {
	var settings desk.Settings
	if readBody(writer, request, &settings) {
		snapshot, err := self.terminals.SetBreaks(request.PathValue("id"), settings.Breaks)
		writeSnapshot(writer, http.StatusOK, snapshot, err)
	}
}

func (self *deskHandler) trade(writer http.ResponseWriter, request *http.Request) {
	var body desk.TradeRequest
	if !readBody(writer, request, &body) {
		return
	} else if result, err := self.terminals.Trade(request.PathValue("id"), body); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, result)
	}
}

func (self *deskHandler) readPlots(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	epoch, _ := strconv.ParseUint(query.Get("epoch"), 10, 64)
	after, _ := strconv.ParseInt(query.Get("after"), 10, 64)
	if plots, err := self.terminals.Plots(request.PathValue("id"), epoch, after); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, plots)
	}
}

func (self *deskHandler) readSpectra(writer http.ResponseWriter, request *http.Request) {
	moment, err := strconv.ParseInt(request.URL.Query().Get("at"), 10, 64)
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid moment"})
	} else if plots, err := self.terminals.Spectra(request.PathValue("id"), moment); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, plots)
	}
}

func (self *deskHandler) readSymbol(writer http.ResponseWriter, request *http.Request) {
	if info, err := self.terminals.SymbolInfo(request.PathValue("id"),
		request.PathValue("symbol")); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, info)
	}
}

// NOTE: A chart of a terminal reads the ticks and candles its replay has played, never more:
// NOTE: `from` and `count` are those of the routes of the test data.
func (self *deskHandler) readQuotes(writer http.ResponseWriter, request *http.Request) {
	from, count, err := readPage(request)
	if err != nil {
		writeError(writer, err)
		return
	}
	target := make([]quote.Tick, count)
	if count, err = self.terminals.ReadQuotes(request.PathValue("id"),
		request.PathValue("symbol"), from, target); err != nil {
		writeError(writer, err)
	} else {
		writeQuotes(writer, request, target[:count])
	}
}

func (self *deskHandler) readCandles(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	from, count, err := readPage(request)
	if err != nil {
		writeError(writer, err)
		return
	}
	first, err := readIndex(query.Get("index"))
	if err != nil {
		writeError(writer, err)
		return
	}
	target := make([]quote.MqlRate, count)
	if count, err = self.terminals.ReadCandles(request.PathValue("id"),
		request.PathValue("symbol"), query.Get("timeframe"), from, target); err != nil {
		writeError(writer, err)
	} else {
		writeCandles(writer, request, target[:count], first)
	}
}

func (self *deskHandler) readState(writer http.ResponseWriter, request *http.Request) {
	if state, err := self.terminals.State(request.PathValue("id"),
		request.PathValue("robot")); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, state)
	}
}

func (self *deskHandler) attachRobot(writer http.ResponseWriter, request *http.Request) {
	var robot desk.Robot
	if readBody(writer, request, &robot) {
		snapshot, err := self.terminals.AttachRobot(request.PathValue("id"), robot)
		writeSnapshot(writer, http.StatusCreated, snapshot, err)
	}
}

// NOTE: changeRobot gives a robot other inputs. Only the inputs of the body are taken.
func (self *deskHandler) changeRobot(writer http.ResponseWriter, request *http.Request) {
	var robot desk.Robot
	if readBody(writer, request, &robot) {
		snapshot, err := self.terminals.SetRobotInputs(request.PathValue("id"),
			request.PathValue("robot"), robot.Inputs)
		writeSnapshot(writer, http.StatusOK, snapshot, err)
	}
}

func (self *deskHandler) removeRobot(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := self.terminals.RemoveRobot(request.PathValue("id"),
		request.PathValue("robot"))
	writeSnapshot(writer, http.StatusOK, snapshot, err)
}

func (self *deskHandler) startRobot(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := self.terminals.SetRobotActive(request.PathValue("id"),
		request.PathValue("robot"), true)
	writeSnapshot(writer, http.StatusOK, snapshot, err)
}

func (self *deskHandler) stopRobot(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := self.terminals.SetRobotActive(request.PathValue("id"),
		request.PathValue("robot"), false)
	writeSnapshot(writer, http.StatusOK, snapshot, err)
}

func postOutput(level, title, text string) {
	Post(Message{Target: TargetConsole, Level: level, Title: title, Text: text})
}
