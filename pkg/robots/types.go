package robots

import (
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

type Level = robot.Level
type Journal = robot.Journal
type Input = robot.Input
type Program = robot.Program
type Settings = robot.Settings
type NilJournal = robot.NilJournal
type Plot = robot.Plot
type Line = robot.Line
type Chart = robot.Chart
type NilChart = robot.NilChart
type NilLine = robot.NilLine
type Spectrum = robot.Spectrum
type NilSpectrum = robot.NilSpectrum
type Curve = robot.Curve
type NilCurve = robot.NilCurve
type Area = robot.Area
type NilArea = robot.NilArea
type Status = robot.Status
type NilStatus = robot.NilStatus
type SchemeState = synapse.EngineState

const (
	LevelInfo    = robot.LevelInfo
	LevelWarning = robot.LevelWarning
	LevelError   = robot.LevelError
)

const (
	FormatNumber = robot.FormatNumber
	FormatPrice  = robot.FormatPrice
	FormatPoints = robot.FormatPoints
)

const (
	KindLine     = robot.KindLine
	KindSpectrum = robot.KindSpectrum
	KindCurve    = robot.KindCurve
	KindArea     = robot.KindArea
	KindMark     = robot.KindMark
)
