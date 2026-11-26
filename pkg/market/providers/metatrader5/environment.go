package metatrader5

type EnumProgramType Int
type EnumLicenseType Int
type EnumMqlInfoInteger Int
type EnumMqlInfoString Int
type EnumTerminalInfoInteger Int
type EnumTerminalInfoDouble Int
type EnumTerminalInfoString Int
type EnumRuntimeErrors Int

type Environment interface {
	MQLInfoInteger(p EnumMqlInfoInteger) Int
	MQLInfoString(p EnumMqlInfoString) string
	TerminalInfoInteger(p EnumTerminalInfoInteger) Int
	TerminalInfoDouble(p EnumTerminalInfoDouble) Double
	TerminalInfoString(p EnumTerminalInfoString) string
	IsStopped() bool
	UninitializeReason() Int
	TerminalClose(retcode Int) bool
	SetReturnError(retcode Int)
	GetLastError() Int
	ResetLastError()
	SetUserError(userError Ushort)
	DebugBreak()
}

type EnvironmentStub struct{}

const (
	ProgramScript    EnumProgramType = 1
	ProgramExpert    EnumProgramType = 2
	ProgramIndicator EnumProgramType = 4
	ProgramService   EnumProgramType = 5
)

const (
	LicenseFree EnumLicenseType = 0
	LicenseDemo EnumLicenseType = 1
	LicenseFull EnumLicenseType = 2
	LicenseTime EnumLicenseType = 3
)

const (
	MqlHandlesUsed EnumMqlInfoInteger = iota
	MqlMemoryLimit
	MqlMemoryUsed
	MqlProgramType
	MqlDllsAllowed
	MqlTradeAllowed
	MqlSignalsAllowed
	MqlDebug
	MqlProfiler
	MqlTester
	MqlForward
	MqlOptimization
	MqlVisualMode
	MqlFrameMode
	MqlLicenseType
	MqlStartedFromConfig
	MqlLastOpenblasError
)

const (
	MqlProgramName EnumMqlInfoString = iota
	MqlProgramPath
	MqlLastOpenblasFunction
)

const (
	TerminalBuild EnumTerminalInfoInteger = iota
	TerminalCommunityAccount
	TerminalCommunityConnection
	TerminalConnected
	TerminalDllsAllowed
	TerminalTradeAllowed
	TerminalEmailEnabled
	TerminalFtpEnabled
	TerminalNotificationsEnabled
	TerminalMaxbars
	TerminalMqid
	TerminalCodepage
	TerminalCpuCores
	TerminalDiskSpace
	TerminalMemoryPhysical
	TerminalMemoryTotal
	TerminalMemoryAvailable
	TerminalMemoryUsed
	TerminalX64
	TerminalOpenclSupport
	TerminalScreenDpi
	TerminalScreenLeft
	TerminalScreenTop
	TerminalScreenWidth
	TerminalScreenHeight
	TerminalLeft
	TerminalTop
	TerminalRight
	TerminalBottom
	TerminalPingLast
	TerminalVps
	TerminalKeystateLeft
	TerminalKeystateUp
	TerminalKeystateRight
	TerminalKeystateDown
	TerminalKeystateShift
	TerminalKeystateControl
	TerminalKeystateMenu
	TerminalKeystateCapslock
	TerminalKeystateNumlock
	TerminalKeystateScrlock
	TerminalKeystateEnter
	TerminalKeystateInsert
	TerminalKeystateDelete
	TerminalKeystateHome
	TerminalKeystateEnd
	TerminalKeystateTab
	TerminalKeystatePageup
	TerminalKeystatePagedown
	TerminalKeystateEscape
	ThemeColorWindow
	ThemeColorWindowtext
	ThemeColorBtntext
	ThemeColorGraytext
	ThemeColorInfotext
	ThemeColorInfobk
	ThemeColor3dface
	ThemeColor3dlight
	ThemeColor3dshadow
	ThemeColor3ddkshadow
	ThemeColor3dhilight
	ThemeColorHighlight
	ThemeColorHighlighttext
	ThemeColorBtnface
	ThemeColorBtnhilight
	ThemeColorBtnshadow
	ThemeColorMenu
	ThemeColorMenubar
	ThemeColorMenutext
	ThemeColorMenuhilight
	ThemeColorActivecaption
	ThemeColorInactivecaption
	ThemeColorGradientinactivecaption
	ThemeColorCaptiontext
	ThemeColorInactivecaptiontext
	ThemeColorHottext
	ThemeColorNone
	ThemeColorSeparator
	ThemeColorScrollback
	ThemeColorLine1
	ThemeColorLine2
	ThemeColorGrid
	ThemeColorSummary
	ThemeColorError
	ThemeColorInvalid
	ThemeColorNegative
	ThemeColorPositive
	ThemeColorLink
	ThemeColorLinkhover
	ThemeColorLinktester
	ThemeColorTextup
	ThemeColorTextdown
	ThemeColorBackup
	ThemeColorBackdown
	ThemeColorClose
	ThemeColorBuy
	ThemeColorSell
	ThemeColorDeposit
	ThemeColorWithdrawal
	ThemeColorBid
	ThemeColorAsk
	ThemeColorStops
	ThemeColorStopsRed
	ThemeColorStopsGreen
	ThemeColorConfirm
	ThemeColorRequote
	ThemeColorReject
	ThemeColorNotification
	ThemeColorRating
	ThemeColorBookBuy
	ThemeColorBookSell
	ThemeColorBookLast
	ThemeColorBookStop
	ThemeColorBookSpread
	ThemeColorTicksBid
	ThemeColorTicksAsk
	ThemeColorTicksLast
	ThemeColorTicksCross
	ThemeColorTicksSl
	ThemeColorTicksTp
	ThemeColorTesterStart
	ThemeColorTesterStop
	ThemeColorTesterStartFrame
	ThemeColorTesterStopFrame
	ThemeColorTesterProgress
	ThemeColorTesterBalance
	ThemeColorTesterEquity
	ThemeColorTesterMargin
	ThemeColorProfilerCall
	ThemeColorProfilerCallsel
	ThemeColorProfilerLine
	ThemeColorProfilerLinesel
)

const (
	TerminalCommunityBalance EnumTerminalInfoDouble = iota
	TerminalRetransmission
)

const (
	TerminalLanguage EnumTerminalInfoString = iota
	TerminalCompany
	TerminalName
	TerminalPath
	TerminalDataPath
	TerminalCommondataPath
	TerminalCpuName
	TerminalCpuArchitecture
	TerminalOsVersion
	TerminalColorthemeName
)

const (
	ErrSuccess                    EnumRuntimeErrors = 0
	ErrInternalError              EnumRuntimeErrors = 4001
	ErrWrongInternalParameter     EnumRuntimeErrors = 4002
	ErrInvalidParameter           EnumRuntimeErrors = 4003
	ErrNotEnoughMemory            EnumRuntimeErrors = 4004
	ErrStructWithobjectsOrclass   EnumRuntimeErrors = 4005
	ErrInvalidArray               EnumRuntimeErrors = 4006
	ErrArrayResizeError           EnumRuntimeErrors = 4007
	ErrStringResizeError          EnumRuntimeErrors = 4008
	ErrNotinitializedString       EnumRuntimeErrors = 4009
	ErrInvalidDatetime            EnumRuntimeErrors = 4010
	ErrArrayBadSize               EnumRuntimeErrors = 4011
	ErrInvalidPointer             EnumRuntimeErrors = 4012
	ErrInvalidPointerType         EnumRuntimeErrors = 4013
	ErrFunctionNotAllowed         EnumRuntimeErrors = 4014
	ErrResourceNameDuplicated     EnumRuntimeErrors = 4015
	ErrResourceNotFound           EnumRuntimeErrors = 4016
	ErrResourceUnsupportedType    EnumRuntimeErrors = 4017
	ErrResourceUnsuppotedType     EnumRuntimeErrors = 4017
	ErrResourceNameIsTooLong      EnumRuntimeErrors = 4018
	ErrMathOverflow               EnumRuntimeErrors = 4019
	ErrSleepError                 EnumRuntimeErrors = 4020
	ErrProgramStopped             EnumRuntimeErrors = 4022
	ErrInvalidType                EnumRuntimeErrors = 4023
	ErrInvalidHandle              EnumRuntimeErrors = 4024
	ErrTooManyObjects             EnumRuntimeErrors = 4025
	ErrChartWrongId               EnumRuntimeErrors = 4101
	ErrChartNoReply               EnumRuntimeErrors = 4102
	ErrChartNotFound              EnumRuntimeErrors = 4103
	ErrChartNoExpert              EnumRuntimeErrors = 4104
	ErrChartCannotOpen            EnumRuntimeErrors = 4105
	ErrChartCannotChange          EnumRuntimeErrors = 4106
	ErrChartWrongParameter        EnumRuntimeErrors = 4107
	ErrChartCannotCreateTimer     EnumRuntimeErrors = 4108
	ErrChartWrongProperty         EnumRuntimeErrors = 4109
	ErrChartScreenshotFailed      EnumRuntimeErrors = 4110
	ErrChartNavigateFailed        EnumRuntimeErrors = 4111
	ErrChartTemplateFailed        EnumRuntimeErrors = 4112
	ErrChartWindowNotFound        EnumRuntimeErrors = 4113
	ErrChartIndicatorCannotAdd    EnumRuntimeErrors = 4114
	ErrChartIndicatorCannotDel    EnumRuntimeErrors = 4115
	ErrChartIndicatorNotFound     EnumRuntimeErrors = 4116
	ErrObjectError                EnumRuntimeErrors = 4201
	ErrObjectNotFound             EnumRuntimeErrors = 4202
	ErrObjectWrongProperty        EnumRuntimeErrors = 4203
	ErrObjectGetdateFailed        EnumRuntimeErrors = 4204
	ErrObjectGetvalueFailed       EnumRuntimeErrors = 4205
	ErrMarketUnknownSymbol        EnumRuntimeErrors = 4301
	ErrMarketNotSelected          EnumRuntimeErrors = 4302
	ErrMarketWrongProperty        EnumRuntimeErrors = 4303
	ErrMarketLasttimeUnknown      EnumRuntimeErrors = 4304
	ErrMarketSelectError          EnumRuntimeErrors = 4305
	ErrMarketSelectLimit          EnumRuntimeErrors = 4306
	ErrMarketSessionIndex         EnumRuntimeErrors = 4307
	ErrHistoryNotFound            EnumRuntimeErrors = 4401
	ErrHistoryWrongProperty       EnumRuntimeErrors = 4402
	ErrHistoryTimeout             EnumRuntimeErrors = 4403
	ErrHistoryBarsLimit           EnumRuntimeErrors = 4404
	ErrHistoryLoadErrors          EnumRuntimeErrors = 4405
	ErrHistorySmallBuffer         EnumRuntimeErrors = 4407
	ErrGlobalvariableNotFound     EnumRuntimeErrors = 4501
	ErrGlobalvariableExists       EnumRuntimeErrors = 4502
	ErrGlobalvariableNotModified  EnumRuntimeErrors = 4503
	ErrGlobalvariableCannotread   EnumRuntimeErrors = 4504
	ErrGlobalvariableCannotwrite  EnumRuntimeErrors = 4505
	ErrMailSendFailed             EnumRuntimeErrors = 4510
	ErrPlaySoundFailed            EnumRuntimeErrors = 4511
	ErrMql5WrongProperty          EnumRuntimeErrors = 4512
	ErrTerminalWrongProperty      EnumRuntimeErrors = 4513
	ErrFtpSendFailed              EnumRuntimeErrors = 4514
	ErrNotificationSendFailed     EnumRuntimeErrors = 4515
	ErrNotificationWrongParameter EnumRuntimeErrors = 4516
	ErrNotificationWrongSettings  EnumRuntimeErrors = 4517
	ErrNotificationTooFrequent    EnumRuntimeErrors = 4518
	ErrFtpNoserver                EnumRuntimeErrors = 4519
	ErrFtpNologin                 EnumRuntimeErrors = 4520
	ErrFtpFileError               EnumRuntimeErrors = 4521
	ErrFtpConnectFailed           EnumRuntimeErrors = 4522
	ErrFtpChangedir               EnumRuntimeErrors = 4523
	ErrFtpClosed                  EnumRuntimeErrors = 4524
	ErrBuffersNoMemory            EnumRuntimeErrors = 4601
	ErrBuffersWrongIndex          EnumRuntimeErrors = 4602
	ErrCustomWrongProperty        EnumRuntimeErrors = 4603
	ErrAccountWrongProperty       EnumRuntimeErrors = 4701
	ErrTradeWrongProperty         EnumRuntimeErrors = 4751
	ErrTradeDisabled              EnumRuntimeErrors = 4752
	ErrTradePositionNotFound      EnumRuntimeErrors = 4753
	ErrTradeOrderNotFound         EnumRuntimeErrors = 4754
	ErrTradeDealNotFound          EnumRuntimeErrors = 4755
	ErrTradeSendFailed            EnumRuntimeErrors = 4756
	ErrTradeCalcFailed            EnumRuntimeErrors = 4758
	ErrIndicatorUnknownSymbol     EnumRuntimeErrors = 4801
	ErrIndicatorCannotCreate      EnumRuntimeErrors = 4802
	ErrIndicatorNoMemory          EnumRuntimeErrors = 4803
	ErrIndicatorCannotApply       EnumRuntimeErrors = 4804
	ErrIndicatorCannotAdd         EnumRuntimeErrors = 4805
	ErrIndicatorDataNotFound      EnumRuntimeErrors = 4806
	ErrIndicatorWrongHandle       EnumRuntimeErrors = 4807
	ErrIndicatorWrongParameters   EnumRuntimeErrors = 4808
	ErrIndicatorParametersMissing EnumRuntimeErrors = 4809
	ErrIndicatorCustomName        EnumRuntimeErrors = 4810
	ErrIndicatorParameterType     EnumRuntimeErrors = 4811
	ErrIndicatorWrongIndex        EnumRuntimeErrors = 4812
	ErrBooksCannotAdd             EnumRuntimeErrors = 4901
	ErrBooksCannotDelete          EnumRuntimeErrors = 4902
	ErrBooksCannotGet             EnumRuntimeErrors = 4903
	ErrBooksCannotSubscribe       EnumRuntimeErrors = 4904
	ErrTooManyFiles               EnumRuntimeErrors = 5001
	ErrWrongFilename              EnumRuntimeErrors = 5002
	ErrTooLongFilename            EnumRuntimeErrors = 5003
	ErrCannotOpenFile             EnumRuntimeErrors = 5004
	ErrFileCachebufferError       EnumRuntimeErrors = 5005
	ErrCannotDeleteFile           EnumRuntimeErrors = 5006
	ErrInvalidFilehandle          EnumRuntimeErrors = 5007
	ErrWrongFilehandle            EnumRuntimeErrors = 5008
	ErrFileNottowrite             EnumRuntimeErrors = 5009
	ErrFileNottoread              EnumRuntimeErrors = 5010
	ErrFileNotbin                 EnumRuntimeErrors = 5011
	ErrFileNottxt                 EnumRuntimeErrors = 5012
	ErrFileNottxtorcsv            EnumRuntimeErrors = 5013
	ErrFileNotcsv                 EnumRuntimeErrors = 5014
	ErrFileReaderror              EnumRuntimeErrors = 5015
	ErrFileBinstringsize          EnumRuntimeErrors = 5016
	ErrIncompatibleFile           EnumRuntimeErrors = 5017
	ErrFileIsDirectory            EnumRuntimeErrors = 5018
	ErrFileNotExist               EnumRuntimeErrors = 5019
	ErrFileCannotRewrite          EnumRuntimeErrors = 5020
	ErrWrongDirectoryname         EnumRuntimeErrors = 5021
	ErrDirectoryNotExist          EnumRuntimeErrors = 5022
	ErrFileIsnotDirectory         EnumRuntimeErrors = 5023
	ErrCannotDeleteDirectory      EnumRuntimeErrors = 5024
	ErrCannotCleanDirectory       EnumRuntimeErrors = 5025
	ErrFileWriteerror             EnumRuntimeErrors = 5026
	ErrFileEndoffile              EnumRuntimeErrors = 5027
	ErrNoStringDate               EnumRuntimeErrors = 5030
	ErrWrongStringDate            EnumRuntimeErrors = 5031
	ErrWrongStringTime            EnumRuntimeErrors = 5032
	ErrStringTimeError            EnumRuntimeErrors = 5033
	ErrStringOutOfMemory          EnumRuntimeErrors = 5034
	ErrStringSmallLen             EnumRuntimeErrors = 5035
	ErrStringTooBignumber         EnumRuntimeErrors = 5036
	ErrWrongFormatstring          EnumRuntimeErrors = 5037
	ErrTooManyFormatters          EnumRuntimeErrors = 5038
	ErrTooManyParameters          EnumRuntimeErrors = 5039
	ErrWrongStringParameter       EnumRuntimeErrors = 5040
	ErrStringposOutofrange        EnumRuntimeErrors = 5041
	ErrStringZeroadded            EnumRuntimeErrors = 5042
	ErrStringUnknowntype          EnumRuntimeErrors = 5043
	ErrWrongStringObject          EnumRuntimeErrors = 5044
	ErrIncompatibleArrays         EnumRuntimeErrors = 5050
	ErrSmallAsseriesArray         EnumRuntimeErrors = 5051
	ErrSmallArray                 EnumRuntimeErrors = 5052
	ErrZerosizeArray              EnumRuntimeErrors = 5053
	ErrNumberArraysOnly           EnumRuntimeErrors = 5054
	ErrOnedimArraysOnly           EnumRuntimeErrors = 5055
	ErrSeriesArray                EnumRuntimeErrors = 5056
	ErrDoubleArrayOnly            EnumRuntimeErrors = 5057
	ErrFloatArrayOnly             EnumRuntimeErrors = 5058
	ErrLongArrayOnly              EnumRuntimeErrors = 5059
	ErrIntArrayOnly               EnumRuntimeErrors = 5060
	ErrShortArrayOnly             EnumRuntimeErrors = 5061
	ErrCharArrayOnly              EnumRuntimeErrors = 5062
	ErrStringArrayOnly            EnumRuntimeErrors = 5063
	ErrOpenclNotSupported         EnumRuntimeErrors = 5100
	ErrOpenclInternal             EnumRuntimeErrors = 5101
	ErrOpenclInvalidHandle        EnumRuntimeErrors = 5102
	ErrOpenclContextCreate        EnumRuntimeErrors = 5103
	ErrOpenclQueueCreate          EnumRuntimeErrors = 5104
	ErrOpenclProgramCreate        EnumRuntimeErrors = 5105
	ErrOpenclTooLongKernelName    EnumRuntimeErrors = 5106
	ErrOpenclKernelCreate         EnumRuntimeErrors = 5107
	ErrOpenclSetKernelParameter   EnumRuntimeErrors = 5108
	ErrOpenclExecute              EnumRuntimeErrors = 5109
	ErrOpenclWrongBufferSize      EnumRuntimeErrors = 5110
	ErrOpenclWrongBufferOffset    EnumRuntimeErrors = 5111
	ErrOpenclBufferCreate         EnumRuntimeErrors = 5112
	ErrOpenclTooManyObjects       EnumRuntimeErrors = 5113
	ErrOpenclSelectdevice         EnumRuntimeErrors = 5114
	ErrDatabaseInternal           EnumRuntimeErrors = 5120
	ErrDatabaseInvalidHandle      EnumRuntimeErrors = 5121
	ErrDatabaseTooManyObjects     EnumRuntimeErrors = 5122
	ErrDatabaseConnect            EnumRuntimeErrors = 5123
	ErrDatabaseExecute            EnumRuntimeErrors = 5124
	ErrDatabasePrepare            EnumRuntimeErrors = 5125
	ErrDatabaseNoMoreData         EnumRuntimeErrors = 5126
	ErrDatabaseStep               EnumRuntimeErrors = 5127
	ErrDatabaseNotReady           EnumRuntimeErrors = 5128
	ErrDatabaseBindParameters     EnumRuntimeErrors = 5129
	ErrWebrequestInvalidAddress   EnumRuntimeErrors = 5200
	ErrWebrequestConnectFailed    EnumRuntimeErrors = 5201
	ErrWebrequestTimeout          EnumRuntimeErrors = 5202
	ErrWebrequestRequestFailed    EnumRuntimeErrors = 5203
	ErrNetsocketInvalidhandle     EnumRuntimeErrors = 5270
	ErrNetsocketTooManyOpened     EnumRuntimeErrors = 5271
	ErrNetsocketCannotConnect     EnumRuntimeErrors = 5272
	ErrNetsocketIoError           EnumRuntimeErrors = 5273
	ErrNetsocketHandshakeFailed   EnumRuntimeErrors = 5274
	ErrNetsocketNoCertificate     EnumRuntimeErrors = 5275
	ErrNotCustomSymbol            EnumRuntimeErrors = 5300
	ErrCustomSymbolWrongName      EnumRuntimeErrors = 5301
	ErrCustomSymbolNameLong       EnumRuntimeErrors = 5302
	ErrCustomSymbolPathLong       EnumRuntimeErrors = 5303
	ErrCustomSymbolExist          EnumRuntimeErrors = 5304
	ErrCustomSymbolError          EnumRuntimeErrors = 5305
	ErrCustomSymbolSelected       EnumRuntimeErrors = 5306
	ErrCustomSymbolPropertyWrong  EnumRuntimeErrors = 5307
	ErrCustomSymbolParameterError EnumRuntimeErrors = 5308
	ErrCustomSymbolParameterLong  EnumRuntimeErrors = 5309
	ErrCustomTicksWrongOrder      EnumRuntimeErrors = 5310
	ErrCalendarMoreData           EnumRuntimeErrors = 5400
	ErrCalendarTimeout            EnumRuntimeErrors = 5401
	ErrCalendarNoData             EnumRuntimeErrors = 5402
	ErrDatabaseError              EnumRuntimeErrors = 5601
	ErrDatabaseLogic              EnumRuntimeErrors = 5602
	ErrDatabasePerm               EnumRuntimeErrors = 5603
	ErrDatabaseAbort              EnumRuntimeErrors = 5604
	ErrDatabaseBusy               EnumRuntimeErrors = 5605
	ErrDatabaseLocked             EnumRuntimeErrors = 5606
	ErrDatabaseNomem              EnumRuntimeErrors = 5607
	ErrDatabaseReadonly           EnumRuntimeErrors = 5608
	ErrDatabaseInterrupt          EnumRuntimeErrors = 5609
	ErrDatabaseIoerr              EnumRuntimeErrors = 5610
	ErrDatabaseCorrupt            EnumRuntimeErrors = 5611
	ErrDatabaseNotfound           EnumRuntimeErrors = 5612
	ErrDatabaseFull               EnumRuntimeErrors = 5613
	ErrDatabaseCantopen           EnumRuntimeErrors = 5614
	ErrDatabaseProtocol           EnumRuntimeErrors = 5615
	ErrDatabaseEmpty              EnumRuntimeErrors = 5616
	ErrDatabaseSchema             EnumRuntimeErrors = 5617
	ErrDatabaseToobig             EnumRuntimeErrors = 5618
	ErrDatabaseConstraint         EnumRuntimeErrors = 5619
	ErrDatabaseMismatch           EnumRuntimeErrors = 5620
	ErrDatabaseMisuse             EnumRuntimeErrors = 5621
	ErrDatabaseNolfs              EnumRuntimeErrors = 5622
	ErrDatabaseAuth               EnumRuntimeErrors = 5623
	ErrDatabaseFormat             EnumRuntimeErrors = 5624
	ErrDatabaseRange              EnumRuntimeErrors = 5625
	ErrDatabaseNotadb             EnumRuntimeErrors = 5626
	ErrMatrixInternal             EnumRuntimeErrors = 5700
	ErrMatrixNotInitialized       EnumRuntimeErrors = 5701
	ErrMatrixInconsistent         EnumRuntimeErrors = 5702
	ErrMatrixInvalidSize          EnumRuntimeErrors = 5703
	ErrMatrixInvalidType          EnumRuntimeErrors = 5704
	ErrMatrixFuncNotAllowed       EnumRuntimeErrors = 5705
	ErrMatrixContainsNan          EnumRuntimeErrors = 5706
	ErrMatrixOpenblas             EnumRuntimeErrors = 5707
	ErrMatrixOpenblasParameter    EnumRuntimeErrors = 5708
	ErrOnnxInternal               EnumRuntimeErrors = 5800
	ErrOnnxNotInitialized         EnumRuntimeErrors = 5801
	ErrOnnxNotSupported           EnumRuntimeErrors = 5802
	ErrOnnxRunFailed              EnumRuntimeErrors = 5803
	ErrOnnxInvalidParametersCount EnumRuntimeErrors = 5804
	ErrOnnxInvalidParameter       EnumRuntimeErrors = 5805
	ErrOnnxInvalidParameterType   EnumRuntimeErrors = 5806
	ErrOnnxInvalidParameterSize   EnumRuntimeErrors = 5807
	ErrOnnxWrongDimension         EnumRuntimeErrors = 5808
	ErrUserErrorFirst             EnumRuntimeErrors = 65536
)

var _ Environment = EnvironmentStub{}

func (self EnvironmentStub) MQLInfoInteger(p EnumMqlInfoInteger) Int {
	panic("metatrader5.Environment.MQLInfoInteger is not implemented")
}

func (self EnvironmentStub) MQLInfoString(p EnumMqlInfoString) string {
	panic("metatrader5.Environment.MQLInfoString is not implemented")
}

func (self EnvironmentStub) TerminalInfoInteger(p EnumTerminalInfoInteger) Int {
	panic("metatrader5.Environment.TerminalInfoInteger is not implemented")
}

func (self EnvironmentStub) TerminalInfoDouble(p EnumTerminalInfoDouble) Double {
	panic("metatrader5.Environment.TerminalInfoDouble is not implemented")
}

func (self EnvironmentStub) TerminalInfoString(p EnumTerminalInfoString) string {
	panic("metatrader5.Environment.TerminalInfoString is not implemented")
}

func (self EnvironmentStub) IsStopped() bool {
	panic("metatrader5.Environment.IsStopped is not implemented")
}

func (self EnvironmentStub) UninitializeReason() Int {
	panic("metatrader5.Environment.UninitializeReason is not implemented")
}

func (self EnvironmentStub) TerminalClose(retcode Int) bool {
	panic("metatrader5.Environment.TerminalClose is not implemented")
}

func (self EnvironmentStub) SetReturnError(retcode Int) {
	panic("metatrader5.Environment.SetReturnError is not implemented")
}

func (self EnvironmentStub) GetLastError() Int {
	panic("metatrader5.Environment.GetLastError is not implemented")
}

func (self EnvironmentStub) ResetLastError() {
	panic("metatrader5.Environment.ResetLastError is not implemented")
}

func (self EnvironmentStub) SetUserError(userError Ushort) {
	panic("metatrader5.Environment.SetUserError is not implemented")
}

func (self EnvironmentStub) DebugBreak() {
	panic("metatrader5.Environment.DebugBreak is not implemented")
}
