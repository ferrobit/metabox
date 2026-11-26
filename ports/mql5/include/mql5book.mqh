//+------------------------------------------------------------------+
//|                                                 MQL5Book_API.mqh |
//|   Declarations of MQL5 built-in types, constants and functions   |
//|    Source: "MQL5 Programming for Traders" (MetaQuotes, 2026)     |
//+------------------------------------------------------------------+
// NOTE: This is a reference header. All entities below are built into MQL5,
//       so the MQL5 compiler must not see them again: the whole file is
//       wrapped in "#ifndef __MQL5__" and is skipped by MetaEditor.
//       Use it for reading, searching and IDE hints.
// NOTE: Enumeration values are given only where the book states them.
//       Enumerations without values keep the book order, not the real numbering.
// NOTE: "Grouping" enumerations (marked so) collect integer constants that MQL5
//       defines as plain macros; their enum names are not part of MQL5.
// NOTE: Members and prototypes not present in the book are marked
//       "per MQL5 documentation" (whole enum) or "(doc)" (single member).
// NOTE: Properties of symbols, charts, objects, orders, positions, deals,
//       the terminal and the MQL program, runtime errors and trade return
//       codes are completed to the full lists of the MQL5 documentation
//       (mql5.com/en/docs, November 2026) in the documentation order.
#ifndef __MQL5__
#ifndef MQL5BOOK_API_MQH
#define MQL5BOOK_API_MQH

//====================================================================
// 1. BUILT-IN DATA TYPES
//====================================================================
// Type        Size (bytes)    Description
// char        1               Signed integer, -128 .. 127
// uchar       1               Unsigned integer, 0 .. 255
// bool        1               Logical value: true or false
// short       2               Signed integer, -32768 .. 32767
// ushort      2               Unsigned integer, 0 .. 65535; also a Unicode character
// int         4               Signed integer, -2147483648 .. 2147483647
// uint        4               Unsigned integer, 0 .. 4294967295
// color       4               Color in the 0x00BBGGRR format; literals C'R,G,B' or web names
// enum        4               Enumeration element (integer)
// float       4               Real number, about 7 significant digits
// long        8               Signed integer, -9223372036854775808 .. 9223372036854775807
// ulong       8               Unsigned integer, 0 .. 18446744073709551615
// datetime    8               Seconds since 1970.01.01 00:00; literal D'YYYY.MM.DD hh:mm:ss'
// double      8               Real number, about 16 significant digits
// complex     16              Complex number: two double fields, real and imag
// string      10+             Unicode string of variable length
// vector      n x size        Vector of double (vectorf: float, vectorc: complex)
// matrix      r x c x size    Matrix of double (matrixf: float, matrixc: complex)
// void        0               No value (functions without a result, untyped pointers)

//--- Complex number
struct complex
  {
   double real; // Real part
   double imag; // Imaginary part
  };

//====================================================================
// 2. PREPROCESSOR
//====================================================================
//--- Predefined macros (set by the compiler)
// #define __COUNTER__    // Counter: grows by 1 at each mention during macro expansion
// #define __DATE__       // Compilation date (day)
// #define __DATETIME__   // Compilation date and time
// #define __FILE__       // Name of the compiled file
// #define __FUNCSIG__    // Signature of the current function
// #define __FUNCTION__   // Name of the current function
// #define __LINE__       // Line number in the compiled file
// #define __MQLBUILD__   // Compiler version
// #define __MQL5BUILD__  // Compiler version (synonym of __MQLBUILD__)
// #define __RANDOM__     // Random number of type ulong
// #define __PATH__       // Path to the compiled file
// #define _DEBUG         // Defined when compiling in debug mode
// #define _RELEASE       // Defined when compiling in normal (release) mode

//--- Program properties: #property <name> <value>
// #property copyright                   // String with information about the copyright holder
// #property link                        // String with a link to the developer site
// #property version                     // Program version, "X.Y" for the MQL5 Market
// #property description                 // Program description (several directives are joined)
// #property icon                        // Path to the program logo in ICO format
// #property stacksize                   // Stack size in bytes (by default 4-16 Mb, maximum 64 Mb)
// #property script_show_confirm         // Script: ask for confirmation before start
// #property script_show_inputs          // Script: show the input parameters dialog before start
// #property indicator_chart_window      // Indicator: draw in the main chart window
// #property indicator_separate_window   // Indicator: draw in a separate subwindow
// #property indicator_buffers           // Indicator: number of buffers
// #property indicator_plots             // Indicator: number of graphic plots
// #property indicator_typeN             // Indicator: plot N type (ENUM_DRAW_TYPE)
// #property indicator_colorN            // Indicator: plot N color(s)
// #property indicator_styleN            // Indicator: plot N line style (ENUM_LINE_STYLE)
// #property indicator_widthN            // Indicator: plot N line width
// #property indicator_labelN            // Indicator: plot N label in the Data Window
// #property indicator_minimum           // Indicator: fixed minimum of the subwindow scale
// #property indicator_maximum           // Indicator: fixed maximum of the subwindow scale
// #property indicator_height            // Indicator: fixed subwindow height in pixels
// #property indicator_levelN            // Indicator: value of horizontal level N
// #property indicator_levelcolor        // Indicator: color of horizontal levels
// #property indicator_levelstyle        // Indicator: style of horizontal levels
// #property indicator_levelwidth        // Indicator: width of horizontal levels
// #property indicator_applied_price     // Indicator: default applied price (ENUM_APPLIED_PRICE)
// #property service                     // Program is a service
// #property library                     // Program is a library of exported functions
// #property tester_indicator            // Tester: an indicator used by the program (file name)
// #property tester_file                 // Tester: a file to be passed to agents
// #property tester_library              // Tester: a library to be passed to agents
// #property tester_set                  // Tester: set file with parameter values
// #property tester_no_cache             // Tester: disable the cache of optimization results
// #property tester_everytick_calculate  // Tester: calculate indicators on every tick

//====================================================================
// 3. PREDEFINED VARIABLES (read-only, except _LastError)
//====================================================================
int             _LastError;    // Last error code (analog of GetLastError); reset by ResetLastError
bool            _StopFlag;     // Program stop flag (analog of IsStopped)
int             _UninitReason; // Deinitialization reason code (analog of UninitializeReason)
int             _RandomSeed;   // Current state of the pseudo-random integer generator
bool            _IsX64;        // 64-bit terminal flag (TERMINAL_X64)
string          _Symbol;       // Symbol of the current chart (analog of Symbol)
ENUM_TIMEFRAMES _Period;       // Timeframe of the current chart (analog of Period)
int             _Digits;       // Number of decimal digits of the current symbol price (analog of Digits)
double          _Point;        // Point size of the current symbol in the quote currency (analog of Point)
int             _AppliedTo;    // Type of data the indicator is calculated on (indicators only)

//====================================================================
// 4. CONSTANTS
//====================================================================
//--- Limits of numeric types
#define CHAR_MIN     -128                    // Minimum value of char
#define CHAR_MAX     127                     // Maximum value of char
#define UCHAR_MAX    255                     // Maximum value of uchar
#define SHORT_MIN    -32768                  // Minimum value of short
#define SHORT_MAX    32767                   // Maximum value of short
#define USHORT_MAX   65535                   // Maximum value of ushort
#define INT_MIN      -2147483648             // Minimum value of int
#define INT_MAX      2147483647              // Maximum value of int
#define UINT_MAX     4294967295              // Maximum value of uint
#define LONG_MIN     -9223372036854775808    // Minimum value of long
#define LONG_MAX     9223372036854775807     // Maximum value of long
#define ULONG_MAX    18446744073709551615    // Maximum value of ulong
#define FLT_MIN      1.175494351e-38         // Minimum positive normalized float
#define FLT_MAX      3.402823466e+38         // Maximum float
#define FLT_EPSILON  1.192092896e-07         // Minimum float e such that 1.0 + e != 1.0
#define FLT_DIG      6                       // Significant decimal digits of float
#define FLT_MANT_DIG 24                      // Bits in the float mantissa
#define DBL_MIN      2.2250738585072014e-308 // Minimum positive normalized double
#define DBL_MAX      1.7976931348623158e+308 // Maximum double
#define DBL_EPSILON  2.2204460492503131e-016 // Minimum double e such that 1.0 + e != 1.0
#define DBL_DIG      15                      // Significant decimal digits of double
#define DBL_MANT_DIG 53                      // Bits in the double mantissa

//--- Mathematical constants
#define M_E        2.71828182845904523536  // e
#define M_LOG2E    1.44269504088896340736  // log2(e)
#define M_LOG10E   0.434294481903251827651 // log10(e)
#define M_LN2      0.693147180559945309417 // ln(2)
#define M_LN10     2.30258509299404568402  // ln(10)
#define M_PI       3.14159265358979323846  // pi
#define M_PI_2     1.57079632679489661923  // pi / 2
#define M_PI_4     0.785398163397448309616 // pi / 4
#define M_1_PI     0.318309886183790671538 // 1 / pi
#define M_2_PI     0.636619772367581343076 // 2 / pi
#define M_2_SQRTPI 1.12837916709551257390  // 2 / sqrt(pi)
#define M_SQRT2    1.41421356237309504880  // sqrt(2)
#define M_SQRT1_2  0.707106781186547524401 // 1 / sqrt(2)

//--- Special constants
#define CHARTS_MAX      100     // Maximum number of simultaneously open charts
#define clrNONE         -1      // No color (0xFFFFFFFF)
#define EMPTY_VALUE     DBL_MAX // Empty value in an indicator buffer
#define INVALID_HANDLE  -1      // Invalid handle
#define NULL            0       // Null value of any type
#define WHOLE_ARRAY     -1      // Number of elements up to the end of the array (whole array)
#define WRONG_VALUE     -1      // Wrong value; implicitly cast to any enumeration
#define IS_DEBUG_MODE   0       // Non-zero when the program runs in debug mode (set by the compiler)
#define IS_PROFILE_MODE 0       // Non-zero when the program runs in profiling mode (set by the compiler)

//--- Web colors mentioned in the book (color literal C'R,G,B')
#define clrNone         -1             // No color
#define clrBlack        C'0,0,0'
#define clrWhite        C'255,255,255'
#define clrRed          C'255,0,0'
#define clrGreen        C'0,128,0'
#define clrBlue         C'0,0,255'
#define clrYellow       C'255,255,0'
#define clrAqua         C'0,255,255'
#define clrCyan         C'0,255,255'   // Same as clrAqua
#define clrFuchsia      C'255,0,255'
#define clrMagenta      C'255,0,255'   // Same as clrFuchsia
#define clrGray         C'128,128,128'
#define clrSilver       C'192,192,192'
#define clrLightGray    C'211,211,211'
#define clrAzure        C'240,255,255'
#define clrLightCyan    C'224,255,255'
#define clrOrange       C'255,165,0'
#define clrOrangeRed    C'255,69,0'
#define clrChocolate    C'210,105,30'
#define clrDeepSkyBlue  C'0,191,255'
#define clrDodgerBlue   C'30,144,255'
#define clrMediumOrchid C'186,85,211'

//====================================================================
// 5. ENUMERATIONS
//====================================================================
//+------------------------------------------------------------------+
//| 2-4. Common                                                      |
//+------------------------------------------------------------------+
//--- Days of the week
enum ENUM_DAY_OF_WEEK
  {
   SUNDAY    = 0, // Sunday
   MONDAY    = 1, // Monday
   TUESDAY   = 2, // Tuesday
   WEDNESDAY = 3, // Wednesday
   THURSDAY  = 4, // Thursday
   FRIDAY    = 5, // Friday
   SATURDAY  = 6  // Saturday
  };

//--- Pointer types returned by CheckPointer
enum ENUM_POINTER_TYPE
  {
   POINTER_INVALID,  // Invalid pointer
   POINTER_DYNAMIC,  // Valid pointer to a dynamic object (created by new)
   POINTER_AUTOMATIC // Valid pointer to an automatic object
  };

//--- Categories of real numbers returned by MathClassify
enum ENUM_FP_CLASS
  {
   FP_SUBNORMAL, // Number less than the minimal normalized one (e.g. < DBL_MIN)
   FP_NORMAL,    // Normal number
   FP_ZERO,      // Zero (positive or negative)
   FP_INFINITE,  // Infinity (positive or negative)
   FP_NAN        // Not a number (quiet or signaling NaN)
  };

//--- Origin for FileSeek
enum ENUM_FILE_POSITION
  {
   SEEK_SET, // Beginning of the file
   SEEK_CUR, // Current position of the file pointer
   SEEK_END  // End of the file
  };

//--- File properties for FileGetInteger (* by name: EXISTS, dates, SIZE)
enum ENUM_FILE_PROPERTY_INTEGER
  {
   FILE_EXISTS,      // Check for existence (similar to FileIsExist)
   FILE_CREATE_DATE, // Creation date
   FILE_MODIFY_DATE, // Last modified date
   FILE_ACCESS_DATE, // Last access date
   FILE_SIZE,        // File size in bytes (similar to FileSize)
   FILE_POSITION,    // Pointer position in the file (similar to FileTell)
   FILE_END,         // Position at the end of the file (similar to FileIsEnding)
   FILE_LINE_END,    // Position at the end of a string (similar to FileIsLineEnding)
   FILE_IS_COMMON,   // File opened in terminals shared folder (FILE_COMMON)
   FILE_IS_TEXT,     // File opened as text (FILE_TXT)
   FILE_IS_BINARY,   // File opened as binary (FILE_BIN)
   FILE_IS_CSV,      // File opened as CSV (FILE_CSV)
   FILE_IS_ANSI,     // File opened as ANSI (FILE_ANSI)
   FILE_IS_READABLE, // File opened for reading (FILE_READ)
   FILE_IS_WRITABLE  // File opened for writing (FILE_WRITE)
  };

//--- MQL program types (MQL_PROGRAM_TYPE)
enum ENUM_PROGRAM_TYPE
  {
   PROGRAM_SCRIPT    = 1, // Script
   PROGRAM_EXPERT    = 2, // Expert Advisor
   PROGRAM_INDICATOR = 4, // Indicator
   PROGRAM_SERVICE   = 5  // Service
  };

//--- License types of a Market product (MQL_LICENSE_TYPE)
enum ENUM_LICENSE_TYPE
  {
   LICENSE_FREE = 0, // Free unlimited version
   LICENSE_DEMO = 1, // Demo version of a paid Market product (works only in the tester)
   LICENSE_FULL = 2, // Purchased license, at least 5 activations
   LICENSE_TIME = 3  // Time-limited version (not implemented yet)
  };

//--- Integer properties of the MQL program (MQLInfoInteger)
enum ENUM_MQL_INFO_INTEGER
  {
   MQL_HANDLES_USED,        // Number of active object handles [int]
   MQL_MEMORY_LIMIT,        // Maximum dynamic memory for the program, Mb [int]
   MQL_MEMORY_USED,         // Memory used by the program, Mb [int]
   MQL_PROGRAM_TYPE,        // Program type [ENUM_PROGRAM_TYPE]
   MQL_DLLS_ALLOWED,        // DLL use is allowed for the program [bool]
   MQL_TRADE_ALLOWED,       // Trading is allowed for the program [bool]
   MQL_SIGNALS_ALLOWED,     // Working with Signals is allowed for the program [bool]
   MQL_DEBUG,               // Program runs in debug mode [bool]
   MQL_PROFILER,            // Program runs in profiling mode [bool]
   MQL_TESTER,              // Program runs in the tester [bool]
   MQL_FORWARD,             // Program runs in forward testing [bool]
   MQL_OPTIMIZATION,        // Program runs in optimization [bool]
   MQL_VISUAL_MODE,         // Program runs in visual testing [bool]
   MQL_FRAME_MODE,          // Expert Advisor collects optimization frames on a chart [bool]
   MQL_LICENSE_TYPE,        // License type of the EX5 module [ENUM_LICENSE_TYPE]
   MQL_STARTED_FROM_CONFIG, // Script/EA started from the StartUp section of the config [bool] (doc)
   MQL_LAST_OPENBLAS_ERROR  // info code of the last failed OpenBLAS call [int] (doc)
  };

//--- String properties of the MQL program (MQLInfoString)
enum ENUM_MQL_INFO_STRING
  {
   MQL_PROGRAM_NAME,          // Name of the running program
   MQL_PROGRAM_PATH,          // Path of the running program (docs table spells it MQL5_PROGRAM_PATH)
   MQL_LAST_OPENBLAS_FUNCTION // Name of the last failed OpenBLAS function (doc)
  };

//--- Integer properties of the terminal (TerminalInfoInteger)
enum ENUM_TERMINAL_INFO_INTEGER
  {
   TERMINAL_BUILD,                      // Terminal build number [int]
   TERMINAL_COMMUNITY_ACCOUNT,          // MQL5.community login data present [bool]
   TERMINAL_COMMUNITY_CONNECTION,       // Connected to MQL5.community [bool]
   TERMINAL_CONNECTED,                  // Connected to the trade server [bool]
   TERMINAL_DLLS_ALLOWED,               // DLL use is allowed [bool]
   TERMINAL_TRADE_ALLOWED,              // Algo trading is allowed [bool]
   TERMINAL_EMAIL_ENABLED,              // Email sending is allowed (SMTP configured) [bool]
   TERMINAL_FTP_ENABLED,                // FTP sending is allowed (FTP configured) [bool]
   TERMINAL_NOTIFICATIONS_ENABLED,      // Push notifications to a smartphone are allowed [bool]
   TERMINAL_MAXBARS,                    // Maximum number of bars on a chart [int]
   TERMINAL_MQID,                       // MetaQuotes ID for push notifications is present [bool]
   TERMINAL_CODEPAGE,                   // Code page of the terminal language [int]
   TERMINAL_CPU_CORES,                  // Number of CPU cores [int]
   TERMINAL_DISK_SPACE,                 // Free disk space for MQL5/Files (agent folder in the tester), Mb [int]
   TERMINAL_MEMORY_PHYSICAL,            // Physical memory of the system, Mb [int]
   TERMINAL_MEMORY_TOTAL,               // Memory available to the terminal/agent process, Mb [int]
   TERMINAL_MEMORY_AVAILABLE,           // Free memory of the terminal/agent process, Mb [int]
   TERMINAL_MEMORY_USED,                // Memory used by the terminal/agent, Mb [int]
   TERMINAL_X64,                        // 64-bit terminal [bool]
   TERMINAL_OPENCL_SUPPORT,             // Supported OpenCL version (0x00010002 = 1.2), 0 if none [int]
   TERMINAL_SCREEN_DPI,                 // Screen resolution, dots per inch [int]
   TERMINAL_SCREEN_LEFT,                // Left coordinate of the virtual screen [int]
   TERMINAL_SCREEN_TOP,                 // Top coordinate of the virtual screen [int]
   TERMINAL_SCREEN_WIDTH,               // Width of the virtual screen [int]
   TERMINAL_SCREEN_HEIGHT,              // Height of the virtual screen [int]
   TERMINAL_LEFT,                       // Left coordinate of the terminal on the virtual screen [int]
   TERMINAL_TOP,                        // Top coordinate of the terminal on the virtual screen [int]
   TERMINAL_RIGHT,                      // Right coordinate of the terminal on the virtual screen [int]
   TERMINAL_BOTTOM,                     // Bottom coordinate of the terminal on the virtual screen [int]
   TERMINAL_PING_LAST,                  // Last ping to the trade server, microseconds [int]
   TERMINAL_VPS,                        // Terminal runs on MetaTrader VPS [bool]
   TERMINAL_KEYSTATE_LEFT,              // State of the Left Arrow key [int]
   TERMINAL_KEYSTATE_UP,                // State of the Up Arrow key [int]
   TERMINAL_KEYSTATE_RIGHT,             // State of the Right Arrow key [int]
   TERMINAL_KEYSTATE_DOWN,              // State of the Down Arrow key [int]
   TERMINAL_KEYSTATE_SHIFT,             // State of the Shift key [int]
   TERMINAL_KEYSTATE_CONTROL,           // State of the Ctrl key [int]
   TERMINAL_KEYSTATE_MENU,              // State of the Windows key [int]
   TERMINAL_KEYSTATE_CAPSLOCK,          // State of the CapsLock key [int]
   TERMINAL_KEYSTATE_NUMLOCK,           // State of the NumLock key [int]
   TERMINAL_KEYSTATE_SCRLOCK,           // State of the ScrollLock key [int]
   TERMINAL_KEYSTATE_ENTER,             // State of the Enter key [int]
   TERMINAL_KEYSTATE_INSERT,            // State of the Insert key [int]
   TERMINAL_KEYSTATE_DELETE,            // State of the Delete key [int]
   TERMINAL_KEYSTATE_HOME,              // State of the Home key [int]
   TERMINAL_KEYSTATE_END,               // State of the End key [int]
   TERMINAL_KEYSTATE_TAB,               // State of the Tab key [int]
   TERMINAL_KEYSTATE_PAGEUP,            // State of the PageUp key [int]
   TERMINAL_KEYSTATE_PAGEDOWN,          // State of the PageDown key [int]
   TERMINAL_KEYSTATE_ESCAPE,            // State of the Escape key [int]
   THEME_COLOR_WINDOW,                  // Color theme: Window background [color] (doc)
   THEME_COLOR_WINDOWTEXT,              // Color theme: Window text [color] (doc)
   THEME_COLOR_BTNTEXT,                 // Color theme: Button text [color] (doc)
   THEME_COLOR_GRAYTEXT,                // Color theme: Disabled text [color] (doc)
   THEME_COLOR_INFOTEXT,                // Color theme: Tooltip text [color] (doc)
   THEME_COLOR_INFOBK,                  // Color theme: Tooltip background [color] (doc)
   THEME_COLOR_3DFACE,                  // Color theme: Face of 3D elements [color] (doc)
   THEME_COLOR_3DLIGHT,                 // Color theme: Light side of 3D elements [color] (doc)
   THEME_COLOR_3DSHADOW,                // Color theme: Shadow side of 3D elements [color] (doc)
   THEME_COLOR_3DDKSHADOW,              // Color theme: Dark shadow of 3D elements [color] (doc)
   THEME_COLOR_3DHILIGHT,               // Color theme: Highlight of 3D elements [color] (doc)
   THEME_COLOR_HIGHLIGHT,               // Color theme: Background of selected elements [color] (doc)
   THEME_COLOR_HIGHLIGHTTEXT,           // Color theme: Text of selected elements [color] (doc)
   THEME_COLOR_BTNFACE,                 // Color theme: Button face [color] (doc)
   THEME_COLOR_BTNHILIGHT,              // Color theme: Button highlight [color] (doc)
   THEME_COLOR_BTNSHADOW,               // Color theme: Button shadow [color] (doc)
   THEME_COLOR_MENU,                    // Color theme: Menu background [color] (doc)
   THEME_COLOR_MENUBAR,                 // Color theme: Menu bar background [color] (doc)
   THEME_COLOR_MENUTEXT,                // Color theme: Menu text [color] (doc)
   THEME_COLOR_MENUHILIGHT,             // Color theme: Selected menu item [color] (doc)
   THEME_COLOR_ACTIVECAPTION,           // Color theme: Active window title [color] (doc)
   THEME_COLOR_INACTIVECAPTION,         // Color theme: Inactive window title [color] (doc)
   THEME_COLOR_GRADIENTINACTIVECAPTION, // Color theme: Gradient of an inactive window title [color] (doc)
   THEME_COLOR_CAPTIONTEXT,             // Color theme: Window title text [color] (doc)
   THEME_COLOR_INACTIVECAPTIONTEXT,     // Color theme: Inactive window title text [color] (doc)
   THEME_COLOR_HOTTEXT,                 // Color theme: Hyperlinks and active elements [color] (doc)
   THEME_COLOR_NONE,                    // Color theme: Color not selected [color] (doc)
   THEME_COLOR_SEPARATOR,               // Color theme: Separator [color] (doc)
   THEME_COLOR_SCROLLBACK,              // Color theme: Scrollbar [color] (doc)
   THEME_COLOR_LINE1,                   // Color theme: Odd rows in the Journal [color] (doc)
   THEME_COLOR_LINE2,                   // Color theme: Even rows in the Journal [color] (doc)
   THEME_COLOR_GRID,                    // Color theme: Grid in the Journal [color] (doc)
   THEME_COLOR_SUMMARY,                 // Color theme: Summary row in the Journal [color] (doc)
   THEME_COLOR_ERROR,                   // Color theme: Error message text [color] (doc)
   THEME_COLOR_INVALID,                 // Color theme: Invalid value text [color] (doc)
   THEME_COLOR_NEGATIVE,                // Color theme: Negative value [color] (doc)
   THEME_COLOR_POSITIVE,                // Color theme: Positive value [color] (doc)
   THEME_COLOR_LINK,                    // Color theme: Link [color] (doc)
   THEME_COLOR_LINKHOVER,               // Color theme: Link under the mouse [color] (doc)
   THEME_COLOR_LINKTESTER,              // Color theme: Link to cached test/optimization results [color] (doc)
   THEME_COLOR_TEXTUP,                  // Color theme: Button released state [color] (doc)
   THEME_COLOR_TEXTDOWN,                // Color theme: Button pressed state [color] (doc)
   THEME_COLOR_BACKUP,                  // Color theme: One Click Trading BUY/SELL buttons, price up [color] (doc)
   THEME_COLOR_BACKDOWN,                // Color theme: One Click Trading BUY/SELL buttons, price down [color] (doc)
   THEME_COLOR_CLOSE,                   // Color theme: Close button [color] (doc)
   THEME_COLOR_BUY,                     // Color theme: BUY button [color] (doc)
   THEME_COLOR_SELL,                    // Color theme: SELL button [color] (doc)
   THEME_COLOR_DEPOSIT,                 // Color theme: Deposit button [color] (doc)
   THEME_COLOR_WITHDRAWAL,              // Color theme: Withdrawal button [color] (doc)
   THEME_COLOR_BID,                     // Color theme: Bid line [color] (doc)
   THEME_COLOR_ASK,                     // Color theme: Ask line [color] (doc)
   THEME_COLOR_STOPS,                   // Color theme: Stop line [color] (doc)
   THEME_COLOR_STOPS_RED,               // Color theme: Stop Loss highlight at negative profit (Trade tab) [color] (doc)
   THEME_COLOR_STOPS_GREEN,             // Color theme: Stop Loss highlight at positive profit (Trade tab) [color] (doc)
   THEME_COLOR_CONFIRM,                 // Color theme: Accept button in the order window [color] (doc)
   THEME_COLOR_REQUOTE,                 // Color theme: Requote button in the order window [color] (doc)
   THEME_COLOR_REJECT,                  // Color theme: Reject button in the order window [color] (doc)
   THEME_COLOR_NOTIFICATION,            // Color theme: Server change notification in the order window [color] (doc)
   THEME_COLOR_RATING,                  // Color theme: Rating bar in the learning system [color] (doc)
   THEME_COLOR_BOOK_BUY,                // Color theme: Buy levels in the Depth of Market [color] (doc)
   THEME_COLOR_BOOK_SELL,               // Color theme: Sell levels in the Depth of Market [color] (doc)
   THEME_COLOR_BOOK_LAST,               // Color theme: Last trade in the Depth of Market [color] (doc)
   THEME_COLOR_BOOK_STOP,               // Color theme: Stop Loss level in the Depth of Market [color] (doc)
   THEME_COLOR_BOOK_SPREAD,             // Color theme: Levels within the spread in the Depth of Market [color] (doc)
   THEME_COLOR_TICKS_BID,               // Color theme: Bid line on the tick chart of the order window [color] (doc)
   THEME_COLOR_TICKS_ASK,               // Color theme: Ask line on the tick chart of the order window [color] (doc)
   THEME_COLOR_TICKS_LAST,              // Color theme: Last line on the tick chart of the order window [color] (doc)
   THEME_COLOR_TICKS_CROSS,             // Color theme: Crosshair on the tick chart of the order window [color] (doc)
   THEME_COLOR_TICKS_SL,                // Color theme: Stop Loss line on the tick chart of the order window [color] (doc)
   THEME_COLOR_TICKS_TP,                // Color theme: Take Profit line on the tick chart of the order window [color] (doc)
   THEME_COLOR_TESTER_START,            // Color theme: Tester Start button [color] (doc)
   THEME_COLOR_TESTER_STOP,             // Color theme: Tester Stop button [color] (doc)
   THEME_COLOR_TESTER_START_FRAME,      // Color theme: Tester Start button border [color] (doc)
   THEME_COLOR_TESTER_STOP_FRAME,       // Color theme: Tester Stop button border [color] (doc)
   THEME_COLOR_TESTER_PROGRESS,         // Color theme: Tester progress bar [color] (doc)
   THEME_COLOR_TESTER_BALANCE,          // Color theme: Tester balance line [color] (doc)
   THEME_COLOR_TESTER_EQUITY,           // Color theme: Tester equity line [color] (doc)
   THEME_COLOR_TESTER_MARGIN,           // Color theme: Tester deposit load graph [color] (doc)
   THEME_COLOR_PROFILER_CALL,           // Color theme: Profiler: code line with a call [color] (doc)
   THEME_COLOR_PROFILER_CALLSEL,        // Color theme: Profiler: selected code line with a call [color] (doc)
   THEME_COLOR_PROFILER_LINE,           // Color theme: Profiler Journal line [color] (doc)
   THEME_COLOR_PROFILER_LINESEL         // Color theme: Profiler Journal selected line [color] (doc)
  };

//--- Double properties of the terminal (TerminalInfoDouble)
enum ENUM_TERMINAL_INFO_DOUBLE
  {
   TERMINAL_COMMUNITY_BALANCE, // Balance in MQL5.community
   TERMINAL_RETRANSMISSION     // Percentage of resent TCP/IP packets
  };

//--- String properties of the terminal (TerminalInfoString)
enum ENUM_TERMINAL_INFO_STRING
  {
   TERMINAL_LANGUAGE,         // Terminal language
   TERMINAL_COMPANY,          // Company (broker) name
   TERMINAL_NAME,             // Terminal name
   TERMINAL_PATH,             // Folder the terminal is started from
   TERMINAL_DATA_PATH,        // Folder with terminal data
   TERMINAL_COMMONDATA_PATH,  // Common folder of all terminals on the computer
   TERMINAL_CPU_NAME,         // CPU name (doc)
   TERMINAL_CPU_ARCHITECTURE, // CPU architecture (doc)
   TERMINAL_OS_VERSION,       // Operating system name (doc)
   TERMINAL_COLORTHEME_NAME   // Color scheme: "Light" or "Dark" (doc)
  };

//+------------------------------------------------------------------+
//| 4.10 Matrices and vectors                                        |
//+------------------------------------------------------------------+
//--- Bar fields for matrix/vector CopyRates (bit mask)
enum ENUM_COPY_RATES
  {
   COPY_RATES_OPEN        = 1,   // Open prices
   COPY_RATES_HIGH        = 2,   // High prices
   COPY_RATES_LOW         = 4,   // Low prices
   COPY_RATES_CLOSE       = 8,   // Close prices
   COPY_RATES_TIME        = 16,  // Bar opening times
   COPY_RATES_VOLUME_TICK = 32,  // Tick volumes
   COPY_RATES_VOLUME_REAL = 64,  // Real volumes
   COPY_RATES_SPREAD      = 128, // Spreads
   COPY_RATES_OHLC        = 15,  // Open, High, Low, Close
   COPY_RATES_OHLCT       = 31   // Open, High, Low, Close, Time
  };

//--- Tick types and fields for CopyTicks and matrix/vector CopyTicks
enum ENUM_COPY_TICKS
  {
   COPY_TICKS_INFO    = 1,       // Ticks generated by Bid and/or Ask changes
   COPY_TICKS_TRADE   = 2,       // Ticks generated by Last and Volume changes
   COPY_TICKS_ALL     = 3,       // All ticks
   COPY_TICKS_TIME_MS = 1 << 8,  // Time in milliseconds
   COPY_TICKS_BID     = 1 << 9,  // Bid price
   COPY_TICKS_ASK     = 1 << 10, // Ask price
   COPY_TICKS_LAST    = 1 << 11, // Last price
   COPY_TICKS_VOLUME  = 1 << 12, // Volume
   COPY_TICKS_FLAGS   = 1 << 13  // Tick flags
  };

//--- Vector norms for vector::Norm (members per MQL5 documentation)
enum ENUM_VECTOR_NORM
  {
   VECTOR_NORM_INF,       // Infinity norm: maximum absolute value
   VECTOR_NORM_MINUS_INF, // Minus infinity norm: minimum absolute value
   VECTOR_NORM_P          // P-norm (p is passed in norm_p)
  };

//--- Matrix norms for matrix::Norm and Cond (members per MQL5 documentation)
enum ENUM_MATRIX_NORM
  {
   MATRIX_NORM_FROBENIUS, // Frobenius norm
   MATRIX_NORM_SPECTRAL,  // Spectral norm
   MATRIX_NORM_NUCLEAR,   // Nuclear norm
   MATRIX_NORM_INF,       // Infinity norm
   MATRIX_NORM_MINUS_INF, // Minus infinity norm
   MATRIX_NORM_P1,        // P1 norm
   MATRIX_NORM_MINUS_P1,  // Minus P1 norm
   MATRIX_NORM_P2,        // P2 norm
   MATRIX_NORM_MINUS_P2   // Minus P2 norm
  };

//--- Modes of vector::Convolve and Correlate (members per MQL5 documentation)
enum ENUM_VECTOR_CONVOLVE
  {
   VECTOR_CONVOLVE_FULL, // Full convolution at every overlap point
   VECTOR_CONVOLVE_SAME, // Result of the length of the longer vector
   VECTOR_CONVOLVE_VALID // Only points where the vectors fully overlap
  };

//--- Regression metrics for RegressionMetric (members per MQL5 documentation)
enum ENUM_REGRESSION_METRIC
  {
   REGRESSION_MAE,  // Mean absolute error
   REGRESSION_MSE,  // Mean squared error
   REGRESSION_RMSE, // Root mean squared error
   REGRESSION_R2,   // R-squared (coefficient of determination)
   REGRESSION_MAPE, // Mean absolute percentage error
   REGRESSION_MSPE, // Mean squared percentage error
   REGRESSION_RMSLE // Root mean squared logarithmic error
  };

//--- Activation functions for Activation/Derivative (members per MQL5 documentation)
enum ENUM_ACTIVATION_FUNCTION
  {
   AF_ELU,          // Exponential linear unit
   AF_EXP,          // Exponential
   AF_GELU,         // Gaussian error linear unit
   AF_HARD_SIGMOID, // Hard sigmoid
   AF_LINEAR,       // Linear
   AF_LRELU,        // Leaky rectified linear unit
   AF_RELU,         // Rectified linear unit
   AF_SELU,         // Scaled exponential linear unit
   AF_SIGMOID,      // Sigmoid
   AF_SOFTMAX,      // Softmax
   AF_SOFTPLUS,     // Softplus
   AF_SOFTSIGN,     // Softsign
   AF_SWISH,        // Swish
   AF_TANH,         // Hyperbolic tangent
   AF_TRELU         // Thresholded rectified linear unit
  };

//--- Loss functions for Loss (members per MQL5 documentation)
enum ENUM_LOSS_FUNCTION
  {
   LOSS_MSE,       // Mean squared error
   LOSS_MAE,       // Mean absolute error
   LOSS_CCE,       // Categorical cross-entropy
   LOSS_BCE,       // Binary cross-entropy
   LOSS_MAPE,      // Mean absolute percentage error
   LOSS_MSLE,      // Mean squared logarithmic error
   LOSS_KLD,       // Kullback-Leibler divergence
   LOSS_COSINE,    // Cosine similarity/proximity
   LOSS_POISSON,   // Poisson
   LOSS_HINGE,     // Hinge
   LOSS_SQ_HINGE,  // Squared hinge
   LOSS_CAT_HINGE, // Categorical hinge
   LOSS_LOG_COSH,  // Logarithm of the hyperbolic cosine
   LOSS_HUBER      // Huber
  };

//+------------------------------------------------------------------+
//| 5.1-5.5 Programs, timeseries and indicators                      |
//+------------------------------------------------------------------+
//--- Return codes of OnInit
enum ENUM_INIT_RETCODE
  {
   INIT_SUCCEEDED,            // (value 0) Successful initialization, program execution continues
   INIT_FAILED,               // (value 1) Initialization failed due to fatal errors, execution stops
   INIT_PARAMETERS_INCORRECT, // Incorrect set of input parameters, program execution is impossible
   INIT_AGENT_NOT_SUITABLE    // Tester: this agent is not suitable for testing (RAM, OpenCL, etc.)
  };

//--- Chart timeframes
enum ENUM_TIMEFRAMES
  {
   PERIOD_CURRENT = 0,     // Current chart period
   PERIOD_M1      = 1,     // 1 minute
   PERIOD_M2      = 2,     // 2 minutes
   PERIOD_M3      = 3,     // 3 minutes
   PERIOD_M4      = 4,     // 4 minutes
   PERIOD_M5      = 5,     // 5 minutes
   PERIOD_M6      = 6,     // 6 minutes
   PERIOD_M10     = 10,    // 10 minutes
   PERIOD_M12     = 12,    // 12 minutes
   PERIOD_M15     = 15,    // 15 minutes
   PERIOD_M20     = 20,    // 20 minutes
   PERIOD_M30     = 30,    // 30 minutes
   PERIOD_H1      = 16385, // 1 hour
   PERIOD_H2      = 16386, // 2 hours
   PERIOD_H3      = 16387, // 3 hours
   PERIOD_H4      = 16388, // 4 hours
   PERIOD_H6      = 16390, // 6 hours
   PERIOD_H8      = 16392, // 8 hours
   PERIOD_H12     = 16396, // 12 hours
   PERIOD_D1      = 16408, // 1 day
   PERIOD_W1      = 32769, // 1 Week
   PERIOD_MN1     = 49153  // 1 month
  };

//--- Timeseries properties (SeriesInfoInteger)
enum ENUM_SERIES_INFO_INTEGER
  {
   SERIES_BARS_COUNT,        // Number of bars by symbol/period, see Bars [long]
   SERIES_FIRSTDATE,         // Very first date by symbol/period [datetime]
   SERIES_LASTBAR_DATE,      // Opening time of the last bar by symbol/period [datetime]
   SERIES_SYNCHRONIZED,      // Data of symbol/period is synchronized between terminal and server [bool]
   SERIES_SERVER_FIRSTDATE,  // First date in the server history of the symbol (any period) [datetime]
   SERIES_TERMINAL_FIRSTDATE // First date in the terminal history of the symbol (any period) [datetime]
  };

//--- Timeseries types for iHighest/iLowest
enum ENUM_SERIESMODE
  {
   MODE_OPEN,        // Opening price
   MODE_LOW,         // Low price
   MODE_HIGH,        // High price
   MODE_CLOSE,       // Closing price
   MODE_VOLUME,      // Tick volume
   MODE_REAL_VOLUME, // Real volume
   MODE_SPREAD       // Spread
  };

//--- Indicator buffer types (SetIndexBuffer)
enum ENUM_INDEXBUFFER_TYPE
  {
   INDICATOR_DATA,        // Data to render
   INDICATOR_COLOR_INDEX, // Rendering colors
   INDICATOR_CALCULATIONS // Internal results of intermediate calculations
  };

//--- Integer plot properties (PlotIndexSetInteger)
enum ENUM_PLOT_PROPERTY_INTEGER
  {
   PLOT_ARROW,         // Arrow code from Wingdings font for DRAW_ARROW charts [uchar]
   PLOT_ARROW_SHIFT,   // Vertical arrow offset for DRAW_ARROW charts [int]
   PLOT_DRAW_BEGIN,    // Index of the first bar (from left to right) where the data starts [int]
   PLOT_DRAW_TYPE,     // Plot (chart) type [ENUM_DRAW_TYPE]
   PLOT_SHOW_DATA,     // Show plot values in the Data Window [bool]
   PLOT_SHIFT,         // Shift of the indicator graphics along the time axis in bars [int]
   PLOT_LINE_STYLE,    // Line drawing style [ENUM_LINE_STYLE]
   PLOT_LINE_WIDTH,    // Line thickness in pixels (1 - 5) [int]
   PLOT_COLOR_INDEXES, // Number of colors (1 - 64) [int]
   PLOT_LINE_COLOR     // Rendering color (modifier is the color number) [color]
  };

//--- Double plot properties (PlotIndexSetDouble)
enum ENUM_PLOT_PROPERTY_DOUBLE
  {
   PLOT_EMPTY_VALUE // Empty value that is not drawn (EMPTY_VALUE by default)
  };

//--- String plot properties (PlotIndexSetString)
enum ENUM_PLOT_PROPERTY_STRING
  {
   PLOT_LABEL // Plot name shown in the Data Window and tooltips
  };

//--- Plot drawing types (PLOT_DRAW_TYPE)
enum ENUM_DRAW_TYPE
  {
   DRAW_NONE,             // Nothing is drawn; values are shown in the Data Window
   DRAW_LINE,             // Curved line by buffer values ("empty" elements form a gap in the line)
   DRAW_SECTION,          // Segments between non-empty buffer elements
   DRAW_ARROW,            // Characters (labels)
   DRAW_HISTOGRAM,        // Histogram from zero line to buffer values
   DRAW_HISTOGRAM2,       // Histogram between the values of paired elements of two indicator buffers
   DRAW_ZIGZAG,           // Segments between non-empty elements of two buffers
   DRAW_FILLING,          // Color filling of the channel between two lines by paired values in two buffers
   DRAW_BARS,             // Bars from four buffers (OHLC)
   DRAW_CANDLES,          // Candlesticks from four buffers (OHLC)
   DRAW_COLOR_LINE,       // Multi-colored line
   DRAW_COLOR_SECTION,    // Multi-colored segments
   DRAW_COLOR_ARROW,      // Multi-colored arrows
   DRAW_COLOR_HISTOGRAM,  // Multi-colored histogram from the zero line
   DRAW_COLOR_HISTOGRAM2, // Multi-colored histogram between paired values of two indicator buffers
   DRAW_COLOR_ZIGZAG,     // Multi-colored ZigZag
   DRAW_COLOR_BARS,       // Multi-colored bars
   DRAW_COLOR_CANDLES     // Multi-colored candles
  };

//--- Line styles
enum ENUM_LINE_STYLE
  {
   STYLE_SOLID,     // Solid line
   STYLE_DASH,      // Dashed line
   STYLE_DOT,       // Dotted line
   STYLE_DASHDOT,   // Dot-dash line
   STYLE_DASHDOTDOT // Dash-two dots
  };

//--- Integer indicator properties (IndicatorSetInteger)
enum ENUM_CUSTOMIND_PROPERTY_INTEGER
  {
   INDICATOR_DIGITS,     // Accuracy of displaying indicator values (digits after the decimal point)
   INDICATOR_HEIGHT,     // Fixed height of the indicator subwindow, pixels
   INDICATOR_LEVELS,     // Number of horizontal levels in the indicator window
   INDICATOR_LEVELCOLOR, // Level line color [color]; modifier is the level number
   INDICATOR_LEVELSTYLE, // Level line style [ENUM_LINE_STYLE]; modifier is the level number
   INDICATOR_LEVELWIDTH  // Level line width (1-5); modifier is the level number
  };

//--- Double indicator properties (IndicatorSetDouble)
enum ENUM_CUSTOMIND_PROPERTY_DOUBLE
  {
   INDICATOR_MINIMUM,   // Minimum on the vertical axis
   INDICATOR_MAXIMUM,   // Maximum on the vertical axis
   INDICATOR_LEVELVALUE // Horizontal level value (the number is set in the modifier parameter)
  };

//--- String indicator properties (IndicatorSetString)
enum ENUM_CUSTOMIND_PROPERTY_STRING
  {
   INDICATOR_SHORTNAME, // Indicator public title
   INDICATOR_LEVELTEXT  // Description of the level (the number is indicated in the modifier)
  };

//--- Price types for indicator calculation
enum ENUM_APPLIED_PRICE
  {
   PRICE_CLOSE    = 1, // Bar closing price
   PRICE_OPEN     = 2, // Bar opening price
   PRICE_HIGH     = 3, // Bar high price
   PRICE_LOW      = 4, // Bar low price
   PRICE_MEDIAN   = 5, // Median price, (high+low)/2
   PRICE_TYPICAL  = 6, // Typical price, (high+low+close)/3
   PRICE_WEIGHTED = 7  // Weighted average price, (high+low+close+close)/4
  };

//--- Volume types for indicator calculation
enum ENUM_APPLIED_VOLUME
  {
   VOLUME_TICK = 0, // Tick volume
   VOLUME_REAL = 1  // Trading volume
  };

//--- Moving average methods
enum ENUM_MA_METHOD
  {
   MODE_SMA  = 0, // Simple averaging
   MODE_EMA  = 1, // Exponential averaging
   MODE_SMMA = 2, // Smoothed averaging
   MODE_LWMA = 3  // Linearly weighted averaging
  };

//--- Stochastic price fields
enum ENUM_STO_PRICE
  {
   STO_LOWHIGH    = 0, // Calculation by Low/High prices
   STO_CLOSECLOSE = 1  // Calculation by Close/Close prices
  };

//--- Data types of MqlParam.type
enum ENUM_DATATYPE
  {
   TYPE_BOOL,     // Type bool
   TYPE_CHAR,     // Type char
   TYPE_UCHAR,    // Type uchar
   TYPE_SHORT,    // Type short
   TYPE_USHORT,   // Type ushort
   TYPE_COLOR,    // Type color
   TYPE_INT,      // Type int
   TYPE_UINT,     // Type uint
   TYPE_DATETIME, // Type datetime
   TYPE_LONG,     // Type long
   TYPE_ULONG,    // Type ulong
   TYPE_FLOAT,    // Type float
   TYPE_DOUBLE,   // Type double
   TYPE_STRING    // Type string
  };

//--- Built-in indicator types for IndicatorCreate
enum ENUM_INDICATOR
  {
   IND_AC,         // Accelerator Oscillator
   IND_AD,         // Accumulation/Distribution
   IND_ADX,        // Average Directional Index
   IND_ADXW,       // ADX by Welles Wilder
   IND_ALLIGATOR,  // Alligator
   IND_AMA,        // Adaptive Moving Average
   IND_AO,         // Awesome Oscillator
   IND_ATR,        // Average True Range
   IND_BANDS,      // Bollinger Bands®
   IND_BEARS,      // Bears Power
   IND_BULLS,      // Bulls Power
   IND_BWMFI,      // Market Facilitation Index
   IND_CCI,        // Commodity Channel Index
   IND_CHAIKIN,    // Chaikin Oscillator
   IND_CUSTOM,     // Custom indicator
   IND_DEMA,       // Double Exponential Moving Average
   IND_DEMARKER,   // DeMarker
   IND_ENVELOPES,  // Envelopes
   IND_FORCE,      // Force Index
   IND_FRACTALS,   // Fractals
   IND_FRAMA,      // Fractal Adaptive Moving Average
   IND_GATOR,      // Gator Oscillator
   IND_ICHIMOKU,   // Ichimoku Kinko Hyo
   IND_MA,         // Moving Average
   IND_MACD,       // MACD
   IND_MFI,        // Money Flow Index
   IND_MOMENTUM,   // Momentum
   IND_OBV,        // On Balance Volume
   IND_OSMA,       // OsMA
   IND_RSI,        // Relative Strength Index
   IND_RVI,        // Relative Vigor Index
   IND_SAR,        // Parabolic SAR
   IND_STDDEV,     // Standard Deviation
   IND_STOCHASTIC, // Stochastic Oscillator
   IND_TEMA,       // Triple Exponential Moving Average
   IND_TRIX,       // Triple Exponential Moving Averages Oscillator
   IND_VIDYA,      // Variable Index Dynamic Average
   IND_VOLUMES,    // Volumes
   IND_WPR         // Williams Percent Range
  };

//+------------------------------------------------------------------+
//| 5.7, 5.9 Charts and chart events                                 |
//+------------------------------------------------------------------+
//--- Integer chart properties (ChartSetInteger/ChartGetInteger)
enum ENUM_CHART_PROPERTY_INTEGER
  {
   CHART_SHOW,                // Show the price chart; false hides all its attributes and paddings [bool]
   CHART_IS_OBJECT,           // Chart is a Chart object (OBJ_CHART) (read-only) [bool]
   CHART_BRING_TO_TOP,        // Show the chart on top of other charts [bool]
   CHART_CONTEXT_MENU,        // Enable the context menu (right mouse button) [bool]
   CHART_CROSSHAIR_TOOL,      // Enable the Crosshair tool (middle mouse button) [bool]
   CHART_MOUSE_SCROLL,        // Scroll the chart with the left mouse button or the wheel [bool]
   CHART_EVENT_MOUSE_WHEEL,   // Send CHARTEVENT_MOUSE_WHEEL events to the chart [bool]
   CHART_EVENT_MOUSE_MOVE,    // Send CHARTEVENT_MOUSE_MOVE events to the chart [bool]
   CHART_EVENT_OBJECT_CREATE, // Send CHARTEVENT_OBJECT_CREATE events to the chart [bool]
   CHART_EVENT_OBJECT_DELETE, // Send CHARTEVENT_OBJECT_DELETE events to the chart [bool]
   CHART_MODE,                // Chart type: candles, bars or line [ENUM_CHART_MODE]
   CHART_FOREGROUND,          // Price chart in the foreground [bool]
   CHART_SHIFT,               // Indent of the price chart from the right edge [bool]
   CHART_AUTOSCROLL,          // Automatic scrolling to the right edge [bool]
   CHART_KEYBOARD_CONTROL,    // Control the chart from the keyboard (Home, End, PageUp/Down, +/-) [bool]
   CHART_QUICK_NAVIGATION,    // Enable the quick navigation bar (Space, Enter) [bool]
   CHART_SCALE,               // Scale (0 to 5) [int]
   CHART_SCALEFIX,            // Fixed scale mode [bool]
   CHART_SCALEFIX_11,         // Scale mode 1:1 [bool]
   CHART_SCALE_PT_PER_BAR,    // Scale in points per bar mode [bool]
   CHART_SHOW_TICKER,         // Show the symbol ticker in the upper left corner [bool]
   CHART_SHOW_OHLC,           // Show OHLC values in the upper left corner [bool]
   CHART_SHOW_BID_LINE,       // Show the Bid line [bool]
   CHART_SHOW_ASK_LINE,       // Show the Ask line [bool]
   CHART_SHOW_LAST_LINE,      // Show the Last line [bool]
   CHART_SHOW_PERIOD_SEP,     // Show vertical separators between periods [bool]
   CHART_SHOW_GRID,           // Show the grid [bool]
   CHART_SHOW_VOLUMES,        // Show volumes [ENUM_CHART_VOLUME_MODE]
   CHART_SHOW_OBJECT_DESCR,   // Show text descriptions of objects [bool]
   CHART_SHOW_TRADE_HISTORY,  // Show history deals as entry/exit arrows [bool] (doc)
   CHART_VISIBLE_BARS,        // Number of bars visible on the chart (read-only) [int]
   CHART_WINDOWS_TOTAL,       // Number of windows including subwindows (read-only) [int]
   CHART_WINDOW_IS_VISIBLE,   // Subwindow visibility; modifier is the subwindow (read-only) [bool]
   CHART_WINDOW_HANDLE,       // Window handle HWND (read-only) [int]
   CHART_WINDOW_YDISTANCE,    // Distance from the main window top to the subwindow, pixels (read-only) [int]
   CHART_FIRST_VISIBLE_BAR,   // Number of the first visible bar, counted from the right (read-only) [int]
   CHART_WIDTH_IN_BARS,       // Chart width in bars (read-only) [int]
   CHART_WIDTH_IN_PIXELS,     // Chart width in pixels (read-only) [int]
   CHART_HEIGHT_IN_PIXELS,    // Chart height in pixels; modifier is the subwindow [int]
   CHART_COLOR_BACKGROUND,    // Background color [color]
   CHART_COLOR_FOREGROUND,    // Color of axes, scales and OHLC line [color]
   CHART_COLOR_GRID,          // Grid color [color]
   CHART_COLOR_VOLUME,        // Color of volumes and position opening levels [color]
   CHART_COLOR_CHART_UP,      // Color of an up bar, its shadow and bullish candle body edging [color]
   CHART_COLOR_CHART_DOWN,    // Color of a down bar, its shadow and bearish candle body edging [color]
   CHART_COLOR_CHART_LINE,    // Color of the line chart and Doji candlesticks [color]
   CHART_COLOR_CANDLE_BULL,   // Bullish candlestick body color [color]
   CHART_COLOR_CANDLE_BEAR,   // Bearish candlestick body color [color]
   CHART_COLOR_BID,           // Bid line color [color]
   CHART_COLOR_ASK,           // Ask line color [color]
   CHART_COLOR_LAST,          // Last price line color [color]
   CHART_COLOR_STOP_LEVEL,    // Color of Stop Loss and Take Profit levels [color]
   CHART_SHOW_TRADE_LEVELS,   // Show trading levels (positions, Stop Loss, Take Profit, orders) [bool]
   CHART_DRAG_TRADE_LEVELS,   // Allow dragging trading levels with the mouse [bool]
   CHART_SHOW_DATE_SCALE,     // Show the time scale [bool]
   CHART_SHOW_PRICE_SCALE,    // Show the price scale [bool]
   CHART_SHOW_ONE_CLICK,      // Show the One Click Trading panel [bool]
   CHART_IS_MAXIMIZED,        // Chart window is maximized (read-only) [bool]
   CHART_IS_MINIMIZED,        // Chart window is minimized (read-only) [bool]
   CHART_IS_DOCKED,           // Chart window is docked; false allows dragging it out [bool]
   CHART_FLOAT_LEFT,          // Left coordinate of the undocked window on the virtual screen [int]
   CHART_FLOAT_TOP,           // Top coordinate of the undocked window on the virtual screen [int]
   CHART_FLOAT_RIGHT,         // Right coordinate of the undocked window on the virtual screen [int]
   CHART_FLOAT_BOTTOM         // Bottom coordinate of the undocked window on the virtual screen [int]
  };

//--- Double chart properties (ChartSetDouble/ChartGetDouble)
enum ENUM_CHART_PROPERTY_DOUBLE
  {
   CHART_SHIFT_SIZE,     // Indent of the zero bar from the right edge, percent (10-50)
   CHART_FIXED_POSITION, // Fixed position of the chart from the left edge, percent
   CHART_FIXED_MAX,      // Fixed chart maximum
   CHART_FIXED_MIN,      // Fixed chart minimum
   CHART_POINTS_PER_BAR, // Scale in points per bar
   CHART_PRICE_MIN,      // Chart minimum; modifier is the subwindow (read-only)
   CHART_PRICE_MAX       // Chart maximum; modifier is the subwindow (read-only)
  };

//--- String chart properties (ChartSetString/ChartGetString)
enum ENUM_CHART_PROPERTY_STRING
  {
   CHART_COMMENT,     // Comment text on the chart
   CHART_EXPERT_NAME, // Name of the Expert Advisor on the chart (read-only)
   CHART_SCRIPT_NAME  // Name of the script on the chart (read-only)
  };

//--- Chart display modes (CHART_MODE)
enum ENUM_CHART_MODE
  {
   CHART_BARS    = 0, // Display as bars
   CHART_CANDLES = 1, // Display as Japanese candlesticks
   CHART_LINE    = 2  // Display as a line drawn at Close prices
  };

//--- Volume display modes (CHART_SHOW_VOLUMES)
enum ENUM_CHART_VOLUME_MODE
  {
   CHART_VOLUME_HIDE = 0, // Volumes are hidden
   CHART_VOLUME_TICK = 1, // Tick volumes
   CHART_VOLUME_REAL = 2  // Trading volumes (if any)
  };

//--- Reference positions for ChartNavigate
enum ENUM_CHART_POSITION
  {
   CHART_BEGIN,       // Chart beginning (oldest prices)
   CHART_CURRENT_POS, // Current position
   CHART_END          // Chart end (latest prices)
  };

//--- Chart event identifiers for OnChartEvent
enum ENUM_CHART_EVENT
  {
   CHARTEVENT_KEYDOWN,        // Keyboard action
   CHARTEVENT_MOUSE_MOVE,     // Mouse move and button clicks (if CHART_EVENT_MOUSE_MOVE is set)
   CHARTEVENT_MOUSE_WHEEL,    // Mouse wheel click or scroll (if CHART_EVENT_MOUSE_WHEEL is set)
   CHARTEVENT_CLICK,          // Mouse-click on the chart
   CHARTEVENT_OBJECT_CREATE,  // Graphical object created (if CHART_EVENT_OBJECT_CREATE is set)
   CHARTEVENT_OBJECT_CHANGE,  // Graphical object changed via the properties dialog
   CHARTEVENT_OBJECT_DELETE,  // Graphical object deleted (if CHART_EVENT_OBJECT_DELETE is set)
   CHARTEVENT_OBJECT_CLICK,   // Mouse-click on a graphical object
   CHARTEVENT_OBJECT_DRAG,    // Dragging a graphical object
   CHARTEVENT_OBJECT_ENDEDIT, // Text editing finished in an OBJ_EDIT object
   CHARTEVENT_CHART_CHANGE,   // Chart size or properties changed (also via the properties dialog)
   CHARTEVENT_CUSTOM,         // First identifier of custom events
   CHARTEVENT_CUSTOM_LAST     // Last identifier of custom events
  };

//+------------------------------------------------------------------+
//| 5.8 Graphical objects                                            |
//+------------------------------------------------------------------+
//--- Graphical object types (ObjectCreate)
enum ENUM_OBJECT
  {
   OBJ_VLINE,             // Vertical line (time only); anchor points: 1
   OBJ_HLINE,             // Horizontal line (price only); anchor points: 1
   OBJ_TREND,             // Trend line; anchor points: 2
   OBJ_ARROWED_LINE,      // Line with an arrow at the end; anchor points: 2
   OBJ_CYCLES,            // Cycle lines (periodic vertical lines); anchor points: 2
   OBJ_CHANNEL,           // Equidistant channel; anchor points: 3
   OBJ_STDDEVCHANNEL,     // Standard deviation channel; anchor points: 2
   OBJ_REGRESSION,        // Linear regression channel; anchor points: 2
   OBJ_PITCHFORK,         // Andrews' pitchfork; anchor points: 3
   OBJ_FIBO,              // Fibonacci levels; anchor points: 2
   OBJ_FIBOTIMES,         // Fibonacci time zones; anchor points: 2
   OBJ_FIBOFAN,           // Fibonacci fan; anchor points: 2
   OBJ_FIBOARC,           // Fibonacci arcs; anchor points: 2
   OBJ_FIBOCHANNEL,       // Fibonacci channel; anchor points: 3
   OBJ_EXPANSION,         // Fibonacci expansion; anchor points: 3
   OBJ_GANNLINE,          // Gann line; anchor points: 2
   OBJ_GANNFAN,           // Gann fan; anchor points: 2
   OBJ_GANNGRID,          // Gann grid; anchor points: 2
   OBJ_ELLIOTWAVE5,       // Elliott impulse wave; anchor points: 5
   OBJ_ELLIOTWAVE3,       // Elliott corrective wave; anchor points: 3
   OBJ_RECTANGLE,         // Rectangle; anchor points: 2
   OBJ_TRIANGLE,          // Triangle; anchor points: 3
   OBJ_ELLIPSE,           // Ellipse; anchor points: 3
   OBJ_ARROW_THUMB_UP,    // Thumbs up mark; anchor points: 1
   OBJ_ARROW_THUMB_DOWN,  // Thumbs down mark; anchor points: 1
   OBJ_ARROW_UP,          // Up arrow mark; anchor points: 1
   OBJ_ARROW_DOWN,        // Down arrow mark; anchor points: 1
   OBJ_ARROW_STOP,        // Stop mark; anchor points: 1
   OBJ_ARROW_CHECK,       // Check mark; anchor points: 1
   OBJ_ARROW_LEFT_PRICE,  // Left price label; anchor points: 1
   OBJ_ARROW_RIGHT_PRICE, // Right price label; anchor points: 1
   OBJ_ARROW_BUY,         // Buy sign (blue up arrow); anchor points: 1
   OBJ_ARROW_SELL,        // Sell sign (red down arrow); anchor points: 1
   OBJ_ARROW,             // Arbitrary Wingdings character; anchor points: 1
   OBJ_TEXT,              // Text; anchor points: 1
   OBJ_BITMAP,            // Picture; anchor points: 1
   OBJ_EVENT,             // Event mark at the bottom of the main window; anchor points: 1
   OBJ_LABEL,             // Text label (screen coordinates)
   OBJ_RECTANGLE_LABEL,   // Rectangular panel (screen coordinates)
   OBJ_BITMAP_LABEL,      // Panel with an image (screen coordinates)
   OBJ_BUTTON,            // Button (screen coordinates)
   OBJ_EDIT,              // Input field (screen coordinates)
   OBJ_CHART,             // Chart object (screen coordinates)
   OBJ_TRENDBYANGLE       // Trend line by angle (anchor points: 2)
  };

//--- Integer object properties (ObjectSetInteger/ObjectGetInteger)
enum ENUM_OBJECT_PROPERTY_INTEGER
  {
   OBJPROP_COLOR,       // Color of the line and the main element (font, fill) [color]
   OBJPROP_STYLE,       // Line style [ENUM_LINE_STYLE]
   OBJPROP_WIDTH,       // Line width, pixels [int]
   OBJPROP_BACK,        // Object in the background [bool]
   OBJPROP_ZORDER,      // Priority for mouse click events (Z-order) [long]
   OBJPROP_FILL,        // Fill the object with color (rectangle, triangle, ellipse, channels) [bool]
   OBJPROP_HIDDEN,      // Hide the object in the list of objects [bool]
   OBJPROP_SELECTED,    // Object is selected [bool]
   OBJPROP_READONLY,    // Text of OBJ_EDIT cannot be edited [bool]
   OBJPROP_TYPE,        // Object type (read-only) [ENUM_OBJECT]
   OBJPROP_TIME,        // Time coordinate; modifier is the anchor point [datetime]
   OBJPROP_SELECTABLE,  // Object can be selected [bool]
   OBJPROP_CREATETIME,  // Object creation time (read-only) [datetime]
   OBJPROP_LEVELS,      // Number of levels [int]
   OBJPROP_LEVELCOLOR,  // Level line color; modifier is the level [color]
   OBJPROP_LEVELSTYLE,  // Level line style; modifier is the level [ENUM_LINE_STYLE]
   OBJPROP_LEVELWIDTH,  // Level line width; modifier is the level [int]
   OBJPROP_ALIGN,       // Horizontal text alignment in OBJ_EDIT [ENUM_ALIGN_MODE]
   OBJPROP_FONTSIZE,    // Font size [int]
   OBJPROP_RAY_LEFT,    // Ray continues to the left [bool]
   OBJPROP_RAY_RIGHT,   // Ray continues to the right [bool]
   OBJPROP_RAY,         // Vertical line goes through all chart windows [bool]
   OBJPROP_ELLIPSE,     // Full ellipse for Fibonacci Arcs (OBJ_FIBOARC) [bool]
   OBJPROP_ARROWCODE,   // Wingdings character code for OBJ_ARROW [uchar]
   OBJPROP_TIMEFRAMES,  // Visibility on timeframes, ENUM_OBJ_PERIODS flags [int]
   OBJPROP_ANCHOR,      // Anchor point [ENUM_ARROW_ANCHOR or ENUM_ANCHOR_POINT]
   OBJPROP_XDISTANCE,   // X distance from the anchor corner, pixels [int]
   OBJPROP_YDISTANCE,   // Y distance from the anchor corner, pixels [int]
   OBJPROP_DIRECTION,   // Trend of Gann objects [ENUM_GANN_DIRECTION]
   OBJPROP_DEGREE,      // Elliott wave degree [ENUM_ELLIOT_WAVE_DEGREE]
   OBJPROP_DRAWLINES,   // Show lines of Elliott wave marking [bool]
   OBJPROP_STATE,       // Button state: pressed or released [bool]
   OBJPROP_CHART_ID,    // Chart ID of an OBJ_CHART object (read-only) [long]
   OBJPROP_XSIZE,       // Object width, pixels [int]
   OBJPROP_YSIZE,       // Object height, pixels [int]
   OBJPROP_XOFFSET,     // X of the visible image part (cropping), pixels [int]
   OBJPROP_YOFFSET,     // Y of the visible image part (cropping), pixels [int]
   OBJPROP_PERIOD,      // Timeframe of an OBJ_CHART object [ENUM_TIMEFRAMES]
   OBJPROP_DATE_SCALE,  // Show the time scale of an OBJ_CHART object [bool]
   OBJPROP_PRICE_SCALE, // Show the price scale of an OBJ_CHART object [bool]
   OBJPROP_CHART_SCALE, // Scale of an OBJ_CHART object (0-5) [int]
   OBJPROP_BGCOLOR,     // Background color of OBJ_EDIT, OBJ_BUTTON, OBJ_RECTANGLE_LABEL [color]
   OBJPROP_CORNER,      // Chart corner for anchoring [ENUM_BASE_CORNER]
   OBJPROP_BORDER_TYPE, // Border type of OBJ_RECTANGLE_LABEL [ENUM_BORDER_TYPE]
   OBJPROP_BORDER_COLOR // Border color of OBJ_EDIT and OBJ_BUTTON [color]
  };

//--- Double object properties (ObjectSetDouble/ObjectGetDouble)
enum ENUM_OBJECT_PROPERTY_DOUBLE
  {
   OBJPROP_PRICE,      // Price coordinate; modifier is the anchor point
   OBJPROP_LEVELVALUE, // Level value; modifier is the level
   OBJPROP_SCALE,      // Scale (Gann objects, Fibonacci Arcs)
   OBJPROP_ANGLE,      // Angle in degrees (text rotation, trend by angle)
   OBJPROP_DEVIATION   // Deviation of the standard deviation channel
  };

//--- String object properties (ObjectSetString/ObjectGetString)
enum ENUM_OBJECT_PROPERTY_STRING
  {
   OBJPROP_NAME,      // Object name
   OBJPROP_TEXT,      // Object description (text in the object)
   OBJPROP_TOOLTIP,   // Tooltip text
   OBJPROP_LEVELTEXT, // Level description; modifier is the level
   OBJPROP_FONT,      // Font name
   OBJPROP_BMPFILE,   // BMP file or resource name; modifier 0 = ON state, 1 = OFF state
   OBJPROP_SYMBOL     // Symbol of an OBJ_CHART object
  };

//--- Chart corners for screen-coordinate objects (OBJPROP_CORNER)
enum ENUM_BASE_CORNER
  {
   CORNER_LEFT_UPPER,  // Upper left corner of the window
   CORNER_LEFT_LOWER,  // Lower left corner of the window
   CORNER_RIGHT_LOWER, // Lower right corner of the window
   CORNER_RIGHT_UPPER  // Upper right corner of the window
  };

//--- Anchor points of text and image objects (OBJPROP_ANCHOR)
enum ENUM_ANCHOR_POINT
  {
   ANCHOR_LEFT_UPPER,  // In the upper left corner
   ANCHOR_LEFT,        // Left center
   ANCHOR_LEFT_LOWER,  // In the lower left corner
   ANCHOR_LOWER,       // Bottom center
   ANCHOR_RIGHT_LOWER, // In the lower right corner
   ANCHOR_RIGHT,       // Right center
   ANCHOR_RIGHT_UPPER, // In the upper right corner
   ANCHOR_UPPER,       // Top center
   ANCHOR_CENTER       // Strictly in the center of the object
  };

//--- Anchor points of arrow objects (OBJPROP_ANCHOR)
enum ENUM_ARROW_ANCHOR
  {
   ANCHOR_TOP,   // Top center
   ANCHOR_BOTTOM // Bottom center
  };

//--- Frame types (OBJPROP_BORDER_TYPE)
enum ENUM_BORDER_TYPE
  {
   BORDER_FLAT,   // Flat
   BORDER_RAISED, // Convex
   BORDER_SUNKEN  // Concave
  };

//--- Text alignment (OBJPROP_ALIGN, ChartScreenShot)
enum ENUM_ALIGN_MODE
  {
   ALIGN_LEFT,   // Left alignment
   ALIGN_CENTER, // Center alignment
   ALIGN_RIGHT   // Right alignment
  };

//--- Gann object trends (OBJPROP_DIRECTION)
enum ENUM_GANN_DIRECTION
  {
   GANN_UP_TREND,  // Ascending lines
   GANN_DOWN_TREND // Descending lines
  };

//--- Elliott wave degrees (OBJPROP_DEGREE)
enum ENUM_ELLIOT_WAVE_DEGREE
  {
   ELLIOTT_GRAND_SUPERCYCLE, // Grand Supercycle
   ELLIOTT_SUPERCYCLE,       // Supercycle
   ELLIOTT_CYCLE,            // Cycle
   ELLIOTT_PRIMARY,          // Primary cycle
   ELLIOTT_INTERMEDIATE,     // Intermediate link
   ELLIOTT_MINOR,            // Minor cycle
   ELLIOTT_MINUTE,           // Minute
   ELLIOTT_MINUETTE,         // Minuette
   ELLIOTT_SUBMINUETTE       // Subminuette
  };

//+------------------------------------------------------------------+
//| 6.1-6.2 Symbols and Depth of Market                              |
//+------------------------------------------------------------------+
//--- Integer symbol properties (SymbolInfoInteger)
enum ENUM_SYMBOL_INFO_INTEGER
  {
   SYMBOL_SUBSCRIPTION_DELAY,    // Symbol data arrives with a delay (Market Watch symbols only) [bool] (doc)
   SYMBOL_SECTOR,                // Economic sector [ENUM_SYMBOL_SECTOR]
   SYMBOL_INDUSTRY,              // Industry or economy branch [ENUM_SYMBOL_INDUSTRY]
   SYMBOL_CUSTOM,                // Custom (synthetic) symbol [bool]
   SYMBOL_BACKGROUND_COLOR,      // Background color in Market Watch [color]
   SYMBOL_CHART_MODE,            // Price type for building bars, Bid or Last [ENUM_SYMBOL_CHART_MODE]
   SYMBOL_EXIST,                 // Symbol with this name exists [bool]
   SYMBOL_SELECT,                // Symbol is selected in Market Watch [bool]
   SYMBOL_VISIBLE,               // Symbol is visible in Market Watch [bool]
   SYMBOL_SESSION_DEALS,         // Number of deals in the current session [long] (doc)
   SYMBOL_SESSION_BUY_ORDERS,    // Current number of Buy orders [long] (doc)
   SYMBOL_SESSION_SELL_ORDERS,   // Current number of Sell orders [long] (doc)
   SYMBOL_VOLUME,                // Volume of the last deal [long]
   SYMBOL_VOLUMEHIGH,            // Maximum volume of the day [long]
   SYMBOL_VOLUMELOW,             // Minimum volume of the day [long]
   SYMBOL_TIME,                  // Time of the last quote [datetime]
   SYMBOL_TIME_MSC,              // Time of the last quote, ms since 1970.01.01 [long]
   SYMBOL_DIGITS,                // Digits after the decimal point [int]
   SYMBOL_SPREAD_FLOAT,          // Floating spread [bool]
   SYMBOL_SPREAD,                // Spread in points [int]
   SYMBOL_TICKS_BOOKDEPTH,       // Maximum number of requests shown in Depth of Market [int]
   SYMBOL_TRADE_CALC_MODE,       // Margin and profit calculation mode [ENUM_SYMBOL_CALC_MODE]
   SYMBOL_TRADE_MODE,            // Trading permissions [ENUM_SYMBOL_TRADE_MODE]
   SYMBOL_START_TIME,            // Trading start date (futures) [datetime]
   SYMBOL_EXPIRATION_TIME,       // Trading end date (futures) [datetime]
   SYMBOL_TRADE_STOPS_LEVEL,     // Minimum distance from the price for stop orders, points [int]
   SYMBOL_TRADE_FREEZE_LEVEL,    // Distance at which trade operations are frozen, points [int]
   SYMBOL_TRADE_EXEMODE,         // Deal execution mode [ENUM_SYMBOL_TRADE_EXECUTION]
   SYMBOL_SWAP_MODE,             // Swap calculation model [ENUM_SYMBOL_SWAP_MODE]
   SYMBOL_SWAP_ROLLOVER3DAYS,    // Day of the triple swap [ENUM_DAY_OF_WEEK]
   SYMBOL_MARGIN_HEDGED_USE_LEG, // Hedged margin is calculated by the larger leg [bool]
   SYMBOL_EXPIRATION_MODE,       // Allowed expiration modes, ENUM_SYMBOL_EXPIRATION_FLAGS [int]
   SYMBOL_FILLING_MODE,          // Allowed filling modes, ENUM_SYMBOL_FILLING_FLAGS [int]
   SYMBOL_ORDER_MODE,            // Allowed order types, ENUM_SYMBOL_ORDER_FLAGS [int]
   SYMBOL_ORDER_GTC_MODE,        // Validity of SL/TP for GTC expiration [ENUM_SYMBOL_ORDER_GTC_MODE]
   SYMBOL_OPTION_MODE,           // Option type [ENUM_SYMBOL_OPTION_MODE]
   SYMBOL_OPTION_RIGHT           // Option right, Call or Put [ENUM_SYMBOL_OPTION_RIGHT]
  };

//--- Double symbol properties (SymbolInfoDouble)
enum ENUM_SYMBOL_INFO_DOUBLE
  {
   SYMBOL_BID,                        // Bid, the best sell offer
   SYMBOL_BIDHIGH,                    // Maximum Bid of the day
   SYMBOL_BIDLOW,                     // Minimum Bid of the day
   SYMBOL_ASK,                        // Ask, the best buy offer
   SYMBOL_ASKHIGH,                    // Maximum Ask of the day
   SYMBOL_ASKLOW,                     // Minimum Ask of the day
   SYMBOL_LAST,                       // Price of the last deal
   SYMBOL_LASTHIGH,                   // Maximum Last of the day (doc)
   SYMBOL_LASTLOW,                    // Minimum Last of the day (doc)
   SYMBOL_VOLUME_REAL,                // Volume of the last deal, increased accuracy
   SYMBOL_VOLUMEHIGH_REAL,            // Maximum volume of the day, increased accuracy
   SYMBOL_VOLUMELOW_REAL,             // Minimum volume of the day, increased accuracy
   SYMBOL_OPTION_STRIKE,              // Option strike price
   SYMBOL_POINT,                      // Point value in the quote currency
   SYMBOL_TRADE_TICK_VALUE,           // Tick value (equals SYMBOL_TRADE_TICK_VALUE_PROFIT)
   SYMBOL_TRADE_TICK_VALUE_PROFIT,    // Tick value for a profitable position
   SYMBOL_TRADE_TICK_VALUE_LOSS,      // Tick value for a losing position
   SYMBOL_TRADE_TICK_SIZE,            // Minimum price change
   SYMBOL_TRADE_CONTRACT_SIZE,        // Contract size (1 lot)
   SYMBOL_TRADE_ACCRUED_INTEREST,     // Accrued coupon interest of a bond
   SYMBOL_TRADE_FACE_VALUE,           // Face value of a bond
   SYMBOL_TRADE_LIQUIDITY_RATE,       // Liquidity rate: share of the asset usable as margin
   SYMBOL_VOLUME_MIN,                 // Minimum deal volume, lots
   SYMBOL_VOLUME_MAX,                 // Maximum deal volume, lots
   SYMBOL_VOLUME_STEP,                // Volume change step, lots
   SYMBOL_VOLUME_LIMIT,               // Maximum total volume of a position and orders in one direction
   SYMBOL_SWAP_LONG,                  // Swap for a long position
   SYMBOL_SWAP_SHORT,                 // Swap for a short position
   SYMBOL_SWAP_SUNDAY,                // Swap ratio for positions rolled over from Sunday (doc)
   SYMBOL_SWAP_MONDAY,                // Swap ratio for positions rolled over from Monday (doc)
   SYMBOL_SWAP_TUESDAY,               // Swap ratio for positions rolled over from Tuesday (doc)
   SYMBOL_SWAP_WEDNESDAY,             // Swap ratio for positions rolled over from Wednesday (doc)
   SYMBOL_SWAP_THURSDAY,              // Swap ratio for positions rolled over from Thursday (doc)
   SYMBOL_SWAP_FRIDAY,                // Swap ratio for positions rolled over from Friday (doc)
   SYMBOL_SWAP_SATURDAY,              // Swap ratio for positions rolled over from Saturday (doc)
   SYMBOL_MARGIN_INITIAL,             // Initial margin for one lot, margin currency
   SYMBOL_MARGIN_MAINTENANCE,         // Maintenance margin for one lot, margin currency
   SYMBOL_SESSION_VOLUME,             // Total volume of deals in the current session (doc)
   SYMBOL_SESSION_TURNOVER,           // Total turnover of the current session (doc)
   SYMBOL_SESSION_INTEREST,           // Total open interest
   SYMBOL_SESSION_BUY_ORDERS_VOLUME,  // Current volume of Buy orders
   SYMBOL_SESSION_SELL_ORDERS_VOLUME, // Current volume of Sell orders
   SYMBOL_SESSION_OPEN,               // Open price of the current session (doc)
   SYMBOL_SESSION_CLOSE,              // Close price of the current session (doc)
   SYMBOL_SESSION_AW,                 // Weighted average price of the current session (doc)
   SYMBOL_SESSION_PRICE_SETTLEMENT,   // Settlement price of the current session
   SYMBOL_SESSION_PRICE_LIMIT_MIN,    // Minimum allowed price of the current session (doc)
   SYMBOL_SESSION_PRICE_LIMIT_MAX,    // Maximum allowed price of the current session (doc)
   SYMBOL_MARGIN_HEDGED,              // Contract size or margin per lot of hedged positions
   SYMBOL_PRICE_CHANGE,               // Price change since the end of the previous day, %
   SYMBOL_PRICE_VOLATILITY,           // Price volatility, %
   SYMBOL_PRICE_THEORETICAL,          // Theoretical option price (doc)
   SYMBOL_PRICE_DELTA,                // Option delta: price change per 1 point of the underlying (doc)
   SYMBOL_PRICE_THETA,                // Option theta: daily price loss from time decay (doc)
   SYMBOL_PRICE_GAMMA,                // Option gamma: rate of change of delta (doc)
   SYMBOL_PRICE_VEGA,                 // Option vega: price change per 1% of volatility (doc)
   SYMBOL_PRICE_RHO,                  // Option rho: sensitivity to a 1% interest rate change (doc)
   SYMBOL_PRICE_OMEGA,                // Option omega (elasticity) (doc)
   SYMBOL_PRICE_SENSITIVITY           // Option sensitivity: underlying move for a 1 point option move (doc)
  };

//--- String symbol properties (SymbolInfoString)
enum ENUM_SYMBOL_INFO_STRING
  {
   SYMBOL_BASIS,           // Underlying asset of a derivative
   SYMBOL_CATEGORY,        // Sector or category of the symbol
   SYMBOL_COUNTRY,         // Country of the symbol
   SYMBOL_SECTOR_NAME,     // Economic sector of the symbol
   SYMBOL_INDUSTRY_NAME,   // Industry of the symbol
   SYMBOL_CURRENCY_BASE,   // Base currency
   SYMBOL_CURRENCY_PROFIT, // Profit currency
   SYMBOL_CURRENCY_MARGIN, // Margin currency
   SYMBOL_BANK,            // Source of the current quote
   SYMBOL_DESCRIPTION,     // Symbol description
   SYMBOL_EXCHANGE,        // Exchange where the symbol is traded
   SYMBOL_FORMULA,         // Price formula of a custom symbol
   SYMBOL_ISIN,            // ISIN code (International Securities Identification Number)
   SYMBOL_PAGE,            // Web page with symbol information
   SYMBOL_PATH             // Path in the symbol tree
  };

//--- Price types for building bars (SYMBOL_CHART_MODE)
enum ENUM_SYMBOL_CHART_MODE
  {
   SYMBOL_CHART_MODE_BID, // Bars are built at Bid prices
   SYMBOL_CHART_MODE_LAST // Bars are built at Last prices
  };

//--- Symbol trading permissions (SYMBOL_TRADE_MODE)
enum ENUM_SYMBOL_TRADE_MODE
  {
   SYMBOL_TRADE_MODE_DISABLED  = 0, // Trading is disabled for the symbol
   SYMBOL_TRADE_MODE_LONGONLY  = 1, // Only buy trades are allowed
   SYMBOL_TRADE_MODE_SHORTONLY = 2, // Only sell trades are allowed
   SYMBOL_TRADE_MODE_CLOSEONLY = 3, // Only closing operations are allowed
   SYMBOL_TRADE_MODE_FULL      = 4  // No restrictions on trading operations
  };

//--- Price execution modes (SYMBOL_TRADE_EXEMODE)
enum ENUM_SYMBOL_TRADE_EXECUTION
  {
   SYMBOL_TRADE_EXECUTION_REQUEST, // Trade at the requested price
   SYMBOL_TRADE_EXECUTION_INSTANT, // Instant execution (trading at streamed prices)
   SYMBOL_TRADE_EXECUTION_MARKET,  // Market execution
   SYMBOL_TRADE_EXECUTION_EXCHANGE // Exchange execution
  };

//--- Margin and profit calculation modes (SYMBOL_TRADE_CALC_MODE)
enum ENUM_SYMBOL_CALC_MODE
  {
   SYMBOL_CALC_MODE_FOREX,              // Forex: Lots * ContractSize * MarginRate / Leverage
   SYMBOL_CALC_MODE_FOREX_NO_LEVERAGE,  // Forex without leverage: Lots * ContractSize * MarginRate
   SYMBOL_CALC_MODE_FUTURES,            // Futures: Lots * InitialMargin * MarginRate
   SYMBOL_CALC_MODE_CFD,                // CFD: Lots * ContractSize * MarketPrice * MarginRate
   SYMBOL_CALC_MODE_CFDINDEX,           // CFDs on indices: Lots * ContractSize * MarketPrice * TickPrice / TickSize * MarginRate
   SYMBOL_CALC_MODE_CFDLEVERAGE,        // CFD with leverage: Lots * ContractSize * MarketPrice * MarginRate / Leverage
   SYMBOL_CALC_MODE_EXCH_STOCKS,        // Securities on the stock exchange: Lots * ContractSize * LastPrice * MarginRate
   SYMBOL_CALC_MODE_EXCH_FUTURES,       // Exchange futures: Lots * InitialMargin (or MaintenanceMargin) * MarginRate
   SYMBOL_CALC_MODE_EXCH_FUTURES_FORTS, // FORTS futures: Lots * InitialMargin (or MaintenanceMargin) * MarginRate
   SYMBOL_CALC_MODE_EXCH_BONDS,         // Bonds on the stock exchange: Lots * ContractSize * FaceValue * OpenPrice / 100
   SYMBOL_CALC_MODE_EXCH_STOCKS_MOEX,   // Securities on MOEX: Lots * ContractSize * LastPrice * MarginRate
   SYMBOL_CALC_MODE_EXCH_BONDS_MOEX,    // Bonds on MOEX: Lots * ContractSize * FaceValue * OpenPrice / 100
   SYMBOL_CALC_MODE_SERV_COLLATERAL     // Non-tradable asset (margin not applicable)
  };

//--- Validity of GTC orders (SYMBOL_ORDER_GTC_MODE)
enum ENUM_SYMBOL_ORDER_GTC_MODE
  {
   SYMBOL_ORDERS_GTC,                  // Orders and Stop Loss/Take Profit are valid until canceled
   SYMBOL_ORDERS_DAILY,                // Orders are valid within one trading day
   SYMBOL_ORDERS_DAILY_EXCLUDING_STOPS // Pending orders are deleted at day end, SL/TP are kept
  };

//--- Swap calculation models (SYMBOL_SWAP_MODE)
enum ENUM_SYMBOL_SWAP_MODE
  {
   SYMBOL_SWAP_MODE_DISABLED,         // No swaps
   SYMBOL_SWAP_MODE_POINTS,           // Points
   SYMBOL_SWAP_MODE_CURRENCY_SYMBOL,  // The base currency of the symbol
   SYMBOL_SWAP_MODE_CURRENCY_MARGIN,  // Symbol margin currency
   SYMBOL_SWAP_MODE_CURRENCY_DEPOSIT, // Deposit currency
   SYMBOL_SWAP_MODE_CURRENCY_PROFIT,  // Swaps in money, in the profit currency (doc)
   SYMBOL_SWAP_MODE_INTEREST_CURRENT, // Annual percent of the price at swap calculation time
   SYMBOL_SWAP_MODE_INTEREST_OPEN,    // Annual percentage of the symbol position opening price
   SYMBOL_SWAP_MODE_REOPEN_CURRENT,   // Points, with reopening the position at the close price
   SYMBOL_SWAP_MODE_REOPEN_BID        // Points, with reopening the position at the Bid of the new day
  };

//--- Option types (members per MQL5 documentation; not listed in the book)
enum ENUM_SYMBOL_OPTION_MODE
  {
   SYMBOL_OPTION_MODE_EUROPEAN, // European option: exercised only on the expiration date
   SYMBOL_OPTION_MODE_AMERICAN  // American option: exercised on any trading day before expiration
  };

//--- Option rights (members per MQL5 documentation; not listed in the book)
enum ENUM_SYMBOL_OPTION_RIGHT
  {
   SYMBOL_OPTION_RIGHT_CALL, // Call option: right to buy
   SYMBOL_OPTION_RIGHT_PUT   // Put option: right to sell
  };

//--- Economic sectors (SYMBOL_SECTOR); members per MQL5 documentation
enum ENUM_SYMBOL_SECTOR
  {
   SECTOR_UNDEFINED,              // Undefined
   SECTOR_BASIC_MATERIALS,        // Basic materials
   SECTOR_COMMUNICATION_SERVICES, // Communication services
   SECTOR_CONSUMER_CYCLICAL,      // Consumer cyclical
   SECTOR_CONSUMER_DEFENSIVE,     // Consumer defensive
   SECTOR_CURRENCY,               // Currencies
   SECTOR_CURRENCY_CRYPTO,        // Cryptocurrencies
   SECTOR_ENERGY,                 // Energy
   SECTOR_FINANCIAL,              // Finance
   SECTOR_HEALTHCARE,             // Healthcare
   SECTOR_INDUSTRIALS,            // Industrials
   SECTOR_REAL_ESTATE,            // Real estate
   SECTOR_TECHNOLOGY,             // Technology
   SECTOR_UTILITIES               // Utilities
  };

//--- Industries (SYMBOL_INDUSTRY); members per MQL5 documentation
enum ENUM_SYMBOL_INDUSTRY
  {
   INDUSTRY_UNDEFINED,                    // Undefined
   INDUSTRY_AGRICULTURAL_INPUTS,          // Agricultural inputs
   INDUSTRY_ALUMINIUM,                    // Aluminium
   INDUSTRY_BUILDING_MATERIALS,           // Building materials
   INDUSTRY_CHEMICALS,                    // Chemicals
   INDUSTRY_COKING_COAL,                  // Coking coal
   INDUSTRY_COPPER,                       // Copper
   INDUSTRY_GOLD,                         // Gold
   INDUSTRY_LUMBER_WOOD,                  // Lumber and wood production
   INDUSTRY_INDUSTRIAL_METALS,            // Other industrial metals and mining
   INDUSTRY_PRECIOUS_METALS,              // Other precious metals and mining
   INDUSTRY_PAPER,                        // Paper and paper products
   INDUSTRY_SILVER,                       // Silver
   INDUSTRY_SPECIALTY_CHEMICALS,          // Specialty chemicals
   INDUSTRY_STEEL,                        // Steel
   INDUSTRY_ADVERTISING,                  // Advertising agencies
   INDUSTRY_BROADCASTING,                 // Broadcasting
   INDUSTRY_GAMING_MULTIMEDIA,            // Electronic gaming and multimedia
   INDUSTRY_ENTERTAINMENT,                // Entertainment
   INDUSTRY_INTERNET_CONTENT,             // Internet content and information
   INDUSTRY_PUBLISHING,                   // Publishing
   INDUSTRY_TELECOM,                      // Telecom services
   INDUSTRY_APPAREL_MANUFACTURING,        // Apparel manufacturing
   INDUSTRY_APPAREL_RETAIL,               // Apparel retail
   INDUSTRY_AUTO_MANUFACTURERS,           // Auto manufacturers
   INDUSTRY_AUTO_PARTS,                   // Auto parts
   INDUSTRY_AUTO_DEALERSHIP,              // Auto and truck dealerships
   INDUSTRY_DEPARTMENT_STORES,            // Department stores
   INDUSTRY_FOOTWEAR_ACCESSORIES,         // Footwear and accessories
   INDUSTRY_FURNISHINGS,                  // Furnishings, fixtures and appliances
   INDUSTRY_GAMBLING,                     // Gambling
   INDUSTRY_HOME_IMPROV_RETAIL,           // Home improvement retail
   INDUSTRY_INTERNET_RETAIL,              // Internet retail
   INDUSTRY_LEISURE,                      // Leisure
   INDUSTRY_LODGING,                      // Lodging
   INDUSTRY_LUXURY_GOODS,                 // Luxury goods
   INDUSTRY_PACKAGING_CONTAINERS,         // Packaging and containers
   INDUSTRY_PERSONAL_SERVICES,            // Personal services
   INDUSTRY_RECREATIONAL_VEHICLES,        // Recreational vehicles
   INDUSTRY_RESIDENT_CONSTRUCTION,        // Residential construction
   INDUSTRY_RESORTS_CASINOS,              // Resorts and casinos
   INDUSTRY_RESTAURANTS,                  // Restaurants
   INDUSTRY_SPECIALTY_RETAIL,             // Specialty retail
   INDUSTRY_TEXTILE_MANUFACTURING,        // Textile manufacturing
   INDUSTRY_TRAVEL_SERVICES,              // Travel services
   INDUSTRY_BEVERAGES_BREWERS,            // Beverages: brewers
   INDUSTRY_BEVERAGES_NON_ALCO,           // Beverages: non-alcoholic
   INDUSTRY_BEVERAGES_WINERIES,           // Beverages: wineries and distilleries
   INDUSTRY_CONFECTIONERS,                // Confectioners
   INDUSTRY_DISCOUNT_STORES,              // Discount stores
   INDUSTRY_EDUCATION_TRAINIG,            // Education and training services
   INDUSTRY_FARM_PRODUCTS,                // Farm products
   INDUSTRY_FOOD_DISTRIBUTION,            // Food distribution
   INDUSTRY_GROCERY_STORES,               // Grocery stores
   INDUSTRY_HOUSEHOLD_PRODUCTS,           // Household and personal products
   INDUSTRY_PACKAGED_FOODS,               // Packaged foods
   INDUSTRY_TOBACCO,                      // Tobacco
   INDUSTRY_OIL_GAS_DRILLING,             // Oil and gas drilling
   INDUSTRY_OIL_GAS_EP,                   // Oil and gas extraction and processing
   INDUSTRY_OIL_GAS_EQUIPMENT,            // Oil and gas equipment and services
   INDUSTRY_OIL_GAS_INTEGRATED,           // Oil and gas integrated
   INDUSTRY_OIL_GAS_MIDSTREAM,            // Oil and gas midstream
   INDUSTRY_OIL_GAS_REFINING,             // Oil and gas refining and marketing
   INDUSTRY_THERMAL_COAL,                 // Thermal coal
   INDUSTRY_URANIUM,                      // Uranium
   INDUSTRY_EXCHANGE_TRADED_FUND,         // Exchange traded fund
   INDUSTRY_ASSETS_MANAGEMENT,            // Asset management
   INDUSTRY_BANKS_DIVERSIFIED,            // Banks: diversified
   INDUSTRY_BANKS_REGIONAL,               // Banks: regional
   INDUSTRY_CAPITAL_MARKETS,              // Capital markets
   INDUSTRY_CLOSE_END_FUND_DEBT,          // Closed-end fund: debt
   INDUSTRY_CLOSE_END_FUND_EQUITY,        // Closed-end fund: equity
   INDUSTRY_CLOSE_END_FUND_FOREIGN,       // Closed-end fund: foreign
   INDUSTRY_CREDIT_SERVICES,              // Credit services
   INDUSTRY_FINANCIAL_CONGLOMERATE,       // Financial conglomerates
   INDUSTRY_FINANCIAL_DATA_EXCHANGE,      // Financial data and stock exchanges
   INDUSTRY_INSURANCE_BROKERS,            // Insurance brokers
   INDUSTRY_INSURANCE_DIVERSIFIED,        // Insurance: diversified
   INDUSTRY_INSURANCE_LIFE,               // Insurance: life
   INDUSTRY_INSURANCE_PROPERTY,           // Insurance: property and casualty
   INDUSTRY_INSURANCE_REINSURANCE,        // Insurance: reinsurance
   INDUSTRY_INSURANCE_SPECIALTY,          // Insurance: specialty
   INDUSTRY_MORTGAGE_FINANCE,             // Mortgage finance
   INDUSTRY_SHELL_COMPANIES,              // Shell companies
   INDUSTRY_BIOTECHNOLOGY,                // Biotechnology
   INDUSTRY_DIAGNOSTICS_RESEARCH,         // Diagnostics and research
   INDUSTRY_DRUGS_MANUFACTURERS,          // Drug manufacturers: general
   INDUSTRY_DRUGS_MANUFACTURERS_SPEC,     // Drug manufacturers: specialty and generic
   INDUSTRY_HEALTHCARE_PLANS,             // Healthcare plans
   INDUSTRY_HEALTH_INFORMATION,           // Health information services
   INDUSTRY_MEDICAL_FACILITIES,           // Medical care facilities
   INDUSTRY_MEDICAL_DEVICES,              // Medical devices
   INDUSTRY_MEDICAL_DISTRIBUTION,         // Medical distribution
   INDUSTRY_MEDICAL_INSTRUMENTS,          // Medical instruments and supplies
   INDUSTRY_PHARM_RETAILERS,              // Pharmaceutical retailers
   INDUSTRY_AEROSPACE_DEFENSE,            // Aerospace and defense
   INDUSTRY_AIRLINES,                     // Airlines
   INDUSTRY_AIRPORTS_SERVICES,            // Airports and air services
   INDUSTRY_BUILDING_PRODUCTS,            // Building products and equipment
   INDUSTRY_BUSINESS_EQUIPMENT,           // Business equipment and supplies
   INDUSTRY_CONGLOMERATES,                // Conglomerates
   INDUSTRY_CONSULTING_SERVICES,          // Consulting services
   INDUSTRY_ELECTRICAL_EQUIPMENT,         // Electrical equipment and parts
   INDUSTRY_ENGINEERING_CONSTRUCTION,     // Engineering and construction
   INDUSTRY_FARM_HEAVY_MACHINERY,         // Farm and heavy construction machinery
   INDUSTRY_INDUSTRIAL_DISTRIBUTION,      // Industrial distribution
   INDUSTRY_INFRASTRUCTURE_OPERATIONS,    // Infrastructure operations
   INDUSTRY_FREIGHT_LOGISTICS,            // Integrated freight and logistics
   INDUSTRY_MARINE_SHIPPING,              // Marine shipping
   INDUSTRY_METAL_FABRICATION,            // Metal fabrication
   INDUSTRY_POLLUTION_CONTROL,            // Pollution and treatment controls
   INDUSTRY_RAILROADS,                    // Railroads
   INDUSTRY_RENTAL_LEASING,               // Rental and leasing services
   INDUSTRY_SECURITY_PROTECTION,          // Security and protection services
   INDUSTRY_SPEALITY_BUSINESS_SERVICES,   // Specialty business services
   INDUSTRY_SPEALITY_MACHINERY,           // Specialty industrial machinery
   INDUSTRY_STUFFING_EMPLOYMENT,          // Staffing and employment services
   INDUSTRY_TOOLS_ACCESSORIES,            // Tools and accessories
   INDUSTRY_TRUCKING,                     // Trucking
   INDUSTRY_WASTE_MANAGEMENT,             // Waste management
   INDUSTRY_REAL_ESTATE_DEVELOPMENT,      // Real estate: development
   INDUSTRY_REAL_ESTATE_DIVERSIFIED,      // Real estate: diversified
   INDUSTRY_REAL_ESTATE_SERVICES,         // Real estate services
   INDUSTRY_REIT_DIVERSIFIED,             // REIT: diversified
   INDUSTRY_REIT_HEALTCARE,               // REIT: healthcare facilities
   INDUSTRY_REIT_HOTEL_MOTEL,             // REIT: hotel and motel
   INDUSTRY_REIT_INDUSTRIAL,              // REIT: industrial
   INDUSTRY_REIT_MORTAGE,                 // REIT: mortgage
   INDUSTRY_REIT_OFFICE,                  // REIT: office
   INDUSTRY_REIT_RESIDENTAL,              // REIT: residential
   INDUSTRY_REIT_RETAIL,                  // REIT: retail
   INDUSTRY_REIT_SPECIALITY,              // REIT: specialty
   INDUSTRY_COMMUNICATION_EQUIPMENT,      // Communication equipment
   INDUSTRY_COMPUTER_HARDWARE,            // Computer hardware
   INDUSTRY_CONSUMER_ELECTRONICS,         // Consumer electronics
   INDUSTRY_ELECTRONIC_COMPONENTS,        // Electronic components
   INDUSTRY_ELECTRONIC_DISTRIBUTION,      // Electronics and computer distribution
   INDUSTRY_IT_SERVICES,                  // Information technology services
   INDUSTRY_SCIENTIFIC_INSTRUMENTS,       // Scientific and technical instruments
   INDUSTRY_SEMICONDUCTOR_EQUIPMENT,      // Semiconductor equipment and materials
   INDUSTRY_SEMICONDUCTORS,               // Semiconductors
   INDUSTRY_SOFTWARE_APPLICATION,         // Software: application
   INDUSTRY_SOFTWARE_INFRASTRUCTURE,      // Software: infrastructure
   INDUSTRY_SOLAR,                        // Solar
   INDUSTRY_UTILITIES_DIVERSIFIED,        // Utilities: diversified
   INDUSTRY_UTILITIES_POWERPRODUCERS,     // Utilities: independent power producers
   INDUSTRY_UTILITIES_RENEWABLE,          // Utilities: renewable
   INDUSTRY_UTILITIES_REGULATED_ELECTRIC, // Utilities: regulated electric
   INDUSTRY_UTILITIES_REGULATED_GAS,      // Utilities: regulated gas
   INDUSTRY_UTILITIES_REGULATED_WATER,    // Utilities: regulated water
   INDUSTRY_UTILITIES_FIRST,              // First utilities type (= INDUSTRY_UTILITIES_DIVERSIFIED)
   INDUSTRY_UTILITIES_LAST                // Last utilities type (= INDUSTRY_UTILITIES_REGULATED_WATER)
  };

//--- Depth of Market record types (MqlBookInfo.type)
enum ENUM_BOOK_TYPE
  {
   BOOK_TYPE_SELL,        // Request to sell
   BOOK_TYPE_BUY,         // Request to buy
   BOOK_TYPE_SELL_MARKET, // Request to sell at market price
   BOOK_TYPE_BUY_MARKET   // Request to buy at market price
  };

//+------------------------------------------------------------------+
//| 6.3 Trading account                                              |
//+------------------------------------------------------------------+
//--- Integer account properties (AccountInfoInteger)
enum ENUM_ACCOUNT_INFO_INTEGER
  {
   ACCOUNT_LOGIN,           // Account number (long)
   ACCOUNT_CURRENCY_DIGITS, // Decimal places of the account currency
   ACCOUNT_TRADE_ALLOWED,   // Permission to trade on a current account
   ACCOUNT_TRADE_EXPERT,    // Algorithmic trading is allowed
   ACCOUNT_LIMIT_ORDERS,    // Maximum number of active pending orders
   ACCOUNT_FIFO_CLOSE,      // Positions can be closed only by the FIFO rule
   ACCOUNT_LEVERAGE,        // The leverage amount
   ACCOUNT_MARGIN_SO_MODE,  // Stop Out level mode [ENUM_ACCOUNT_STOPOUT_MODE]
   ACCOUNT_TRADE_MODE,      // Account type: real, demo or contest [ENUM_ACCOUNT_TRADE_MODE]
   ACCOUNT_MARGIN_MODE      // Margin calculation mode [ENUM_ACCOUNT_MARGIN_MODE]
  };

//--- Double account properties (AccountInfoDouble)
enum ENUM_ACCOUNT_INFO_DOUBLE
  {
   ACCOUNT_MARGIN,             // Reserved margin in the deposit currency
   ACCOUNT_MARGIN_FREE,        // Free margin available for opening positions
   ACCOUNT_MARGIN_LEVEL,       // Margin level, percent (equity / margin * 100)
   ACCOUNT_MARGIN_SO_CALL,     // Margin level of Margin Call
   ACCOUNT_MARGIN_SO_SO,       // Margin level of Stop Out (forced closing)
   ACCOUNT_MARGIN_INITIAL,     // Margin reserved for all pending orders
   ACCOUNT_MARGIN_MAINTENANCE, // Minimum margin reserved for all open positions
   ACCOUNT_BALANCE,            // Account balance in the deposit currency
   ACCOUNT_PROFIT,             // The amount of current profit on the account in the deposit currency
   ACCOUNT_EQUITY,             // Account equity in the deposit currency
   ACCOUNT_CREDIT,             // The amount of the credit provided by the broker in the deposit currency
   ACCOUNT_ASSETS,             // Current amount of assets on the account
   ACCOUNT_LIABILITIES,        // Current amount of liabilities on the account
   ACCOUNT_COMMISSION_BLOCKED  // The current amount of blocked commissions on the account
  };

//--- String account properties (AccountInfoString)
enum ENUM_ACCOUNT_INFO_STRING
  {
   ACCOUNT_NAME,    // Client name
   ACCOUNT_SERVER,  // Trade server name
   ACCOUNT_COMPANY, // Name of the company servicing the account
   ACCOUNT_CURRENCY // Deposit currency (string)
  };

//--- Account types (ACCOUNT_TRADE_MODE)
enum ENUM_ACCOUNT_TRADE_MODE
  {
   ACCOUNT_TRADE_MODE_DEMO,    // Demo trading account
   ACCOUNT_TRADE_MODE_CONTEST, // Contest trading account
   ACCOUNT_TRADE_MODE_REAL     // Real trading account
  };

//--- Margin calculation modes (ACCOUNT_MARGIN_MODE)
enum ENUM_ACCOUNT_MARGIN_MODE
  {
   ACCOUNT_MARGIN_MODE_RETAIL_NETTING, // OTC market, netting mode (one position per symbol)
   ACCOUNT_MARGIN_MODE_EXCHANGE,       // Exchange market, netting mode, exchange margin rules
   ACCOUNT_MARGIN_MODE_RETAIL_HEDGING  // OTC market, hedging mode (many positions per symbol)
  };

//--- Stop Out level modes (ACCOUNT_MARGIN_SO_MODE)
enum ENUM_ACCOUNT_STOPOUT_MODE
  {
   ACCOUNT_STOPOUT_MODE_PERCENT, // The level is set as a percentage
   ACCOUNT_STOPOUT_MODE_MONEY    // The level is set in the account currency
  };

//+------------------------------------------------------------------+
//| 6.4 Trading: orders, positions, deals                            |
//+------------------------------------------------------------------+
//--- Trade operation types (MqlTradeRequest.action)
enum ENUM_TRADE_REQUEST_ACTIONS
  {
   TRADE_ACTION_DEAL,    // Place a market order for an immediate deal
   TRADE_ACTION_PENDING, // Place a pending order
   TRADE_ACTION_SLTP,    // Change the Stop Loss and Take Profit values of an open position
   TRADE_ACTION_MODIFY,  // Change the parameters of a previously placed order
   TRADE_ACTION_REMOVE,  // Delete a previously placed pending order
   TRADE_ACTION_CLOSE_BY // Close a position with an opposite one
  };

//--- Order types
enum ENUM_ORDER_TYPE
  {
   ORDER_TYPE_BUY             = 0, // Market buy order
   ORDER_TYPE_SELL            = 1, // Market sell order
   ORDER_TYPE_BUY_LIMIT       = 2, // Buy Limit pending order
   ORDER_TYPE_SELL_LIMIT      = 3, // Sell Limit pending order
   ORDER_TYPE_BUY_STOP        = 4, // Buy Stop pending order
   ORDER_TYPE_SELL_STOP       = 5, // Sell Stop pending order
   ORDER_TYPE_BUY_STOP_LIMIT  = 6, // Buy Limit order is placed when the price reaches the order price
   ORDER_TYPE_SELL_STOP_LIMIT = 7, // Sell Limit order is placed when the price reaches the order price
   ORDER_TYPE_CLOSE_BY        = 8  // Order for closing a position by an opposite one
  };

//--- Order filling policies by volume
enum ENUM_ORDER_TYPE_FILLING
  {
   ORDER_FILLING_FOK,   // (value 0) Fill or Kill
   ORDER_FILLING_IOC,   // (value 1) Immediate or Cancel
   ORDER_FILLING_BOC,   // Book Or Cancel: passive order, canceled if it can be filled at once (doc)
   ORDER_FILLING_RETURN // (value 2) Return
  };

//--- Order lifetime types
enum ENUM_ORDER_TYPE_TIME
  {
   ORDER_TIME_GTC           = 0, // The order will be in the queue until it is canceled
   ORDER_TIME_DAY           = 1, // The order will be valid only during the current trading day
   ORDER_TIME_SPECIFIED     = 2, // The order will be valid until the expiration date
   ORDER_TIME_SPECIFIED_DAY = 3  // The order is valid until 23:59:59 of the specified day
  };

//--- Integer order properties (OrderGetInteger, HistoryOrderGetInteger)
enum ENUM_ORDER_PROPERTY_INTEGER
  {
   ORDER_TICKET,          // Order ticket, unique number [long]
   ORDER_TIME_SETUP,      // Order placement time [datetime]
   ORDER_TYPE,            // Order type [ENUM_ORDER_TYPE]
   ORDER_STATE,           // Order state [ENUM_ORDER_STATE]
   ORDER_TIME_EXPIRATION, // Order expiration time [datetime]
   ORDER_TIME_DONE,       // Order execution or cancellation time [datetime]
   ORDER_TIME_SETUP_MSC,  // Order placement time, ms since 1970.01.01 [long]
   ORDER_TIME_DONE_MSC,   // Order execution/cancellation time, ms since 1970.01.01 [long]
   ORDER_TYPE_FILLING,    // Filling policy by volume [ENUM_ORDER_TYPE_FILLING]
   ORDER_TYPE_TIME,       // Order lifetime type [ENUM_ORDER_TYPE_TIME]
   ORDER_MAGIC,           // Magic number of the Expert Advisor that placed the order [long]
   ORDER_REASON,          // Reason or source of the order [ENUM_ORDER_REASON]
   ORDER_POSITION_ID,     // ID of the position opened or changed by the order [long]
   ORDER_POSITION_BY_ID   // ID of the opposite position for ORDER_TYPE_CLOSE_BY [long]
  };

//--- Double order properties (OrderGetDouble, HistoryOrderGetDouble)
enum ENUM_ORDER_PROPERTY_DOUBLE
  {
   ORDER_VOLUME_INITIAL, // Initial volume
   ORDER_VOLUME_CURRENT, // Current (unfilled) volume
   ORDER_PRICE_OPEN,     // Price specified in the order
   ORDER_SL,             // Stop Loss level
   ORDER_TP,             // Take Profit level
   ORDER_PRICE_CURRENT,  // Current price of the order symbol
   ORDER_PRICE_STOPLIMIT // Limit order price for a StopLimit order
  };

//--- String order properties (OrderGetString, HistoryOrderGetString)
enum ENUM_ORDER_PROPERTY_STRING
  {
   ORDER_SYMBOL,     // Order symbol
   ORDER_COMMENT,    // Order comment
   ORDER_EXTERNAL_ID // Order ID in the external trading system (exchange)
  };

//--- Order states (ORDER_STATE)
enum ENUM_ORDER_STATE
  {
   ORDER_STATE_STARTED,        // Checked for correctness, not yet accepted by the server
   ORDER_STATE_PLACED,         // The order has been accepted by the server
   ORDER_STATE_CANCELED,       // The order has been canceled by the client (user or MQL program)
   ORDER_STATE_PARTIAL,        // The order has been partially executed
   ORDER_STATE_FILLED,         // The order has been filled in full
   ORDER_STATE_REJECTED,       // The order has been rejected by the server
   ORDER_STATE_EXPIRED,        // The order has been canceled upon expiration
   ORDER_STATE_REQUEST_ADD,    // The order is being registered (being placed in the trading system)
   ORDER_STATE_REQUEST_MODIFY, // The order is being modified (its parameters are being changed)
   ORDER_STATE_REQUEST_CANCEL  // The order is being deleted (removing from the trading system)
  };

//--- Order sources (ORDER_REASON)
enum ENUM_ORDER_REASON
  {
   ORDER_REASON_CLIENT, // Order placed manually from the desktop terminal
   ORDER_REASON_EXPERT, // Placed by an Expert Advisor or a script
   ORDER_REASON_MOBILE, // Order placed from the mobile application
   ORDER_REASON_WEB,    // Order placed from the web terminal (browser)
   ORDER_REASON_SL,     // Order placed by the server as a result of Stop Loss triggering
   ORDER_REASON_TP,     // Order placed by the server as a result of Take Profit triggering
   ORDER_REASON_SO      // Order placed by the server as a result of the Stop Out event
  };

//--- Integer position properties (PositionGetInteger)
enum ENUM_POSITION_PROPERTY_INTEGER
  {
   POSITION_TICKET,          // Position ticket, unique number [long]
   POSITION_TIME,            // Position opening time [datetime]
   POSITION_TIME_MSC,        // Position opening time, ms since 1970.01.01 [long]
   POSITION_TIME_UPDATE,     // Position change time [datetime]
   POSITION_TIME_UPDATE_MSC, // Position change time, ms since 1970.01.01 [long]
   POSITION_TYPE,            // Position direction [ENUM_POSITION_TYPE]
   POSITION_MAGIC,           // Magic number (see ORDER_MAGIC) [long]
   POSITION_IDENTIFIER,      // Position ID, unchanged for the position lifetime [long]
   POSITION_REASON           // Reason for opening the position [ENUM_POSITION_REASON]
  };

//--- Double position properties (PositionGetDouble)
enum ENUM_POSITION_PROPERTY_DOUBLE
  {
   POSITION_VOLUME,        // Position volume
   POSITION_PRICE_OPEN,    // Opening price
   POSITION_SL,            // Stop Loss level
   POSITION_TP,            // Take Profit level
   POSITION_PRICE_CURRENT, // Current price of the position symbol
   POSITION_SWAP,          // Accumulated swap
   POSITION_PROFIT,        // Current profit
   POSITION_COMMISSION     // Commission (deprecated) (book only)
  };

//--- String position properties (PositionGetString)
enum ENUM_POSITION_PROPERTY_STRING
  {
   POSITION_SYMBOL,     // Position symbol
   POSITION_COMMENT,    // Position comment
   POSITION_EXTERNAL_ID // Position ID in the external trading system (exchange)
  };

//--- Position directions (POSITION_TYPE)
enum ENUM_POSITION_TYPE
  {
   POSITION_TYPE_BUY, // Buy
   POSITION_TYPE_SELL // Sell
  };

//--- Position opening sources (POSITION_REASON)
enum ENUM_POSITION_REASON
  {
   POSITION_REASON_CLIENT, // Triggering of an order placed from the desktop terminal
   POSITION_REASON_MOBILE, // Triggering of an order placed from a mobile application
   POSITION_REASON_WEB,    // Triggering of an order placed from the web platform (browser)
   POSITION_REASON_EXPERT  // Triggering of an order placed by an Expert Advisor or a script
  };

//--- Integer deal properties (HistoryDealGetInteger)
enum ENUM_DEAL_PROPERTY_INTEGER
  {
   DEAL_TICKET,     // Deal ticket, unique number [long]
   DEAL_ORDER,      // Ticket of the order that generated the deal [long]
   DEAL_TIME,       // Deal time [datetime]
   DEAL_TIME_MSC,   // Deal time, ms since 1970.01.01 [long]
   DEAL_TYPE,       // Deal type [ENUM_DEAL_TYPE]
   DEAL_ENTRY,      // Deal direction: in, out, reverse [ENUM_DEAL_ENTRY]
   DEAL_MAGIC,      // Magic number (see ORDER_MAGIC) [long]
   DEAL_REASON,     // Reason or source of the deal [ENUM_DEAL_REASON]
   DEAL_POSITION_ID // ID of the position opened, changed or closed by the deal [long]
  };

//--- Double deal properties (HistoryDealGetDouble)
enum ENUM_DEAL_PROPERTY_DOUBLE
  {
   DEAL_VOLUME,     // Deal volume
   DEAL_PRICE,      // Deal price
   DEAL_COMMISSION, // Deal commission
   DEAL_SWAP,       // Accumulated swap on closing
   DEAL_PROFIT,     // Deal profit
   DEAL_FEE,        // Fee charged right after the deal
   DEAL_SL,         // Stop Loss level
   DEAL_TP          // Take Profit level
  };

//--- String deal properties (HistoryDealGetString)
enum ENUM_DEAL_PROPERTY_STRING
  {
   DEAL_SYMBOL,     // Deal symbol
   DEAL_COMMENT,    // Deal comment
   DEAL_EXTERNAL_ID // Deal ID in the external trading system (exchange)
  };

//--- Deal types (DEAL_TYPE)
enum ENUM_DEAL_TYPE
  {
   DEAL_TYPE_BUY,                      // Buy
   DEAL_TYPE_SELL,                     // Sell
   DEAL_TYPE_BALANCE,                  // Balance accrued
   DEAL_TYPE_CREDIT,                   // Credit accrual
   DEAL_TYPE_CHARGE,                   // Additional charges
   DEAL_TYPE_CORRECTION,               // Correction
   DEAL_TYPE_BONUS,                    // Bonuses
   DEAL_TYPE_COMMISSION,               // Additional commission
   DEAL_TYPE_COMMISSION_DAILY,         // Commission charged at the end of the trading day
   DEAL_TYPE_COMMISSION_MONTHLY,       // Commission charged at the end of the month
   DEAL_TYPE_COMMISSION_AGENT_DAILY,   // Agent commission charged at the end of the trading day
   DEAL_TYPE_COMMISSION_AGENT_MONTHLY, // Agent commission charged at the end of the month
   DEAL_TYPE_INTEREST,                 // Interest accrual on free funds
   DEAL_TYPE_BUY_CANCELED,             // Canceled buy deal
   DEAL_TYPE_SELL_CANCELED,            // Canceled sell deal
   DEAL_DIVIDEND,                      // Dividend accrual
   DEAL_DIVIDEND_FRANKED,              // Accrual of a franked dividend (tax exempt)
   DEAL_TAX                            // Tax accrual
  };

//--- Deal directions (DEAL_ENTRY)
enum ENUM_DEAL_ENTRY
  {
   DEAL_ENTRY_IN,    // Market entry
   DEAL_ENTRY_OUT,   // Market exit
   DEAL_ENTRY_INOUT, // Reversal
   DEAL_ENTRY_OUT_BY // Closing by an opposite position
  };

//--- Deal sources (DEAL_REASON)
enum ENUM_DEAL_REASON
  {
   DEAL_REASON_CLIENT,          // Triggering of an order placed from the desktop terminal
   DEAL_REASON_MOBILE,          // Triggering of an order placed from a mobile application
   DEAL_REASON_WEB,             // Triggering of an order placed from the web platform
   DEAL_REASON_EXPERT,          // Triggering of an order placed by an Expert Advisor or a script
   DEAL_REASON_SL,              // Stop Loss order triggered
   DEAL_REASON_TP,              // Take Profit order triggering
   DEAL_REASON_SO,              // Stop Out event
   DEAL_REASON_ROLLOVER,        // Position transfer to a new day
   DEAL_REASON_VMARGIN,         // Add/deduct variation margin
   DEAL_REASON_SPLIT,           // Split (lower price) the instrument on which there was a position
   DEAL_REASON_CORPORATE_ACTION // Corporate action: merger, ticker change, symbol transfer, etc. (doc)
  };

//--- Trade transaction types (MqlTradeTransaction.type)
enum ENUM_TRADE_TRANSACTION_TYPE
  {
   TRADE_TRANSACTION_ORDER_ADD,      // Adding a new order
   TRADE_TRANSACTION_ORDER_UPDATE,   // Changing an active order
   TRADE_TRANSACTION_ORDER_DELETE,   // Deleting an active order
   TRADE_TRANSACTION_DEAL_ADD,       // Adding a deal to history
   TRADE_TRANSACTION_DEAL_UPDATE,    // Changing a deal in history
   TRADE_TRANSACTION_DEAL_DELETE,    // Deleting a deal from history
   TRADE_TRANSACTION_HISTORY_ADD,    // Order added to history (executed or canceled)
   TRADE_TRANSACTION_HISTORY_UPDATE, // Changing an order in history
   TRADE_TRANSACTION_HISTORY_DELETE, // Deleting an order from history
   TRADE_TRANSACTION_POSITION,       // Change a position
   TRADE_TRANSACTION_REQUEST         // Trade request processed by the server, result received
  };

//+------------------------------------------------------------------+
//| 6.5 Tester                                                       |
//+------------------------------------------------------------------+
//--- Test statistics (TesterStatistics)
enum ENUM_STATISTICS
  {
   STAT_INITIAL_DEPOSIT,       // Initial deposit
   STAT_WITHDRAWAL,            // The amount of funds withdrawn from the account
   STAT_PROFIT,                // Net profit: STAT_GROSS_PROFIT + STAT_GROSS_LOSS
   STAT_GROSS_PROFIT,          // Gross profit: sum of profitable trades (>= 0)
   STAT_GROSS_LOSS,            // Gross loss: sum of losing trades (<= 0)
   STAT_MAX_PROFITTRADE,       // Largest profitable trade (>= 0)
   STAT_MAX_LOSSTRADE,         // Largest losing trade (<= 0)
   STAT_CONPROFITMAX,          // Maximum profit of a series of profitable trades (>= 0)
   STAT_MAX_CONWINS,           // Total profit in the longest series of profitable trades
   STAT_CONLOSSMAX,            // Maximum loss of a series of losing trades (<= 0)
   STAT_MAX_CONLOSSES,         // Total loss in the longest series of losing trades
   STAT_BALANCEMIN,            // Minimum balance value
   STAT_BALANCE_DD,            // Maximum balance drawdown in money
   STAT_BALANCEDD_PERCENT,     // Balance drawdown in percent at the maximum money drawdown
   STAT_BALANCE_DDREL_PERCENT, // Maximum balance drawdown in percent
   STAT_BALANCE_DD_RELATIVE,   // Balance drawdown in money at the maximum percent drawdown
   STAT_EQUITYMIN,             // Minimum equity value
   STAT_EQUITY_DD,             // Maximum drawdown in money
   STAT_EQUITYDD_PERCENT,      // Equity drawdown in percent at the maximum money drawdown
   STAT_EQUITY_DDREL_PERCENT,  // Maximum drawdown in percent
   STAT_EQUITY_DD_RELATIVE,    // Equity drawdown in money at the maximum percent drawdown
   STAT_EXPECTED_PAYOFF,       // Expected payoff (mean profit per trade)
   STAT_PROFIT_FACTOR,         // Profit factor: STAT_GROSS_PROFIT / STAT_GROSS_LOSS
   STAT_RECOVERY_FACTOR,       // Recovery factor: STAT_PROFIT / STAT_BALANCE_DD
   STAT_SHARPE_RATIO,          // Sharpe ratio
   STAT_MIN_MARGINLEVEL,       // Minimum margin level reached
   STAT_CUSTOM_ONTESTER,       // Custom optimization criterion returned by OnTester
   STAT_DEALS,                 // Total number of completed transactions
   STAT_TRADES,                // Number of trades (deals to exit the market)
   STAT_PROFIT_TRADES,         // Profitable trades
   STAT_LOSS_TRADES,           // Losing trades
   STAT_SHORT_TRADES,          // Short trades
   STAT_LONG_TRADES,           // Long trades
   STAT_PROFIT_SHORTTRADES,    // Short profitable trades
   STAT_PROFIT_LONGTRADES,     // Long profitable trades
   STAT_PROFITTRADES_AVGCON,   // Average length of a profitable series of trades
   STAT_LOSSTRADES_AVGCON,     // Average length of a losing series of trades
   STAT_CONPROFITMAX_TRADES,   // Number of trades forming STAT_CONPROFITMAX
   STAT_MAX_CONPROFIT_TRADES,  // Number of trades in the longest profitable series (STAT_MAX_CONWINS)
   STAT_CONLOSSMAX_TRADES,     // Number of trades forming STAT_CONLOSSMAX
   STAT_MAX_CONLOSS_TRADES     // Number of trades in the longest losing series (STAT_MAX_CONLOSSES)
  };

//+------------------------------------------------------------------+
//| 7. Resources, calendar, cryptography, SQLite                     |
//+------------------------------------------------------------------+
//--- Pixel color processing for ResourceCreate and TextOut
enum ENUM_COLOR_FORMAT
  {
   COLOR_FORMAT_XRGB_NOALPHA,  // The alpha channel component (transparency) is ignored
   COLOR_FORMAT_ARGB_RAW,      // Color components are not processed by the terminal
   COLOR_FORMAT_ARGB_NORMALIZE // Color components are premultiplied by alpha by the terminal
  };

//--- Calendar event types
enum ENUM_CALENDAR_EVENT_TYPE
  {
   CALENDAR_TYPE_EVENT,     // Event (meeting, speech, etc.)
   CALENDAR_TYPE_INDICATOR, // Economic indicator
   CALENDAR_TYPE_HOLIDAY    // Holiday (weekend)
  };

//--- Calendar event sectors
enum ENUM_CALENDAR_EVENT_SECTOR
  {
   CALENDAR_SECTOR_NONE,       // Sector is not set
   CALENDAR_SECTOR_MARKET,     // Market, exchange
   CALENDAR_SECTOR_GDP,        // Gross Domestic Product (GDP)
   CALENDAR_SECTOR_JOBS,       // Labor market
   CALENDAR_SECTOR_PRICES,     // Prices
   CALENDAR_SECTOR_MONEY,      // Money
   CALENDAR_SECTOR_TRADE,      // Trade
   CALENDAR_SECTOR_GOVERNMENT, // Government
   CALENDAR_SECTOR_BUSINESS,   // Business
   CALENDAR_SECTOR_CONSUMER,   // Consumption
   CALENDAR_SECTOR_HOUSING,    // Housing
   CALENDAR_SECTOR_TAXES,      // Taxes
   CALENDAR_SECTOR_HOLIDAYS    // Holidays
  };

//--- Calendar event frequencies
enum ENUM_CALENDAR_EVENT_FREQUENCY
  {
   CALENDAR_FREQUENCY_NONE,    // Publication frequency is not set
   CALENDAR_FREQUENCY_WEEK,    // Weekly
   CALENDAR_FREQUENCY_MONTH,   // Monthly
   CALENDAR_FREQUENCY_QUARTER, // Quarterly
   CALENDAR_FREQUENCY_YEAR,    // Yearly
   CALENDAR_FREQUENCY_DAY      // Daily
  };

//--- Calendar event time modes
enum ENUM_CALENDAR_EVENT_TIMEMODE
  {
   CALENDAR_TIMEMODE_DATETIME, // The exact time of the event is known
   CALENDAR_TIMEMODE_DATE,     // The event takes all day
   CALENDAR_TIMEMODE_NOTIME,   // Time is not published
   CALENDAR_TIMEMODE_TENTATIVE // Only the day is known in advance, the time is not
  };

//--- Calendar event importance
enum ENUM_CALENDAR_EVENT_IMPORTANCE
  {
   CALENDAR_IMPORTANCE_NONE,     // Not set
   CALENDAR_IMPORTANCE_LOW,      // Low
   CALENDAR_IMPORTANCE_MODERATE, // Moderate
   CALENDAR_IMPORTANCE_HIGH      // High
  };

//--- Calendar indicator units
enum ENUM_CALENDAR_EVENT_UNIT
  {
   CALENDAR_UNIT_NONE,      // Unit is not set
   CALENDAR_UNIT_PERCENT,   // Interest (%)
   CALENDAR_UNIT_CURRENCY,  // National currency
   CALENDAR_UNIT_HOUR,      // Number of hours
   CALENDAR_UNIT_JOB,       // Number of workplaces
   CALENDAR_UNIT_RIG,       // Drilling rigs
   CALENDAR_UNIT_USD,       // U.S. dollars
   CALENDAR_UNIT_PEOPLE,    // Number of people
   CALENDAR_UNIT_MORTGAGE,  // Number of mortgage loans
   CALENDAR_UNIT_VOTE,      // Number of votes
   CALENDAR_UNIT_BARREL,    // Amount in barrels
   CALENDAR_UNIT_CUBICFEET, // Volume in cubic feet
   CALENDAR_UNIT_POSITION,  // Net volume of speculative positions in contracts
   CALENDAR_UNIT_BUILDING   // Number of buildings
  };

//--- Calendar indicator multipliers
enum ENUM_CALENDAR_EVENT_MULTIPLIER
  {
   CALENDAR_MULTIPLIER_NONE,      // Multiplier is not set
   CALENDAR_MULTIPLIER_THOUSANDS, // Thousands
   CALENDAR_MULTIPLIER_MILLIONS,  // Millions
   CALENDAR_MULTIPLIER_BILLIONS,  // Billions
   CALENDAR_MULTIPLIER_TRILLIONS  // Trillions
  };

//--- Calendar event impact on the exchange rate
enum ENUM_CALENDAR_EVENT_IMPACT
  {
   CALENDAR_IMPACT_NA,       // Influence is not stated
   CALENDAR_IMPACT_POSITIVE, // Positive influence
   CALENDAR_IMPACT_NEGATIVE  // Negative influence
  };

//--- Data transformation methods (CryptEncode, CryptDecode)
enum ENUM_CRYPT_METHOD
  {
   CRYPT_BASE64,      // Base64 re-encoding
   CRYPT_DES,         // DES encryption with a 56-bit (7-byte) key
   CRYPT_AES128,      // AES encryption with a 128-bit (16-byte) key
   CRYPT_AES256,      // AES encryption with a 256-bit (32-byte) key
   CRYPT_HASH_MD5,    // MD5 hash calculation (16 bytes)
   CRYPT_HASH_SHA1,   // SHA1 hash calculation (20 bytes)
   CRYPT_HASH_SHA256, // SHA256 hash calculation (32 bytes)
   CRYPT_ARCH_ZIP     // Compression using the "deflate" method
  };

//--- Database opening flags (DatabaseOpen)
enum ENUM_DATABASE_OPEN_FLAGS
  {
   DATABASE_OPEN_READONLY,  // Open for reading only
   DATABASE_OPEN_READWRITE, // Open for reading and writing
   DATABASE_OPEN_CREATE,    // Create a file on disk if it doesn't exist
   DATABASE_OPEN_MEMORY,    // Create an in-memory database
   DATABASE_OPEN_COMMON     // The file is located in the shared folder of all terminals
  };

//--- Column value types (DatabaseColumnType)
enum ENUM_DATABASE_FIELD_TYPE
  {
   DATABASE_FIELD_TYPE_INVALID, // Error getting type, error code in _LastError
   DATABASE_FIELD_TYPE_INTEGER, // Integer number
   DATABASE_FIELD_TYPE_FLOAT,   // Real number
   DATABASE_FIELD_TYPE_TEXT,    // String
   DATABASE_FIELD_TYPE_BLOB,    // Binary data
   DATABASE_FIELD_TYPE_NULL     // Void (special type NULL)
  };

//====================================================================
// 6. GROUPING ENUMERATIONS (integer macro constants of MQL5)
//====================================================================
//+------------------------------------------------------------------+
//| Files, strings, arrays                                           |
//+------------------------------------------------------------------+
//--- Grouping: File opening flags for FileOpen (bit mask)
enum ENUM_FILE_OPEN_FLAGS
  {
   FILE_READ        = 1,   // The file is opened for reading
   FILE_WRITE       = 2,   // The file is opened for writing
   FILE_BIN         = 4,   // Binary read-write mode, no conversion
   FILE_CSV         = 8,   // CSV file; written data is converted to text with delimiters
   FILE_TXT         = 16,  // Plain text file, like CSV but without delimiters
   FILE_ANSI        = 32,  // ANSI type strings (single-byte characters)
   FILE_UNICODE     = 64,  // Unicode type strings (double-byte characters)
   FILE_SHARE_READ  = 128, // Shared read access from several programs
   FILE_SHARE_WRITE = 256, // Shared writing access by multiple programs
   FILE_REWRITE     = 512, // Permission to overwrite an existing file (FileCopy, FileMove)
   FILE_COMMON      = 4096 // File in the shared folder of all terminals (Terminal/Common/Files)
  };

//--- Grouping: Integer sizes for FileWriteInteger and FileReadInteger, bytes
enum ENUM_FILE_INTEGER_SIZE
  {
   CHAR_VALUE  = 1, // char/uchar, 1 byte
   SHORT_VALUE = 2, // short/ushort, 2 bytes
   INT_VALUE   = 4  // int/uint, 4 bytes
  };

//--- Grouping: Flags of FileSelectDialog (values are not given in the book)
enum ENUM_FSD_FLAGS
  {
   FSD_WRITE_FILE,        // File writing mode ("Save as"); read mode ("Open") otherwise
   FSD_SELECT_FOLDER,     // Select one existing folder
   FSD_ALLOW_MULTISELECT, // Allow selecting several files in read mode
   FSD_FILE_MUST_EXIST,   // Selected files must exist
   FSD_COMMON_FOLDER      // Open the common sandbox of all terminals
  };

//--- Grouping: Code pages for string conversion functions and FileOpen
enum ENUM_CODE_PAGE
  {
   CP_ACP  = 0,    // Current Windows ANSI code page
   CP_UTF8 = 65001 // UTF-8
  };

//--- Grouping: Format flags for TimeToString
enum ENUM_TIME_FORMAT
  {
   TIME_DATE    = 1, // Date as "YYYY.MM.DD"
   TIME_MINUTES = 2, // Time as "hh:mm"
   TIME_SECONDS = 4  // Time as "hh:mm:ss"
  };

//--- Grouping: Output flags for ArrayPrint
enum ENUM_ARRAYPRINT_FLAGS
  {
   ARRAYPRINT_HEADER  = 1,  // Header with structure field names
   ARRAYPRINT_INDEX   = 2,  // Element indexes by dimensions
   ARRAYPRINT_LIMIT   = 4,  // Only the first and the last 100 records for large arrays
   ARRAYPRINT_DATE    = 16, // Date for datetime values
   ARRAYPRINT_MINUTES = 32, // Time up to minutes for datetime values
   ARRAYPRINT_SECONDS = 64  // Time up to seconds for datetime values
  };

//+------------------------------------------------------------------+
//| User interaction and program lifecycle                           |
//+------------------------------------------------------------------+
//--- Grouping: MessageBox button sets
enum ENUM_MB_BUTTONS
  {
   MB_OK                = 0x0000, // 1 OK button (default)
   MB_OKCANCEL          = 0x0001, // 2 buttons: OK and Cancel
   MB_ABORTRETRYIGNORE  = 0x0002, // 3 buttons: Abort, Retry, Ignore
   MB_YESNOCANCEL       = 0x0003, // 3 buttons: Yes, No, Cancel
   MB_YESNO             = 0x0004, // 2 buttons: Yes and No
   MB_RETRYCANCEL       = 0x0005, // 2 buttons: Retry and Cancel
   MB_CANCELTRYCONTINUE = 0x0006, // 3 buttons: Cancel, Try Again, Continue
   MB_HELP              = 0x4000  // Adds a Help button
  };

//--- Grouping: MessageBox icons
enum ENUM_MB_ICONS
  {
   MB_ICONSTOP        = 0x0010, // STOP sign
   MB_ICONERROR       = 0x0010, // Synonym of MB_ICONSTOP
   MB_ICONHAND        = 0x0010, // Synonym of MB_ICONSTOP
   MB_ICONQUESTION    = 0x0020, // Question mark
   MB_ICONEXCLAMATION = 0x0030, // Exclamation point
   MB_ICONWARNING     = 0x0030, // Synonym of MB_ICONEXCLAMATION
   MB_ICONINFORMATION = 0x0040, // Information sign
   MB_ICONASTERISK    = 0x0040  // Synonym of MB_ICONINFORMATION
  };

//--- Grouping: MessageBox default button
enum ENUM_MB_DEFAULT
  {
   MB_DEFBUTTON1 = 0x0000, // The first button is the default one
   MB_DEFBUTTON2 = 0x0100, // The second button
   MB_DEFBUTTON3 = 0x0200, // The third button
   MB_DEFBUTTON4 = 0x0300  // The fourth button
  };

//--- Grouping: MessageBox return codes
enum ENUM_MB_RESULT
  {
   IDOK       = 1,  // OK button
   IDCANCEL   = 2,  // Cancel button
   IDABORT    = 3,  // Abort button
   IDRETRY    = 4,  // Retry button
   IDIGNORE   = 5,  // Ignore button
   IDYES      = 6,  // Yes button
   IDNO       = 7,  // No button
   IDTRYAGAIN = 10, // Try Again button
   IDCONTINUE = 11  // Continue button
  };

//--- Grouping: Deinitialization reason codes (UninitializeReason, OnDeinit)
enum ENUM_DEINIT_REASON
  {
   REASON_PROGRAM     = 0, // Expert Advisor stopped by an ExpertRemove call
   REASON_REMOVE      = 1, // Program removed from the chart
   REASON_RECOMPILE   = 2, // Program recompiled
   REASON_CHARTCHANGE = 3, // Chart symbol or period changed
   REASON_CHARTCLOSE  = 4, // Chart closed
   REASON_PARAMETERS  = 5, // Input parameters changed
   REASON_ACCOUNT     = 6, // Another account activated or reconnection to the trade server
   REASON_TEMPLATE    = 7, // Different chart template applied
   REASON_INITFAILED  = 8, // OnInit handler returned a non-null value
   REASON_CLOSE       = 9  // Terminal closed
  };

//+------------------------------------------------------------------+
//| Ticks, indicators, objects                                       |
//+------------------------------------------------------------------+
//--- Grouping: Flags of the MqlTick.flags field
enum ENUM_TICK_FLAGS
  {
   TICK_FLAG_BID    = 2,  // Bid price changed
   TICK_FLAG_ASK    = 4,  // Ask price changed
   TICK_FLAG_LAST   = 8,  // Last price changed
   TICK_FLAG_VOLUME = 16, // Volume changed
   TICK_FLAG_BUY    = 32, // Tick was generated as a result of a buy trade
   TICK_FLAG_SELL   = 64  // Tick was generated as a result of a sell trade
  };

//--- Grouping: Buffer numbers of built-in indicators for CopyBuffer
enum ENUM_INDICATOR_LINES
  {
   MAIN_LINE        = 0, // Main line (iADX, iADXWilder, iMACD, iRVI, iStochastic)
   SIGNAL_LINE      = 1, // Signal line (iMACD, iRVI, iStochastic)
   PLUSDI_LINE      = 1, // Line +DI (iADX, iADXWilder)
   MINUSDI_LINE     = 2, // Line -DI (iADX, iADXWilder)
   GATORJAW_LINE    = 0, // Jaw line (iAlligator)
   GATORTEETH_LINE  = 1, // Teeth line (iAlligator)
   GATORLIPS_LINE   = 2, // Lips line (iAlligator)
   BASE_LINE        = 0, // Main line (iBands)
   UPPER_BAND       = 1, // Upper band (iBands)
   LOWER_BAND       = 2, // Lower band (iBands)
   UPPER_LINE       = 0, // Upper line (iEnvelopes, iFractals)
   LOWER_LINE       = 1, // Lower line (iEnvelopes, iFractals)
   UPPER_HISTOGRAM  = 0, // Upper histogram (iGator)
   LOWER_HISTOGRAM  = 2, // Lower histogram (iGator)
   TENKANSEN_LINE   = 0, // Tenkan-sen line (iIchimoku)
   KIJUNSEN_LINE    = 1, // Kijun-sen line (iIchimoku)
   SENKOUSPANA_LINE = 2, // Senkou Span A line (iIchimoku)
   SENKOUSPANB_LINE = 3, // Senkou Span B line (iIchimoku)
   CHIKOUSPAN_LINE  = 4  // Chikou Span line (iIchimoku)
  };

//--- Grouping: Object visibility flags for OBJPROP_TIMEFRAMES
enum ENUM_OBJ_PERIODS
  {
   OBJ_NO_PERIODS  = 0,          // The object is hidden in all timeframes
   OBJ_PERIOD_M1   = 0x00000001, // M1
   OBJ_PERIOD_M2   = 0x00000002, // M2
   OBJ_PERIOD_M3   = 0x00000004, // M3
   OBJ_PERIOD_M4   = 0x00000008, // M4
   OBJ_PERIOD_M5   = 0x00000010, // M5
   OBJ_PERIOD_M6   = 0x00000020, // M6
   OBJ_PERIOD_M10  = 0x00000040, // M10
   OBJ_PERIOD_M12  = 0x00000080, // M12
   OBJ_PERIOD_M15  = 0x00000100, // M15
   OBJ_PERIOD_M20  = 0x00000200, // M20
   OBJ_PERIOD_M30  = 0x00000400, // M30
   OBJ_PERIOD_H1   = 0x00000800, // H1
   OBJ_PERIOD_H2   = 0x00001000, // H2
   OBJ_PERIOD_H3   = 0x00002000, // H3
   OBJ_PERIOD_H4   = 0x00004000, // H4
   OBJ_PERIOD_H6   = 0x00008000, // H6
   OBJ_PERIOD_H8   = 0x00010000, // H8
   OBJ_PERIOD_H12  = 0x00020000, // H12
   OBJ_PERIOD_D1   = 0x00040000, // D1
   OBJ_PERIOD_W1   = 0x00080000, // W1
   OBJ_PERIOD_MN1  = 0x00100000, // MN1
   OBJ_ALL_PERIODS = 0x001fffff  // All timeframes
  };

//+------------------------------------------------------------------+
//| Symbol trading flags                                             |
//+------------------------------------------------------------------+
//--- Grouping: Allowed order types, flags of SYMBOL_ORDER_MODE
enum ENUM_SYMBOL_ORDER_FLAGS
  {
   SYMBOL_ORDER_MARKET     = 1,  // Market orders are allowed (Buy and Sell)
   SYMBOL_ORDER_LIMIT      = 2,  // Limit orders are allowed (Buy Limit and Sell Limit)
   SYMBOL_ORDER_STOP       = 4,  // Stop orders are allowed (Buy Stop and Sell Stop)
   SYMBOL_ORDER_STOP_LIMIT = 8,  // Stop limit orders are allowed (Buy Stop Limit and Sell Stop Limit)
   SYMBOL_ORDER_SL         = 16, // Setting Stop Loss levels is allowed
   SYMBOL_ORDER_TP         = 32, // Setting Take Profit levels is allowed
   SYMBOL_ORDER_CLOSEBY    = 64  // Closing a position by an opposite one is allowed
  };

//--- Grouping: Allowed filling modes, flags of SYMBOL_FILLING_MODE
enum ENUM_SYMBOL_FILLING_FLAGS
  {
   SYMBOL_FILLING_FOK = 1, // Fill Or Kill: the order is executed only in the full volume
   SYMBOL_FILLING_IOC = 2, // Immediate Or Cancel: fill the available volume, cancel the rest
   SYMBOL_FILLING_BOC = 4  // Book Or Cancel: passive order only placed in the book (doc)
  };

//--- Grouping: Allowed expiration modes, flags of SYMBOL_EXPIRATION_MODE
enum ENUM_SYMBOL_EXPIRATION_FLAGS
  {
   SYMBOL_EXPIRATION_GTC           = 1, // Order is valid according to the ENUM_SYMBOL_ORDER_GTC_MODE property
   SYMBOL_EXPIRATION_DAY           = 2, // Order is valid until the end of the current day
   SYMBOL_EXPIRATION_SPECIFIED     = 4, // The expiration date and time are specified in the order
   SYMBOL_EXPIRATION_SPECIFIED_DAY = 8  // The expiration date is specified in the order
  };

//+------------------------------------------------------------------+
//| Fonts and text output                                            |
//+------------------------------------------------------------------+
//--- Grouping: Font style flags for TextSetFont (values are not given in the book)
enum ENUM_FONT_FLAGS
  {
   FONT_ITALIC,    // Italics
   FONT_UNDERLINE, // Underline
   FONT_STRIKEOUT  // Strikethrough
  };

//--- Grouping: Font weight flags for TextSetFont
enum ENUM_FONT_WEIGHTS
  {
   FW_DONTCARE   = 0,   // Default (system) weight
   FW_THIN       = 100, // Weight 100
   FW_EXTRALIGHT = 200, // Weight 200
   FW_ULTRALIGHT = 200, // Synonym of FW_EXTRALIGHT
   FW_LIGHT      = 300, // Weight 300
   FW_NORMAL     = 400, // Weight 400
   FW_REGULAR    = 400, // Synonym of FW_NORMAL
   FW_MEDIUM     = 500, // Weight 500
   FW_SEMIBOLD   = 600, // Weight 600
   FW_DEMIBOLD   = 600, // Synonym of FW_SEMIBOLD
   FW_BOLD       = 700, // Weight 700
   FW_EXTRABOLD  = 800, // Weight 800
   FW_ULTRABOLD  = 800, // Synonym of FW_EXTRABOLD
   FW_HEAVY      = 900, // Weight 900
   FW_BLACK      = 900  // Synonym of FW_HEAVY
  };

//--- Grouping: Anchor flags for TextOut (horizontal | vertical) (values are not given in the book)
enum ENUM_TEXT_ANCHOR
  {
   TA_LEFT,    // Left side of the bounding box
   TA_CENTER,  // Middle between the left and right sides
   TA_RIGHT,   // Right side of the bounding box
   TA_TOP,     // Top side of the bounding box
   TA_VCENTER, // Middle between the top and bottom sides
   TA_BOTTOM   // Bottom side of the bounding box
  };

//+------------------------------------------------------------------+
//| SQLite, network, OpenCL                                          |
//+------------------------------------------------------------------+
//--- Grouping: Flags of DatabaseImport (values are not given in the book)
enum ENUM_DATABASE_IMPORT_FLAGS
  {
   DATABASE_IMPORT_HEADER,         // The first line contains field names
   DATABASE_IMPORT_CRLF,           // Lines are broken by CRLF
   DATABASE_IMPORT_APPEND,         // Add data to an existing table
   DATABASE_IMPORT_QUOTED_STRINGS, // String values are in double quotes
   DATABASE_IMPORT_COMMON_FOLDER   // File is in the common folder of terminals
  };

//--- Grouping: Flags of DatabaseExport (values are not given in the book)
enum ENUM_DATABASE_EXPORT_FLAGS
  {
   DATABASE_EXPORT_HEADER,         // Output a line with field names
   DATABASE_EXPORT_INDEX,          // Output line numbers
   DATABASE_EXPORT_NO_BOM,         // Do not insert BOM at the beginning of the file
   DATABASE_EXPORT_CRLF,           // Break lines with CRLF (LF by default)
   DATABASE_EXPORT_APPEND,         // Append to the end of an existing file
   DATABASE_EXPORT_QUOTED_STRINGS, // Output strings in double quotes
   DATABASE_EXPORT_COMMON_FOLDER   // Create the file in the common folder of terminals
  };

//--- Grouping: Flags of DatabasePrint (values are not given in the book)
enum ENUM_DATABASE_PRINT_FLAGS
  {
   DATABASE_PRINT_NO_HEADER,    // Do not print column names
   DATABASE_PRINT_NO_INDEX,     // Do not print line numbers
   DATABASE_PRINT_NO_FRAME,     // Do not print the frame between header and data
   DATABASE_PRINT_STRINGS_RIGHT // Align strings to the right
  };

//--- Grouping: Flags of SocketCreate (values are not given in the book)
enum ENUM_SOCKET_FLAGS
  {
   SOCKET_DEFAULT // Default socket mode (the only supported flag)
  };

//--- Grouping: OpenCL device and memory flags (values are not given in the book)
enum ENUM_OPENCL_FLAGS
  {
   CL_USE_ANY,        // CLContextCreate: use any available device
   CL_MEM_READ_WRITE, // CLBufferCreate: kernel reads and writes the buffer
   CL_MEM_READ_ONLY   // CLBufferCreate: kernel only reads the buffer
  };

//+------------------------------------------------------------------+
//| Error and return codes                                           |
//+------------------------------------------------------------------+
//--- Grouping: Runtime error codes (GetLastError, _LastError), full list per MQL5 documentation
enum ENUM_RUNTIME_ERRORS
  {
   ERR_SUCCESS                       = 0,    // Operation completed successfully
   ERR_INTERNAL_ERROR                = 4001, // Unexpected internal error
   ERR_WRONG_INTERNAL_PARAMETER      = 4002, // Wrong parameter in an internal call of a terminal function
   ERR_INVALID_PARAMETER             = 4003, // Wrong parameter of a system function
   ERR_NOT_ENOUGH_MEMORY             = 4004, // Not enough memory for a system function
   ERR_STRUCT_WITHOBJECTS_ORCLASS    = 4005, // Structure contains strings, dynamic arrays or class objects
   ERR_INVALID_ARRAY                 = 4006, // Array of a wrong type or size, or a damaged dynamic array
   ERR_ARRAY_RESIZE_ERROR            = 4007, // Array cannot be reallocated (no memory or a static array)
   ERR_STRING_RESIZE_ERROR           = 4008, // Not enough memory to reallocate a string
   ERR_NOTINITIALIZED_STRING         = 4009, // String is not initialized
   ERR_INVALID_DATETIME              = 4010, // Invalid date and/or time
   ERR_ARRAY_BAD_SIZE                = 4011, // Array size exceeds 2147483647 elements
   ERR_INVALID_POINTER               = 4012, // Wrong pointer
   ERR_INVALID_POINTER_TYPE          = 4013, // Wrong pointer type
   ERR_FUNCTION_NOT_ALLOWED          = 4014, // Function is not allowed for call
   ERR_RESOURCE_NAME_DUPLICATED      = 4015, // Names of a dynamic and a static resource match
   ERR_RESOURCE_NOT_FOUND            = 4016, // Resource with this name is not found in EX5
   ERR_RESOURCE_UNSUPPORTED_TYPE     = 4017, // Unsupported resource type or size over 16 Mb
   ERR_RESOURCE_UNSUPPOTED_TYPE      = 4017, // Same as ERR_RESOURCE_UNSUPPORTED_TYPE (spelling used in the book)
   ERR_RESOURCE_NAME_IS_TOO_LONG     = 4018, // Resource name is longer than 63 characters
   ERR_MATH_OVERFLOW                 = 4019, // Overflow in a math function
   ERR_SLEEP_ERROR                   = 4020, // Sleep went past the test end date
   ERR_PROGRAM_STOPPED               = 4022, // Test forcibly stopped from outside
   ERR_INVALID_TYPE                  = 4023, // Invalid type
   ERR_INVALID_HANDLE                = 4024, // Invalid handle
   ERR_TOO_MANY_OBJECTS              = 4025, // Object pool is full
   ERR_CHART_WRONG_ID                = 4101, // Wrong chart ID
   ERR_CHART_NO_REPLY                = 4102, // Chart does not respond
   ERR_CHART_NOT_FOUND               = 4103, // Chart not found
   ERR_CHART_NO_EXPERT               = 4104, // No Expert Advisor on the chart to handle the event
   ERR_CHART_CANNOT_OPEN             = 4105, // Chart opening error
   ERR_CHART_CANNOT_CHANGE           = 4106, // Failed to change chart symbol and period
   ERR_CHART_WRONG_PARAMETER         = 4107, // Wrong parameter of a chart function
   ERR_CHART_CANNOT_CREATE_TIMER     = 4108, // Failed to create a timer
   ERR_CHART_WRONG_PROPERTY          = 4109, // Wrong chart property ID
   ERR_CHART_SCREENSHOT_FAILED       = 4110, // Screenshot error
   ERR_CHART_NAVIGATE_FAILED         = 4111, // Chart navigation error
   ERR_CHART_TEMPLATE_FAILED         = 4112, // Template applying error
   ERR_CHART_WINDOW_NOT_FOUND        = 4113, // Subwindow with the indicator not found
   ERR_CHART_INDICATOR_CANNOT_ADD    = 4114, // Cannot add an indicator to the chart
   ERR_CHART_INDICATOR_CANNOT_DEL    = 4115, // Cannot delete an indicator from the chart
   ERR_CHART_INDICATOR_NOT_FOUND     = 4116, // Indicator not found on the chart
   ERR_OBJECT_ERROR                  = 4201, // Graphical object error
   ERR_OBJECT_NOT_FOUND              = 4202, // Graphical object not found
   ERR_OBJECT_WRONG_PROPERTY         = 4203, // Wrong object property ID
   ERR_OBJECT_GETDATE_FAILED         = 4204, // Cannot get the date for the value
   ERR_OBJECT_GETVALUE_FAILED        = 4205, // Cannot get the value for the date
   ERR_MARKET_UNKNOWN_SYMBOL         = 4301, // Unknown symbol
   ERR_MARKET_NOT_SELECTED           = 4302, // Symbol is not selected in Market Watch
   ERR_MARKET_WRONG_PROPERTY         = 4303, // Wrong symbol property ID
   ERR_MARKET_LASTTIME_UNKNOWN       = 4304, // Time of the last tick is unknown (no ticks)
   ERR_MARKET_SELECT_ERROR           = 4305, // Error adding or deleting a symbol in Market Watch
   ERR_MARKET_SELECT_LIMIT           = 4306, // Limit of selected symbols in Market Watch exceeded
   ERR_MARKET_SESSION_INDEX          = 4307, // Wrong session index in SymbolInfoSessionQuote/Trade
   ERR_HISTORY_NOT_FOUND             = 4401, // Requested history not found
   ERR_HISTORY_WRONG_PROPERTY        = 4402, // Wrong history property ID
   ERR_HISTORY_TIMEOUT               = 4403, // History request timeout
   ERR_HISTORY_BARS_LIMIT            = 4404, // Number of bars limited by terminal settings
   ERR_HISTORY_LOAD_ERRORS           = 4405, // Multiple errors when loading history
   ERR_HISTORY_SMALL_BUFFER          = 4407, // Receiving array is too small
   ERR_GLOBALVARIABLE_NOT_FOUND      = 4501, // Global variable not found
   ERR_GLOBALVARIABLE_EXISTS         = 4502, // Global variable with this name already exists
   ERR_GLOBALVARIABLE_NOT_MODIFIED   = 4503, // Global variables were not modified
   ERR_GLOBALVARIABLE_CANNOTREAD     = 4504, // Cannot read the file of global variables
   ERR_GLOBALVARIABLE_CANNOTWRITE    = 4505, // Cannot write the file of global variables
   ERR_MAIL_SEND_FAILED              = 4510, // Email sending failed
   ERR_PLAY_SOUND_FAILED             = 4511, // Sound playing failed
   ERR_MQL5_WRONG_PROPERTY           = 4512, // Wrong program property ID
   ERR_TERMINAL_WRONG_PROPERTY       = 4513, // Wrong terminal property ID
   ERR_FTP_SEND_FAILED               = 4514, // File sending via FTP failed
   ERR_NOTIFICATION_SEND_FAILED      = 4515, // Notification sending failed
   ERR_NOTIFICATION_WRONG_PARAMETER  = 4516, // Wrong notification parameter (empty string or NULL)
   ERR_NOTIFICATION_WRONG_SETTINGS   = 4517, // Wrong notification settings (no MetaQuotes ID or permission)
   ERR_NOTIFICATION_TOO_FREQUENT     = 4518, // Notifications are sent too often
   ERR_FTP_NOSERVER                  = 4519, // FTP server is not specified
   ERR_FTP_NOLOGIN                   = 4520, // FTP login is not specified
   ERR_FTP_FILE_ERROR                = 4521, // File not found in MQL5/Files
   ERR_FTP_CONNECT_FAILED            = 4522, // FTP connection failed
   ERR_FTP_CHANGEDIR                 = 4523, // FTP path not found on the server
   ERR_FTP_CLOSED                    = 4524, // FTP connection closed (listed in the book, absent in the docs table)
   ERR_BUFFERS_NO_MEMORY             = 4601, // Not enough memory for indicator buffers
   ERR_BUFFERS_WRONG_INDEX           = 4602, // Wrong indicator buffer index
   ERR_CUSTOM_WRONG_PROPERTY         = 4603, // Wrong custom indicator property ID
   ERR_ACCOUNT_WRONG_PROPERTY        = 4701, // Wrong account property ID
   ERR_TRADE_WRONG_PROPERTY          = 4751, // Wrong trade property ID
   ERR_TRADE_DISABLED                = 4752, // Trading by Expert Advisors is prohibited
   ERR_TRADE_POSITION_NOT_FOUND      = 4753, // Position not found
   ERR_TRADE_ORDER_NOT_FOUND         = 4754, // Order not found
   ERR_TRADE_DEAL_NOT_FOUND          = 4755, // Deal not found
   ERR_TRADE_SEND_FAILED             = 4756, // Trade request sending failed
   ERR_TRADE_CALC_FAILED             = 4758, // Failed to calculate profit or margin
   ERR_INDICATOR_UNKNOWN_SYMBOL      = 4801, // Unknown symbol
   ERR_INDICATOR_CANNOT_CREATE       = 4802, // Indicator cannot be created
   ERR_INDICATOR_NO_MEMORY           = 4803, // Not enough memory to add the indicator
   ERR_INDICATOR_CANNOT_APPLY        = 4804, // Indicator cannot be applied to another indicator
   ERR_INDICATOR_CANNOT_ADD          = 4805, // Error applying the indicator to the chart
   ERR_INDICATOR_DATA_NOT_FOUND      = 4806, // Requested data not found
   ERR_INDICATOR_WRONG_HANDLE        = 4807, // Wrong indicator handle
   ERR_INDICATOR_WRONG_PARAMETERS    = 4808, // Wrong number of indicator parameters
   ERR_INDICATOR_PARAMETERS_MISSING  = 4809, // No indicator parameters
   ERR_INDICATOR_CUSTOM_NAME         = 4810, // First parameter must be the custom indicator name
   ERR_INDICATOR_PARAMETER_TYPE      = 4811, // Invalid parameter type in the array
   ERR_INDICATOR_WRONG_INDEX         = 4812, // Wrong index of the indicator buffer
   ERR_BOOKS_CANNOT_ADD              = 4901, // Depth of Market cannot be added
   ERR_BOOKS_CANNOT_DELETE           = 4902, // Depth of Market cannot be removed
   ERR_BOOKS_CANNOT_GET              = 4903, // Depth of Market data cannot be obtained
   ERR_BOOKS_CANNOT_SUBSCRIBE        = 4904, // Error subscribing to Depth of Market data
   ERR_TOO_MANY_FILES                = 5001, // More than 64 files opened at once
   ERR_WRONG_FILENAME                = 5002, // Invalid file name
   ERR_TOO_LONG_FILENAME             = 5003, // File name is too long
   ERR_CANNOT_OPEN_FILE              = 5004, // File opening error
   ERR_FILE_CACHEBUFFER_ERROR        = 5005, // Not enough memory for the read cache
   ERR_CANNOT_DELETE_FILE            = 5006, // File deletion error
   ERR_INVALID_FILEHANDLE            = 5007, // File handle is closed or was never opened
   ERR_WRONG_FILEHANDLE              = 5008, // Wrong file handle
   ERR_FILE_NOTTOWRITE               = 5009, // File must be opened for writing
   ERR_FILE_NOTTOREAD                = 5010, // File must be opened for reading
   ERR_FILE_NOTBIN                   = 5011, // File must be opened as binary
   ERR_FILE_NOTTXT                   = 5012, // File must be opened as text
   ERR_FILE_NOTTXTORCSV              = 5013, // File must be opened as text or CSV
   ERR_FILE_NOTCSV                   = 5014, // File must be opened as CSV
   ERR_FILE_READERROR                = 5015, // File read error
   ERR_FILE_BINSTRINGSIZE            = 5016, // String size must be specified for a binary file
   ERR_INCOMPATIBLE_FILE             = 5017, // Text file for string arrays, binary for others
   ERR_FILE_IS_DIRECTORY             = 5018, // It is a folder, not a file
   ERR_FILE_NOT_EXIST                = 5019, // File does not exist
   ERR_FILE_CANNOT_REWRITE           = 5020, // File cannot be rewritten
   ERR_WRONG_DIRECTORYNAME           = 5021, // Wrong folder name
   ERR_DIRECTORY_NOT_EXIST           = 5022, // Folder does not exist
   ERR_FILE_ISNOT_DIRECTORY          = 5023, // It is a file, not a folder
   ERR_CANNOT_DELETE_DIRECTORY       = 5024, // Folder cannot be deleted
   ERR_CANNOT_CLEAN_DIRECTORY        = 5025, // Folder cannot be cleaned (files are locked)
   ERR_FILE_WRITEERROR               = 5026, // Failed to write a resource to a file
   ERR_FILE_ENDOFFILE                = 5027, // End of CSV file reached
   ERR_NO_STRING_DATE                = 5030, // No date in the string
   ERR_WRONG_STRING_DATE             = 5031, // Wrong date in the string
   ERR_WRONG_STRING_TIME             = 5032, // Wrong time in the string
   ERR_STRING_TIME_ERROR             = 5033, // Error converting a string to date
   ERR_STRING_OUT_OF_MEMORY          = 5034, // Not enough memory for the string
   ERR_STRING_SMALL_LEN              = 5035, // String is shorter than expected
   ERR_STRING_TOO_BIGNUMBER          = 5036, // Number is too large, more than ULONG_MAX
   ERR_WRONG_FORMATSTRING            = 5037, // Invalid format string
   ERR_TOO_MANY_FORMATTERS           = 5038, // More format specifiers than parameters
   ERR_TOO_MANY_PARAMETERS           = 5039, // More parameters than format specifiers
   ERR_WRONG_STRING_PARAMETER        = 5040, // Damaged string parameter
   ERR_STRINGPOS_OUTOFRANGE          = 5041, // Position outside the string
   ERR_STRING_ZEROADDED              = 5042, // 0 added to the string end (useless operation)
   ERR_STRING_UNKNOWNTYPE            = 5043, // Unknown type when converting to a string
   ERR_WRONG_STRING_OBJECT           = 5044, // Damaged string object
   ERR_INCOMPATIBLE_ARRAYS           = 5050, // Incompatible arrays (string vs numeric)
   ERR_SMALL_ASSERIES_ARRAY          = 5051, // Receiving AS_SERIES array is too small
   ERR_SMALL_ARRAY                   = 5052, // Array is too small, start position is outside
   ERR_ZEROSIZE_ARRAY                = 5053, // Array of zero length
   ERR_NUMBER_ARRAYS_ONLY            = 5054, // Numeric array required
   ERR_ONEDIM_ARRAYS_ONLY            = 5055, // One-dimensional array required
   ERR_SERIES_ARRAY                  = 5056, // Timeseries cannot be used
   ERR_DOUBLE_ARRAY_ONLY             = 5057, // double array required
   ERR_FLOAT_ARRAY_ONLY              = 5058, // float array required
   ERR_LONG_ARRAY_ONLY               = 5059, // long array required
   ERR_INT_ARRAY_ONLY                = 5060, // int array required
   ERR_SHORT_ARRAY_ONLY              = 5061, // short array required
   ERR_CHAR_ARRAY_ONLY               = 5062, // char array required
   ERR_STRING_ARRAY_ONLY             = 5063, // string array required
   ERR_OPENCL_NOT_SUPPORTED          = 5100, // OpenCL is not supported on this computer
   ERR_OPENCL_INTERNAL               = 5101, // OpenCL internal error
   ERR_OPENCL_INVALID_HANDLE         = 5102, // Invalid OpenCL handle
   ERR_OPENCL_CONTEXT_CREATE         = 5103, // OpenCL context creation error
   ERR_OPENCL_QUEUE_CREATE           = 5104, // OpenCL run queue creation error
   ERR_OPENCL_PROGRAM_CREATE         = 5105, // OpenCL program compilation error
   ERR_OPENCL_TOO_LONG_KERNEL_NAME   = 5106, // Kernel name is too long
   ERR_OPENCL_KERNEL_CREATE          = 5107, // OpenCL kernel creation error
   ERR_OPENCL_SET_KERNEL_PARAMETER   = 5108, // Error setting kernel parameters
   ERR_OPENCL_EXECUTE                = 5109, // OpenCL program runtime error
   ERR_OPENCL_WRONG_BUFFER_SIZE      = 5110, // Invalid OpenCL buffer size
   ERR_OPENCL_WRONG_BUFFER_OFFSET    = 5111, // Invalid OpenCL buffer offset
   ERR_OPENCL_BUFFER_CREATE          = 5112, // OpenCL buffer creation error
   ERR_OPENCL_TOO_MANY_OBJECTS       = 5113, // Too many OpenCL objects
   ERR_OPENCL_SELECTDEVICE           = 5114, // OpenCL device selection error
   ERR_DATABASE_INTERNAL             = 5120, // Internal database error
   ERR_DATABASE_INVALID_HANDLE       = 5121, // Invalid database handle
   ERR_DATABASE_TOO_MANY_OBJECTS     = 5122, // Too many database objects
   ERR_DATABASE_CONNECT              = 5123, // Database connection error
   ERR_DATABASE_EXECUTE              = 5124, // Request execution error
   ERR_DATABASE_PREPARE              = 5125, // Request preparation error
   ERR_DATABASE_NO_MORE_DATA         = 5126, // No more data to read
   ERR_DATABASE_STEP                 = 5127, // Failed to move to the next record
   ERR_DATABASE_NOT_READY            = 5128, // Request results are not ready
   ERR_DATABASE_BIND_PARAMETERS      = 5129, // Failed to bind parameters to an SQL request
   ERR_WEBREQUEST_INVALID_ADDRESS    = 5200, // Invalid URL
   ERR_WEBREQUEST_CONNECT_FAILED     = 5201, // Failed to connect to the URL
   ERR_WEBREQUEST_TIMEOUT            = 5202, // Timeout exceeded
   ERR_WEBREQUEST_REQUEST_FAILED     = 5203, // HTTP request failed
   ERR_NETSOCKET_INVALIDHANDLE       = 5270, // Invalid socket handle
   ERR_NETSOCKET_TOO_MANY_OPENED     = 5271, // Too many open sockets (128 maximum)
   ERR_NETSOCKET_CANNOT_CONNECT      = 5272, // Cannot connect to the remote host
   ERR_NETSOCKET_IO_ERROR            = 5273, // Socket send/receive error
   ERR_NETSOCKET_HANDSHAKE_FAILED    = 5274, // TLS handshake failed
   ERR_NETSOCKET_NO_CERTIFICATE      = 5275, // No certificate data
   ERR_NOT_CUSTOM_SYMBOL             = 5300, // A custom symbol is required
   ERR_CUSTOM_SYMBOL_WRONG_NAME      = 5301, // Invalid custom symbol name
   ERR_CUSTOM_SYMBOL_NAME_LONG       = 5302, // Custom symbol name is too long (32 with ending 0)
   ERR_CUSTOM_SYMBOL_PATH_LONG       = 5303, // Custom symbol path is too long (128 with ending 0)
   ERR_CUSTOM_SYMBOL_EXIST           = 5304, // Custom symbol with this name already exists
   ERR_CUSTOM_SYMBOL_ERROR           = 5305, // Error creating, deleting or changing a custom symbol
   ERR_CUSTOM_SYMBOL_SELECTED        = 5306, // Custom symbol to delete is selected in Market Watch
   ERR_CUSTOM_SYMBOL_PROPERTY_WRONG  = 5307, // Invalid custom symbol property
   ERR_CUSTOM_SYMBOL_PARAMETER_ERROR = 5308, // Wrong parameter of a custom symbol property
   ERR_CUSTOM_SYMBOL_PARAMETER_LONG  = 5309, // String parameter of a custom symbol property is too long
   ERR_CUSTOM_TICKS_WRONG_ORDER      = 5310, // Ticks are not ordered by time
   ERR_CALENDAR_MORE_DATA            = 5400, // Array is too small for all values
   ERR_CALENDAR_TIMEOUT              = 5401, // Calendar request timeout
   ERR_CALENDAR_NO_DATA              = 5402, // Country not found
   ERR_DATABASE_ERROR                = 5601, // Generic database error
   ERR_DATABASE_LOGIC                = 5602, // SQLite internal logic error
   ERR_DATABASE_PERM                 = 5603, // Access denied
   ERR_DATABASE_ABORT                = 5604, // Callback requested abort
   ERR_DATABASE_BUSY                 = 5605, // Database file is locked
   ERR_DATABASE_LOCKED               = 5606, // Database table is locked
   ERR_DATABASE_NOMEM                = 5607, // Not enough memory
   ERR_DATABASE_READONLY             = 5608, // Writing to a read-only database
   ERR_DATABASE_INTERRUPT            = 5609, // Operation interrupted by sqlite3_interrupt()
   ERR_DATABASE_IOERR                = 5610, // Disk I/O error
   ERR_DATABASE_CORRUPT              = 5611, // Database disk image is corrupted
   ERR_DATABASE_NOTFOUND             = 5612, // Unknown operation code in sqlite3_file_control()
   ERR_DATABASE_FULL                 = 5613, // Database is full
   ERR_DATABASE_CANTOPEN             = 5614, // Cannot open the database file
   ERR_DATABASE_PROTOCOL             = 5615, // Database lock protocol error
   ERR_DATABASE_EMPTY                = 5616, // Internal use only
   ERR_DATABASE_SCHEMA               = 5617, // Database schema changed
   ERR_DATABASE_TOOBIG               = 5618, // String or BLOB exceeds the size limit
   ERR_DATABASE_CONSTRAINT           = 5619, // Constraint violation
   ERR_DATABASE_MISMATCH             = 5620, // Data type mismatch
   ERR_DATABASE_MISUSE               = 5621, // Library used incorrectly
   ERR_DATABASE_NOLFS                = 5622, // OS features not supported on the host
   ERR_DATABASE_AUTH                 = 5623, // Authorization denied
   ERR_DATABASE_FORMAT               = 5624, // Not used
   ERR_DATABASE_RANGE                = 5625, // Wrong bind parameter index
   ERR_DATABASE_NOTADB               = 5626, // File is not a database
   ERR_MATRIX_INTERNAL               = 5700, // Internal error of the matrix/vector subsystem
   ERR_MATRIX_NOT_INITIALIZED        = 5701, // Matrix/vector is not initialized
   ERR_MATRIX_INCONSISTENT           = 5702, // Inconsistent sizes of matrices/vectors
   ERR_MATRIX_INVALID_SIZE           = 5703, // Invalid matrix/vector size
   ERR_MATRIX_INVALID_TYPE           = 5704, // Invalid matrix/vector type
   ERR_MATRIX_FUNC_NOT_ALLOWED       = 5705, // Function is not available for this matrix/vector
   ERR_MATRIX_CONTAINS_NAN           = 5706, // Matrix/vector contains NaN or Inf
   ERR_MATRIX_OPENBLAS               = 5707, // OpenBLAS function error
   ERR_MATRIX_OPENBLAS_PARAMETER     = 5708, // Invalid OpenBLAS function parameter
   ERR_ONNX_INTERNAL                 = 5800, // ONNX internal error
   ERR_ONNX_NOT_INITIALIZED          = 5801, // ONNX Runtime API initialization error
   ERR_ONNX_NOT_SUPPORTED            = 5802, // Property or value not supported by MQL5
   ERR_ONNX_RUN_FAILED               = 5803, // ONNX Runtime API run error
   ERR_ONNX_INVALID_PARAMETERS_COUNT = 5804, // Wrong number of OnnxRun parameters
   ERR_ONNX_INVALID_PARAMETER        = 5805, // Invalid parameter value
   ERR_ONNX_INVALID_PARAMETER_TYPE   = 5806, // Invalid parameter type
   ERR_ONNX_INVALID_PARAMETER_SIZE   = 5807, // Invalid parameter size
   ERR_ONNX_WRONG_DIMENSION          = 5808, // Tensor dimension is not set or invalid
   ERR_USER_ERROR_FIRST              = 65536 // First user error code (see SetUserError)
  };

//--- Grouping: Trade server return codes (MqlTradeResult.retcode), full list per MQL5 documentation
enum ENUM_TRADE_RETCODES
  {
   TRADE_RETCODE_REQUOTE              = 10004, // Requote
   TRADE_RETCODE_REJECT               = 10006, // Request rejected
   TRADE_RETCODE_CANCEL               = 10007, // Request canceled by the trader
   TRADE_RETCODE_PLACED               = 10008, // Order placed
   TRADE_RETCODE_DONE                 = 10009, // Request completed
   TRADE_RETCODE_DONE_PARTIAL         = 10010, // Request completed partially
   TRADE_RETCODE_ERROR                = 10011, // Request processing error
   TRADE_RETCODE_TIMEOUT              = 10012, // Request canceled by timeout
   TRADE_RETCODE_INVALID              = 10013, // Invalid request
   TRADE_RETCODE_INVALID_VOLUME       = 10014, // Invalid volume
   TRADE_RETCODE_INVALID_PRICE        = 10015, // Invalid price
   TRADE_RETCODE_INVALID_STOPS        = 10016, // Invalid stops
   TRADE_RETCODE_TRADE_DISABLED       = 10017, // Trading is disabled
   TRADE_RETCODE_MARKET_CLOSED        = 10018, // Market is closed
   TRADE_RETCODE_NO_MONEY             = 10019, // Not enough money
   TRADE_RETCODE_PRICE_CHANGED        = 10020, // Prices changed
   TRADE_RETCODE_PRICE_OFF            = 10021, // No quotes to process the request
   TRADE_RETCODE_INVALID_EXPIRATION   = 10022, // Invalid order expiration
   TRADE_RETCODE_ORDER_CHANGED        = 10023, // Order state changed
   TRADE_RETCODE_TOO_MANY_REQUESTS    = 10024, // Too frequent requests
   TRADE_RETCODE_NO_CHANGES           = 10025, // No changes in the request
   TRADE_RETCODE_SERVER_DISABLES_AT   = 10026, // Algo trading disabled by the server
   TRADE_RETCODE_CLIENT_DISABLES_AT   = 10027, // Algo trading disabled in the client terminal
   TRADE_RETCODE_LOCKED               = 10028, // Request is locked for processing
   TRADE_RETCODE_FROZEN               = 10029, // Order or position is frozen
   TRADE_RETCODE_INVALID_FILL         = 10030, // Invalid filling type
   TRADE_RETCODE_CONNECTION           = 10031, // No connection to the trade server
   TRADE_RETCODE_ONLY_REAL            = 10032, // Allowed only for live accounts
   TRADE_RETCODE_LIMIT_ORDERS         = 10033, // Pending orders limit reached
   TRADE_RETCODE_LIMIT_VOLUME         = 10034, // Volume limit for the symbol reached
   TRADE_RETCODE_INVALID_ORDER        = 10035, // Incorrect or prohibited order type
   TRADE_RETCODE_POSITION_CLOSED      = 10036, // Position is already closed
   TRADE_RETCODE_INVALID_CLOSE_VOLUME = 10038, // Close volume exceeds the position volume
   TRADE_RETCODE_CLOSE_ORDER_EXIST    = 10039, // Close order for the position already exists
   TRADE_RETCODE_LIMIT_POSITIONS      = 10040, // Open positions limit reached
   TRADE_RETCODE_REJECT_CANCEL        = 10041, // Pending order activation rejected, order canceled
   TRADE_RETCODE_LONG_ONLY            = 10042, // Only long positions are allowed
   TRADE_RETCODE_SHORT_ONLY           = 10043, // Only short positions are allowed
   TRADE_RETCODE_CLOSE_ONLY           = 10044, // Only position closing is allowed
   TRADE_RETCODE_FIFO_CLOSE           = 10045, // Positions can be closed only by FIFO
   TRADE_RETCODE_HEDGE_PROHIBITED     = 10046  // Opposite positions on one symbol are prohibited
  };

//====================================================================
// 7. STRUCTURES
//====================================================================
//--- Date and time components (TimeToStruct, StructToTime)
struct MqlDateTime
  {
   int year;        // Year
   int mon;         // Month
   int day;         // Day
   int hour;        // Hour
   int min;         // Minutes
   int sec;         // Seconds
   int day_of_week; // Day of the week (0 = Sunday)
   int day_of_year; // Day number in the year (January 1 = 0)
  };

//--- Bar: prices, volumes and spread (CopyRates)
struct MqlRates
  {
   datetime time;        // Bar opening time
   double   open;        // Opening price
   double   high;        // Maximum price per bar
   double   low;         // Minimum price per bar
   double   close;       // Closing price
   long     tick_volume; // Tick volume per bar
   int      spread;      // Minimum spread per bar in points
   long     real_volume; // Exchange volume per bar
  };

//--- Price tick (SymbolInfoTick, CopyTicks)
struct MqlTick
  {
   datetime time;        // Time of this price update
   double   bid;         // Current Bid price
   double   ask;         // Current Ask price
   double   last;        // Last trade price
   ulong    volume;      // Volume for the Last price
   long     time_msc;    // Time of this price update in milliseconds
   uint     flags;       // Changed fields, ENUM_TICK_FLAGS
   double   volume_real; // Volume for the Last price with increased accuracy
  };

//--- Indicator parameter (IndicatorCreate, IndicatorParameters)
struct MqlParam
  {
   ENUM_DATATYPE type;          // Input parameter type
   long          integer_value; // Integer value
   double        double_value;  // double or float value
   string        string_value;  // String value
  };

//--- Depth of Market record (MarketBookGet, CustomBookAdd)
struct MqlBookInfo
  {
   ENUM_BOOK_TYPE type;        // Request type
   double         price;       // Price
   long           volume;      // Volume
   double         volume_real; // Volume with increased accuracy
  };

//--- Trade request (OrderCheck, OrderSend, OrderSendAsync)
struct MqlTradeRequest
  {
   ENUM_TRADE_REQUEST_ACTIONS action;       // Type of action to perform
   ulong                      magic;        // Unique Expert Advisor number
   ulong                      order;        // Order ticket
   string                     symbol;       // Name of the trading instrument
   double                     volume;       // Requested trade volume in lots
   double                     price;        // Price
   double                     stoplimit;    // StopLimit order level
   double                     sl;           // Stop Loss order level
   double                     tp;           // Take Profit order level
   ulong                      deviation;    // Maximum deviation from the given price, points
   ENUM_ORDER_TYPE            type;         // Order type
   ENUM_ORDER_TYPE_FILLING    type_filling; // Order filling type
   ENUM_ORDER_TYPE_TIME       type_time;    // Order type by duration
   datetime                   expiration;   // Order expiration date
   string                     comment;      // Comment to the order
   ulong                      position;     // Position ticket
   ulong                      position_by;  // Opposite position ticket
  };

//--- Result of OrderCheck
struct MqlTradeCheckResult
  {
   uint   retcode;      // Response code
   double balance;      // Balance after the transaction
   double equity;       // Equity after the transaction
   double profit;       // Floating profit
   double margin;       // Margin requirements
   double margin_free;  // Free margin
   double margin_level; // Margin level
   string comment;      // Comment to the response code (error description)
  };

//--- Result of OrderSend and OrderSendAsync
struct MqlTradeResult
  {
   uint   retcode;          // Operation result code (TRADE_RETCODE_*)
   ulong  deal;             // Deal ticket, if it is completed
   ulong  order;            // Order ticket, if it is placed
   double volume;           // Trade volume confirmed by the broker
   double price;            // Trade price confirmed by the broker
   double bid;              // Current market Bid price
   double ask;              // Current market Ask price
   string comment;          // Broker comment on the operation
   uint   request_id;       // Request ID set by the terminal when sending
   uint   retcode_external; // Response code of the external trading system
  };

//--- Trade transaction (OnTradeTransaction)
struct MqlTradeTransaction
  {
   ulong                       deal;            // Deal ticket
   ulong                       order;           // Order ticket
   string                      symbol;          // Name of the trading instrument
   ENUM_TRADE_TRANSACTION_TYPE type;            // Trade transaction type
   ENUM_ORDER_TYPE             order_type;      // Order type
   ENUM_ORDER_STATE            order_state;     // Order state
   ENUM_DEAL_TYPE              deal_type;       // Deal type
   ENUM_ORDER_TYPE_TIME        time_type;       // Order type by duration
   datetime                    time_expiration; // Order expiration date
   double                      price;           // Price
   double                      price_trigger;   // Stop limit order trigger price
   double                      price_sl;        // Stop Loss level
   double                      price_tp;        // Take Profit level
   double                      volume;          // Volume in lots
   ulong                       position;        // Position ticket
   ulong                       position_by;     // Opposite position ticket
  };

//--- Calendar country
struct MqlCalendarCountry
  {
   ulong  id;              // Country ID (ISO 3166-1)
   string name;            // Country name (in the terminal encoding)
   string code;            // Two-letter country code (ISO 3166-1 alpha-2)
   string currency;        // International currency code
   string currency_symbol; // Currency symbol/sign
   string url_name;        // Country name used in mql5.com URLs
  };

//--- Calendar event type
struct MqlCalendarEvent
  {
   ulong                          id;         // Event ID
   ENUM_CALENDAR_EVENT_TYPE       type;       // Event type
   ENUM_CALENDAR_EVENT_SECTOR     sector;     // Sector the event belongs to
   ENUM_CALENDAR_EVENT_FREQUENCY  frequency;  // Event frequency (periodicity)
   ENUM_CALENDAR_EVENT_TIMEMODE   time_mode;  // Event time mode
   ulong                          country_id; // Country ID
   ENUM_CALENDAR_EVENT_UNIT       unit;       // Indicator unit
   ENUM_CALENDAR_EVENT_IMPORTANCE importance; // Event importance
   ENUM_CALENDAR_EVENT_MULTIPLIER multiplier; // Indicator multiplier
   uint                           digits;     // Number of decimal places
   string                         source_url; // URL of the publication source
   string                         event_code; // Event code
   string                         name;       // Event name (in the terminal language)
  };

//--- Calendar event record (values are in ppm, i.e. x 1000000)
struct MqlCalendarValue
  {
   ulong                      id;                 // Record ID
   ulong                      event_id;           // Event type ID
   datetime                   time;               // Time and date of the event
   datetime                   period;             // Reporting period of the event
   int                        revision;           // Revision of the indicator relative to the reporting period
   long                       actual_value;       // Actual value in ppm or LONG_MIN
   long                       prev_value;         // Previous value in ppm or LONG_MIN
   long                       revised_prev_value; // Revised previous value in ppm or LONG_MIN
   long                       forecast_value;     // Forecast value in ppm or LONG_MIN
   ENUM_CALENDAR_EVENT_IMPACT impact_type;        // Potential impact on the exchange rate
   //--- checking and getting values
   bool HasActualValue(void) const;     // true if actual_value is filled
   bool HasPreviousValue(void) const;   // true if prev_value is filled
   bool HasRevisedValue(void) const;    // true if revised_prev_value is filled
   bool HasForecastValue(void) const;   // true if forecast_value is filled
   double GetActualValue(void) const;   // actual_value or nan if not set
   double GetPreviousValue(void) const; // prev_value or nan if not set
   double GetRevisedValue(void) const;  // revised_prev_value or nan if not set
   double GetForecastValue(void) const; // forecast_value or nan if not set
  };

//====================================================================
// 8. MATRIX AND VECTOR METHODS
//====================================================================
//+------------------------------------------------------------------+
//| 4.10 Matrices and vectors                                        |
//+------------------------------------------------------------------+
// NOTE: Built-in object types. T is double, float or complex:
//       vector = vector<double>, vectorf = vector<float>, vectorc = vector<complex>,
//       matrix = matrix<double>, matrixf = matrix<float>, matrixc = matrix<complex>.
// NOTE: func_reference is the identifier of an initializing function (not a pointer, not a string).
// NOTE: Statistics methods (ArgMax ... RegressionMetric) are listed by names in the book;
//       their signatures follow the generic form shown in the book.
template<typename T>
class vector
  {
public:
   //--- creation and initialization
   static vector<T> Ones(const ulong size);                                      // Vector filled with ones
   static vector<T> Zeros(const ulong size);                                     // Vector filled with zeros
   static vector<T> Full(const ulong size, const double value);                  // Vector filled with the given value
   void              Init(const ulong size, func_reference rule = NULL, ...);    // Resize and optionally fill by a rule function
   void              Fill(const T value);                                        // Fill all elements with a value
   //--- copying
   bool              Copy(const vector<T> &source);                              // Copy another vector
   bool              Assign(const T &array[]);                                   // Copy elements from an array
   bool              Assign(const matrix<T> &m);                                 // Copy elements from a matrix
   bool              Swap(vector<T> &vec);                                       // Exchange contents with a vector
   bool              Swap(matrix<T> &vec);                                       // Exchange contents with a matrix
   bool              Swap(T &arr[]);                                             // Exchange contents with an array
   bool              CopyRates(const string symbol, ENUM_TIMEFRAMES tf, ulong rates_mask, ulong start, ulong count);     // Copy one bar field (ENUM_COPY_RATES) from a position
   bool              CopyRates(const string symbol, ENUM_TIMEFRAMES tf, ulong rates_mask, datetime from, ulong count);  // Copy one bar field starting from a date
   bool              CopyRates(const string symbol, ENUM_TIMEFRAMES tf, ulong rates_mask, datetime from, datetime to);  // Copy one bar field in a date range
   bool              CopyTicks(const string symbol, uint flags, ulong from_msc, uint count);                             // Copy one tick field (ENUM_COPY_TICKS) by count
   bool              CopyTicksRange(const string symbol, uint flags, ulong from_msc, ulong to_msc);                      // Copy one tick field in a time range
   //--- manipulation
   bool              Resize(const ulong size, const ulong reserve = 0);          // Change the size "in place"
   ulong             Compare(const vector<T> &v, const T epsilon);               // Number of elements differing by more than epsilon
   ulong             CompareByDigits(const vector<T> &v, const int digits);      // Number of elements differing at the given precision
   void              Sort(func_reference compare = NULL, T context);             // Sort "in place"
   vector            Sort(func_reference compare = NULL, T context);             // Vector of indexes of the sorted order
   bool              Clip(const T min, const T max);                             // Limit element values to a range "in place"
   //--- products
   T                 Dot(const vector<T> &v);                                    // Scalar (dot) product
   matrix<T>         Outer(const vector<T> &v);                                  // Outer product
   matrix<T>         Kron(const matrix<T> &m);                                   // Kronecker product with a matrix
   matrix<T>         Kron(const vector<T> &v);                                   // Kronecker product with a vector
   matrix<T>         Cov(const vector<T> &v);                                    // Covariance matrix of two vectors
   T                 CorrCoef(const vector<T> &v);                               // Pearson correlation coefficient
   vector<T>         Correlate(const vector<T> &v, ENUM_VECTOR_CONVOLVE mode);   // Cross-correlation
   vector<T>         Convolve(const vector<T> &v, ENUM_VECTOR_CONVOLVE mode);    // Discrete linear convolution
   //--- statistics
   ulong             ArgMax(void);                                               // Index of the maximum value
   ulong             ArgMin(void);                                               // Index of the minimum value
   T                 Max(void);                                                  // Maximum value
   T                 Min(void);                                                  // Minimum value
   T                 Ptp(void);                                                  // Range of values (max - min)
   T                 Sum(void);                                                  // Sum of elements
   T                 Prod(void);                                                 // Product of elements
   vector<T>         CumSum(void);                                               // Cumulative sum
   vector<T>         CumProd(void);                                              // Cumulative product
   T                 Median(void);                                               // Median
   T                 Mean(void);                                                 // Arithmetic mean
   T                 Average(const vector<T> &weights);                          // Weighted arithmetic mean
   T                 Std(void);                                                  // Standard deviation
   T                 Var(void);                                                  // Variance
   T                 Percentile(const int percent);                              // Percentile
   T                 Quantile(const double quantile);                            // Quantile
   T                 RegressionMetric(const vector<T> &vector_true, ENUM_REGRESSION_METRIC metric); // Regression metric
   //--- characteristics
   ulong             Size(void);                                                 // Vector length
   double            Norm(const ENUM_VECTOR_NORM norm, const int norm_p = 2);    // Vector norm
   //--- machine learning
   bool              Activation(vector<T> &out, ENUM_ACTIVATION_FUNCTION activation); // Values of an activation function
   bool              Derivative(vector<T> &out, ENUM_ACTIVATION_FUNCTION loss);       // Values of the activation function derivative
   T                 Loss(const vector<T> &target, ENUM_LOSS_FUNCTION loss);          // Value of a loss function
  };

template<typename T>
class matrix
  {
public:
   //--- creation and initialization
   static matrix<T>  Eye(const ulong rows, const ulong cols, const int diagonal = 0);   // Ones on the given diagonal, zeros elsewhere
   static matrix<T>  Tri(const ulong rows, const ulong cols, const int diagonal = 0);   // Ones on and below the given diagonal
   static matrix<T>  Identity(const ulong rows, const ulong cols);                      // Identity matrix
   static matrix<T>  Ones(const ulong rows, const ulong cols);                          // Matrix filled with ones
   static matrix<T>  Zeros(const ulong rows, const ulong cols);                         // Matrix filled with zeros
   static matrix<T>  Full(const ulong rows, const ulong cols, const double value);      // Matrix filled with the given value
   void              Identity(void);                                                    // Turn this matrix into an identity one
   void              Init(const ulong rows, const ulong cols, func_reference rule = NULL, ...); // Resize and optionally fill by a rule function
   void              Fill(const T value);                                               // Fill all elements with a value
   //--- copying
   bool              Copy(const matrix<T> &source);                                     // Copy another matrix
   bool              Assign(const matrix<T> &source);                                   // Copy elements from a matrix
   bool              Assign(const T &array[]);                                          // Copy elements from an array
   bool              Assign(const vector<T> &v);                                        // Copy elements from a vector
   bool              Swap(vector<T> &vec);                                              // Exchange contents with a vector
   bool              Swap(matrix<T> &vec);                                              // Exchange contents with a matrix
   bool              Swap(T &arr[]);                                                    // Exchange contents with an array
   bool              CopyRates(const string symbol, ENUM_TIMEFRAMES tf, ulong rates_mask, ulong start, ulong count);     // Copy bar fields (ENUM_COPY_RATES) from a position
   bool              CopyRates(const string symbol, ENUM_TIMEFRAMES tf, ulong rates_mask, datetime from, ulong count);  // Copy bar fields starting from a date
   bool              CopyRates(const string symbol, ENUM_TIMEFRAMES tf, ulong rates_mask, datetime from, datetime to);  // Copy bar fields in a date range
   bool              CopyTicks(const string symbol, uint flags, ulong from_msc, uint count);                             // Copy tick fields (ENUM_COPY_TICKS) by count
   bool              CopyTicksRange(const string symbol, uint flags, ulong from_msc, ulong to_msc);                      // Copy tick fields in a time range
   //--- manipulation
   matrix<T>         Transpose(void);                                                   // Transposed matrix
   vector            Col(const ulong n);                                                // Get a column
   void              Col(const vector v, const ulong n);                                // Set a column
   vector            Row(const ulong n);                                                // Get a row
   void              Row(const vector v, const ulong n);                                // Set a row
   vector            Diag(const int n = 0);                                             // Get a diagonal
   void              Diag(const vector v, const int n = 0);                             // Set a diagonal
   matrix<T>         TriL(const int n = 0);                                             // Lower triangular matrix
   matrix<T>         TriU(const int n = 0);                                             // Upper triangular matrix
   bool              SwapCols(const ulong n1, const ulong n2);                          // Swap two columns
   bool              SwapRows(const ulong n1, const ulong n2);                          // Swap two rows
   T                 Flat(const ulong i);                                               // Get an element by a through index
   bool              Flat(const ulong i, const T value);                                // Set an element by a through index
   bool              Resize(const ulong rows, const ulong cols, const ulong reserve = 0); // Resize "in place"
   void              Reshape(const ulong rows, const ulong cols);                       // Reshape "in place"
   ulong             Compare(const matrix<T> &m, const T epsilon);                      // Number of elements differing by more than epsilon
   ulong             CompareByDigits(const matrix &m, const int digits);                // Number of elements differing at the given precision
   bool              Split(const ulong nparts, const int axis, matrix<T> &splitted[]);  // Split into equal parts along an axis
   void              Split(const ulong &parts[], const int axis, matrix<T> &splitted[]); // Split into parts of given sizes
   bool              Hsplit(const ulong nparts, matrix<T> &splitted[]);                 // Split horizontally (between rows)
   void              Hsplit(const ulong &parts[], matrix<T> &splitted[]);               // Split horizontally by sizes
   bool              Vsplit(const ulong nparts, matrix<T> &splitted[]);                 // Split vertically (between columns)
   void              Vsplit(const ulong &parts[], matrix<T> &splitted[]);               // Split vertically by sizes
   void              Sort(func_reference compare = NULL, T context);                    // Sort "in place"
   void              Sort(const int axis, func_reference compare = NULL, T context);    // Sort along an axis "in place"
   matrix<T>         Sort(func_reference compare = NULL, T context);                    // Matrix of indexes of the sorted order
   matrix<T>         Sort(const int axis, func_reference compare = NULL, T context);    // Indexes of the sorted order along an axis
   bool              Clip(const T min, const T max);                                    // Limit element values to a range "in place"
   //--- products
   matrix<T>         MatMul(const matrix<T> &m);                                        // Matrix product
   matrix<T>         Power(const int power);                                            // Square matrix raised to an integer power
   matrix<T>         Inner(const matrix<T> &m);                                         // Inner product
   matrix<T>         Outer(const matrix<T> &m);                                         // Outer product
   matrix<T>         Kron(const matrix<T> &m);                                          // Kronecker product with a matrix
   matrix<T>         Kron(const vector<T> &v);                                          // Kronecker product with a vector
   matrix<T>         CorrCoef(const bool rows = true);                                  // Pearson correlation between rows or columns
   matrix<T>         Cov(const bool rows = true);                                       // Covariance matrix of rows or columns
   //--- decompositions
   bool              Cholesky(matrix<T> &L);                                            // Cholesky decomposition
   bool              Eig(matrix<T> &eigen_vectors, vector<T> &eigen_values);            // Eigenvalues and right eigenvectors
   bool              EigVals(vector<T> &eigen_values);                                  // Eigenvalues
   bool              LU(matrix<T> &L, matrix<T> &U);                                    // LU factorization
   bool              LUP(matrix<T> &L, matrix<T> &U, matrix<T> &P);                     // LU factorization with row permutations: PA = LU
   bool              QR(matrix<T> &Q, matrix<T> &R);                                    // QR factorization
   bool              SVD(matrix<T> &U, matrix<T> &V, vector<T> &singular_values);       // Singular value decomposition
   //--- statistics (whole matrix or along an axis)
   ulong             ArgMax(void);                                                      // Index of the maximum value
   vector<T>         ArgMax(const int axis);                                            // Indexes of maximums along an axis
   ulong             ArgMin(void);                                                      // Index of the minimum value
   vector<T>         ArgMin(const int axis);                                            // Indexes of minimums along an axis
   T                 Max(void);                                                         // Maximum value
   vector<T>         Max(const int axis);                                               // Maximums along an axis
   T                 Min(void);                                                         // Minimum value
   vector<T>         Min(const int axis);                                               // Minimums along an axis
   T                 Ptp(void);                                                         // Range of values (max - min)
   vector<T>         Ptp(const int axis);                                               // Ranges along an axis
   T                 Sum(void);                                                         // Sum of elements
   vector<T>         Sum(const int axis);                                               // Sums along an axis
   T                 Prod(void);                                                        // Product of elements
   vector<T>         Prod(const int axis);                                              // Products along an axis
   vector<T>         CumSum(void);                                                      // Cumulative sum
   matrix<T>         CumSum(const int axis);                                            // Cumulative sums along an axis
   vector<T>         CumProd(void);                                                     // Cumulative product
   matrix<T>         CumProd(const int axis);                                           // Cumulative products along an axis
   T                 Median(void);                                                      // Median
   vector<T>         Median(const int axis);                                            // Medians along an axis
   T                 Mean(void);                                                        // Arithmetic mean
   vector<T>         Mean(const int axis);                                              // Means along an axis
   T                 Average(const matrix<T> &weights);                                 // Weighted arithmetic mean
   vector<T>         Average(const matrix<T> &weights, const int axis);                 // Weighted means along an axis
   T                 Std(void);                                                         // Standard deviation
   vector<T>         Std(const int axis);                                               // Standard deviations along an axis
   T                 Var(void);                                                         // Variance
   vector<T>         Var(const int axis);                                               // Variances along an axis
   T                 Percentile(const int percent);                                     // Percentile
   vector<T>         Percentile(const int percent, const int axis);                     // Percentiles along an axis
   T                 Quantile(const double quantile);                                   // Quantile
   vector<T>         Quantile(const double quantile, const int axis);                   // Quantiles along an axis
   T                 RegressionMetric(const matrix<T> &matrix_true, ENUM_REGRESSION_METRIC metric);                   // Regression metric
   vector<T>         RegressionMetric(const matrix<T> &matrix_true, ENUM_REGRESSION_METRIC metric, const int axis);   // Regression metrics along an axis
   //--- characteristics
   ulong             Rows(void);                                                        // Number of rows
   ulong             Cols(void);                                                        // Number of columns
   double            Norm(const ENUM_MATRIX_NORM norm);                                 // Matrix norm
   double            Cond(const ENUM_MATRIX_NORM norm);                                 // Condition number
   double            Det(void);                                                         // Determinant of a square matrix
   double            SLogDet(int &sign);                                                // Sign and logarithm of the determinant
   double            Trace(void);                                                       // Sum of the diagonal elements
   int               Rank(void);                                                        // Matrix rank
   vector            Spectrum(void);                                                    // Eigenvalues (spectrum)
   //--- equations
   vector<T>         Solve(const vector<T> b);                                          // Solve A*X = B exactly
   vector<T>         LstSq(const vector<T> b);                                          // Solve A*X = B approximately (least squares)
   matrix<T>         Inv(void);                                                         // Inverse matrix
   matrix<T>         PInv(void);                                                        // Moore-Penrose pseudo-inverse
   //--- machine learning
   bool              Activation(matrix<T> &out, ENUM_ACTIVATION_FUNCTION activation);   // Values of an activation function
   bool              Derivative(matrix<T> &out, ENUM_ACTIVATION_FUNCTION loss);         // Values of the activation function derivative
   T                 Loss(const matrix<T> &target, ENUM_LOSS_FUNCTION loss);            // Value of a loss function
  };

//====================================================================
// 9. EVENT HANDLERS (defined by the program, called by the terminal)
//====================================================================
// Initialization of an Expert Advisor or indicator; returns ENUM_INIT_RETCODE
int OnInit();
void OnInit();

// Deinitialization; reason is an ENUM_DEINIT_REASON code
void OnDeinit(const int reason);

// Main function of scripts and services
void OnStart();

// New tick of the chart symbol (Expert Advisors)
void OnTick(void);

// Indicator calculation on a single data array (price or another indicator)
int OnCalculate(const int rates_total, const int prev_calculated, const int begin, const double &data[]);

// Indicator calculation on full timeseries of the chart
int OnCalculate(const int rates_total, const int prev_calculated, const datetime &time[], const double &open[], const double &high[], const double &low[], const double &close[], const long &tick_volume[], const long &volume[], const int &spread[]);

// Timer event (EventSetTimer, EventSetMillisecondTimer)
void OnTimer(void);

// Chart event: id is ENUM_CHART_EVENT or CHARTEVENT_CUSTOM + n
void OnChartEvent(const int event, const long &lparam, const double &dparam, const string &sparam);

// Depth of Market change (after MarketBookAdd)
void OnBookEvent(const string &symbol);

// Trade environment changed (Expert Advisors)
void OnTrade(void);

// Trade transaction (Expert Advisors)
void OnTradeTransaction(const MqlTradeTransaction &trans, const MqlTradeRequest &request, const MqlTradeResult &result);

// End of a test pass; returns the custom optimization criterion
double OnTester();

// Start of optimization (in the terminal chart)
int OnTesterInit(void);
void OnTesterInit(void);

// Arrival of a new data frame during optimization
void OnTesterPass(void);

// End of optimization
void OnTesterDeinit(void);

//====================================================================
// 10. FUNCTIONS
//====================================================================

//+------------------------------------------------------------------+
//| 3.2 Classes and interfaces (pointers)                            |
//+------------------------------------------------------------------+

// Returns the type of a pointer (invalid, dynamic or automatic object)
ENUM_POINTER_TYPE CheckPointer(void *pointer);

// Returns a pointer to an object
template<typename C> C *GetPointer(C &object);

//+------------------------------------------------------------------+
//| 4.1 Built-in type conversions                                    |
//+------------------------------------------------------------------+

// Converts a string to a double number
double StringToDouble(string text);

// Converts a number to a string with the given precision (digits from -16 to 16)
string DoubleToString(double number, int digits = 8);

// Converts a string to a long number
long StringToInteger(string text);

// Converts a long number to a string of the given length, padded with the filling character
string IntegerToString(long number, int length = 0, ushort filling = ' ');

// Rounds a number to the given count of decimal digits
double NormalizeDouble(double number, int digits);

// Converts datetime to a string; mode is a combination of TIME_DATE, TIME_MINUTES, TIME_SECONDS
string TimeToString(datetime value, int mode = TIME_DATE | TIME_MINUTES);

// Converts a string with date and/or time to datetime
datetime StringToTime(string value);

// Splits datetime into components of the MqlDateTime structure
bool TimeToStruct(datetime value, MqlDateTime &dt);

// Builds datetime from the MqlDateTime structure
datetime StructToTime(MqlDateTime &dt);

// Converts a color to a string "R,G,B" or to the web color name
string ColorToString(color value, bool showName = false);

// Converts a string "R,G,B" or a web color name to a color
color StringToColor(string text);

// Converts a color and alpha (transparency) to an ARGB value
uint ColorToARGB(color value, uchar alpha = 255);

// Copies a POD structure into a uchar array
bool StructToCharArray(const void &object, uchar &array[], uint pos = 0);

// Copies a uchar array into a POD structure
bool CharArrayToStruct(void &object, const uchar &array[], uint pos = 0);

// Converts an element of any enumeration to its name
template<typename E> string EnumToString(E value);

//+------------------------------------------------------------------+
//| 4.2 Working with strings and symbols                             |
//+------------------------------------------------------------------+

// Initializes a string: allocates the buffer and fills it with a character (or frees it)
bool StringInit(string &variable, int capacity = 0, ushort character = 0);

// Changes the buffer size of a string (at least up to capacity characters)
bool StringReserve(string &variable, uint capacity);

// Fills a string with a character for its whole current length
bool StringFill(string &variable, ushort character);

// Returns the size of the buffer allocated for a string
int StringBufferLen(const string &variable);

// Sets the length of a string in characters
bool StringSetLength(string &variable, uint length);

// Returns the number of characters in a string
int StringLen(const string text);

// Appends a string to the end of a string variable
bool StringAdd(string &variable, const string addition);

// Converts arguments of built-in types to strings and concatenates them into a variable
int StringConcatenate(string &variable, ...);

// Compares two strings; returns -1, 0 or +1
int StringCompare(const string &string1, const string &string2, const bool case_sensitive = true);

// Converts all characters of a string to lower case
bool StringToLower(string &variable);

// Converts all characters of a string to upper case
bool StringToUpper(string &variable);

// Removes spaces, tabs and line breaks at the beginning of a string
int StringTrimLeft(string &variable);

// Removes spaces, tabs and line breaks at the end of a string
int StringTrimRight(string &variable);

// Searches for a substring starting from a position; returns its index or -1
int StringFind(string value, string wanted, int start = 0);

// Replaces all found substrings; returns the number of replacements
int StringReplace(string &variable, const string wanted, const string replacement);

// Splits a string by a separator into an array of substrings
int StringSplit(const string value, const ushort separator, string &result[]);

// Extracts a substring of the given length from a position
string StringSubstr(string value, int start, int length = -1);

// Changes the character at a position in a string
bool StringSetCharacter(string &variable, int position, ushort character);

// Returns the code of the character at a position
ushort StringGetCharacter(string value, int position);

// Converts an ANSI character code to a one-character string
string CharToString(uchar code);

// Converts a Unicode character code to a one-character string
string ShortToString(ushort code);

// Copies string characters as ushort codes into an array
int StringToShortArray(const string text, ushort &array[], int start = 0, int count = -1);

// Builds a string from an array of ushort codes
string ShortArrayToString(const ushort &array[], int start = 0, int count = -1);

// Converts a string into single-byte characters of the code page and copies them into an array
int StringToCharArray(const string text, uchar &array[], int start = 0, int count = -1, uint codepage = CP_ACP);

// Converts an array of bytes (or a part) into a string using the code page
string CharArrayToString(const uchar &array[], int start = 0, int count = -1, uint codepage = CP_ACP);

// Formats arguments into a string by a format specification (like printf)
string StringFormat(const string format, ...);

//+------------------------------------------------------------------+
//| 4.3 Working with arrays                                          |
//+------------------------------------------------------------------+

// Prints an array of a simple type or of simple structures to the log
void ArrayPrint(const void &array[], uint digits = _Digits, const string separator = NULL, ulong start = 0, ulong count = WHOLE_ARRAY, ulong flags = ARRAYPRINT_HEADER | ARRAYPRINT_INDEX | ARRAYPRINT_LIMIT | ARRAYPRINT_DATE | ARRAYPRINT_SECONDS);

// Checks whether an array is dynamic
bool ArrayIsDynamic(const void &array[]);

// Sets a new size of the first dimension of a dynamic array (with optional reserve)
int ArrayResize(void &array[], int size, int reserve = 0);

// Frees the memory of a dynamic array and sets its size to zero
void ArrayFree(void &array[]);

// Returns the total number of elements in an array
int ArraySize(const void &array[]);

// Returns the number of elements in the given dimension of an array
int ArrayRange(const void &array[], int dimension);

// Sets all elements of a numeric array to a value
template<typename T> int ArrayInitialize(T &array[], T value);

// Fills a numeric array (or a part) with a value
template<typename T> void ArrayFill(T &array[], int start, int count, T value);

// Inserts elements of one array into another at a position
bool ArrayInsert(void &target[], const void &source[], uint to, uint from = 0, uint count = WHOLE_ARRAY);

// Copies a part or all of one array into another
bool ArrayCopy(void &target[], const void &source[], int to = 0, int from = 0, int count = WHOLE_ARRAY);

// Removes elements from an array starting from an index
bool ArrayRemove(void &array[], uint start, uint count = WHOLE_ARRAY);

// Reverses the order of elements in an array (or a part)
bool ArrayReverse(void &array[], uint start = 0, uint count = WHOLE_ARRAY);

// Swaps the contents of two dynamic arrays of the same type
bool ArraySwap(void &array1[], void &array2[]);

// Compares two arrays; returns -1, 0, +1 or -2 on error
int ArrayCompare(const void &array1[], const void &array2[], int start1 = 0, int start2 = 0, int count = WHOLE_ARRAY);

// Sorts a numeric array by the first dimension in ascending order
bool ArraySort(void &array[]);

// Binary search of a value in a sorted numeric array; returns the index
template<typename T> int ArrayBsearch(const T &array[], T value);

// Returns the index of the maximum element of a numeric array
template<typename T> int ArrayMaximum(const T &array[], int start = 0, int count = WHOLE_ARRAY);

// Returns the index of the minimum element of a numeric array
template<typename T> int ArrayMinimum(const T &array[], int start = 0, int count = WHOLE_ARRAY);

// Checks whether an array is a real timeseries provided by the terminal
bool ArrayIsSeries(const void &array[]);

// Checks whether timeseries indexing (from the end) is set for an array
bool ArrayGetAsSeries(const void &array[]);

// Sets or resets timeseries indexing direction for a dynamic array
bool ArraySetAsSeries(const void &array[], bool as_series);

// Zeroes a variable, a structure or an array (without calling constructors)
void ZeroMemory(void &entity);

//+------------------------------------------------------------------+
//| 4.4 Mathematical functions                                       |
//+------------------------------------------------------------------+

// Absolute value of a number
template<typename T> T MathAbs(T value);
template<typename T> T fabs(T value);

// Maximum of two numbers
template<typename T> T MathMax(T value1, T value2);
template<typename T> T fmax(T value1, T value2);

// Minimum of two numbers
template<typename T> T MathMin(T value1, T value2);
template<typename T> T fmin(T value1, T value2);

// Rounds to the nearest integer
template<typename T> double MathRound(T value);
template<typename T> double round(T value);

// Rounds up to the nearest integer
template<typename T> double MathCeil(T value);
template<typename T> double ceil(T value);

// Rounds down to the nearest integer
template<typename T> double MathFloor(T value);
template<typename T> double floor(T value);

// Real remainder of division
double MathMod(double dividend, double divider);
double fmod(double dividend, double divider);

// Raises a base to a power
double MathPow(double base, double exponent);
double pow(double base, double exponent);

// Square root
double MathSqrt(double value);
double sqrt(double value);

// Exponent: e raised to a power
double MathExp(double value);
double exp(double value);

// Natural logarithm
double MathLog(double value);
double log(double value);

// Decimal logarithm
double MathLog10(double value);
double log10(double value);

// MathExp(value) - 1, accurate for small values
double MathExpm1(double value);
double expm1(double value);

// MathLog(1 + value), accurate for small values
double MathLog1p(double value);
double log1p(double value);

// Cosine (radians)
double MathCos(double value);
double cos(double value);

// Sine (radians)
double MathSin(double value);
double sin(double value);

// Tangent (radians)
double MathTan(double value);
double tan(double value);

// Arc cosine, radians
double MathArccos(double value);
double acos(double value);

// Arc sine, radians
double MathArcsin(double value);
double asin(double value);

// Arc tangent, radians
double MathArctan(double value);
double atan(double value);

// Angle whose tangent equals y / x, radians (from -M_PI to +M_PI)
double MathArctan2(double y, double x);
double atan2(double y, double x);

// Hyperbolic cosine
double MathCosh(double value);
double cosh(double value);

// Hyperbolic sine
double MathSinh(double value);
double sinh(double value);

// Hyperbolic tangent
double MathTanh(double value);
double tanh(double value);

// Inverse hyperbolic cosine
double MathArccosh(double value);
double acosh(double value);

// Inverse hyperbolic sine
double MathArcsinh(double value);
double asinh(double value);

// Inverse hyperbolic tangent
double MathArctanh(double value);
double atanh(double value);

// Checks that a real number is valid (not NaN or infinity)
bool MathIsValidNumber(double value);

// Returns the category of a real number (normal, zero, NaN, etc.)
ENUM_FP_CLASS MathClassify(double value);

// Sets the initial state of the pseudo-random generator
void MathSrand(int seed);
void srand(int seed);

// Returns a pseudo-random integer from 0 to 32767
int MathRand();
int rand();

// Reverses the byte order of an integer (endianness)
template<typename T> T MathSwap(T value);

//+------------------------------------------------------------------+
//| 4.5 Working with files                                           |
//+------------------------------------------------------------------+

// Writes all elements of an array to a binary file
bool FileSave(const string filename, const void &data[], const int flag = 0);

// Reads a whole binary file into an array; returns the number of elements
long FileLoad(const string filename, void &data[], const int flag = 0);

// Opens a file with ENUM_FILE_OPEN_FLAGS flags; returns a handle or INVALID_HANDLE
int FileOpen(const string filename, int flags, const short delimiter = '\t', uint codepage = CP_ACP);
int FileOpen(const string filename, int flags, const string delimiter, uint codepage = CP_ACP);

// Closes a file by its handle
void FileClose(int handle);

// Writes an array to a binary file
uint FileWriteArray(int handle, const void &array[], int start = 0, int count = WHOLE_ARRAY);

// Reads data from a binary file into an array
uint FileReadArray(int handle, const void &array[], int start = 0, int count = WHOLE_ARRAY);

// Writes a simple structure to a binary file
uint FileWriteStruct(int handle, const void &data, int size = -1);

// Reads a simple structure from a binary file
uint FileReadStruct(int handle, void &data, int size = -1);

// Writes a double to a binary file
uint FileWriteDouble(int handle, double value);

// Writes a float to a binary file
uint FileWriteFloat(int handle, float value);

// Writes a long to a binary file
uint FileWriteLong(int handle, long value);

// Writes an integer of size CHAR_VALUE, SHORT_VALUE or INT_VALUE bytes to a binary file
uint FileWriteInteger(int handle, int value, int size = INT_VALUE);

// Writes a string to a file (binary: optional length; text: whole string)
uint FileWriteString(int handle, const string value, int length = -1);

// Reads a double from a binary file
double FileReadDouble(int handle);

// Reads a float from a binary file
float FileReadFloat(int handle);

// Reads a long from a binary file
long FileReadLong(int handle);

// Reads an integer of the given size from a binary file
int FileReadInteger(int handle, int size = INT_VALUE);

// Reads a string from a file (binary: given length; text: up to delimiter or line end)
string FileReadString(int handle, int length = -1);

// Writes values to a text (CSV/TXT) file with delimiters; adds a line break
uint FileWrite(int handle, ...);

// Reads a CSV field and converts it to bool
bool FileReadBool(int handle);

// Reads a CSV field and converts it to datetime
datetime FileReadDatetime(int handle);

// Reads a CSV field and converts it to double
double FileReadNumber(int handle);

// Moves the file pointer by offset bytes relative to the origin
bool FileSeek(int handle, long offset, ENUM_FILE_POSITION origin);

// Returns the current position of the file pointer
ulong FileTell(int handle);

// Checks whether the file pointer is at the end of the file
bool FileIsEnding(int handle);

// Checks whether the pointer of a text file is at the end of a line
bool FileIsLineEnding(int handle);

// Returns the size of an open file in bytes
ulong FileSize(int handle);

// Returns an integer property of an open file (by handle) or of a file by name
long FileGetInteger(int handle, ENUM_FILE_PROPERTY_INTEGER property);
long FileGetInteger(const string filename, ENUM_FILE_PROPERTY_INTEGER property, bool common = false);

// Flushes the file buffer to disk
void FileFlush(int handle);

// Checks whether a file exists
bool FileIsExist(const string filename, int flag = 0);

// Deletes a file
bool FileDelete(const string filename, int flag = 0);

// Copies a file (mode can include FILE_REWRITE and FILE_COMMON)
bool FileCopy(const string source, int flag, const string destination, int mode);

// Moves or renames a file
bool FileMove(const string source, int flag, const string destination, int mode);

// Starts a search of files and folders by a filter; returns a search handle
long FileFindFirst(const string filter, string &found, int flag = 0);

// Continues the search started by FileFindFirst
bool FileFindNext(long handle, string &found);

// Closes a search handle
void FileFindClose(long handle);

// Creates a folder (with intermediate folders)
bool FolderCreate(const string folder, int flag = 0);

// Deletes all files and subfolders in a folder
bool FolderClean(const string folder, int flag = 0);

// Deletes an empty folder
bool FolderDelete(const string folder, int flag = 0);

// Shows the standard dialog to open/save a file or select a folder (ENUM_FSD_FLAGS)
int FileSelectDialog(const string caption, const string initDir, const string filter, uint flags, string &filenames[], const string defaultName);

//+------------------------------------------------------------------+
//| 4.6 Client terminal global variables                             |
//+------------------------------------------------------------------+

// Sets the value of a global variable (creates it if needed); returns its time
datetime GlobalVariableSet(const string name, double value);

// Returns the value of a global variable
double GlobalVariableGet(const string name);
bool GlobalVariableGet(const string name, double &value);

// Checks whether a global variable exists
bool GlobalVariableCheck(const string name);

// Returns the time of the last access to a global variable
datetime GlobalVariableTime(const string name);

// Returns the number of global variables
int GlobalVariablesTotal();

// Returns the name of a global variable by its index
string GlobalVariableName(int index);

// Deletes a global variable
bool GlobalVariableDel(const string name);

// Deletes global variables by name prefix and last access time
int GlobalVariablesDeleteAll(const string prefix = NULL, datetime limit = 0);

// Creates a temporary global variable (exists until the terminal closes)
bool GlobalVariableTemp(const string name);

// Atomically sets a new value if the current value equals the precondition
bool GlobalVariableSetOnCondition(const string name, double value, double precondition);

// Forces writing of global variables to disk
void GlobalVariablesFlush();

//+------------------------------------------------------------------+
//| 4.7 Functions for working with time                              |
//+------------------------------------------------------------------+

// Local computer time
datetime TimeLocal();
datetime TimeLocal(MqlDateTime &dt);

// Last known server time (time of the last tick)
datetime TimeCurrent();
datetime TimeCurrent(MqlDateTime &dt);

// Estimated current time of the trade server
datetime TimeTradeServer();
datetime TimeTradeServer(MqlDateTime &dt);

// Daylight saving correction in seconds
int TimeDaylightSavings();

// GMT time computed from the local computer time
datetime TimeGMT();
datetime TimeGMT(MqlDateTime &dt);

// Difference between GMT and local time in seconds
int TimeGMTOffset();

// Pauses the program for the given number of milliseconds
void Sleep(int milliseconds);

// Milliseconds since system start (32-bit counter)
uint GetTickCount();

// Milliseconds since system start (64-bit counter)
ulong GetTickCount64();

// Microseconds since the MQL program start
ulong GetMicrosecondCount();

//+------------------------------------------------------------------+
//| 4.8 User interaction                                             |
//+------------------------------------------------------------------+

// Prints values to the Experts log in one line
void Print(...);

// Prints formatted data to the log
void PrintFormat(const string format, ...);
void printf(const string format, ...);

// Shows values in a non-modal alert window with a sound
void Alert(...);

// Shows a comment in the upper left corner of the chart
void Comment(...);

// Shows a modal message box; returns the pressed button (ENUM_MB_RESULT)
int MessageBox(const string message, const string caption = NULL, int flags = 0);

// Plays a sound file (wav)
bool PlaySound(const string soundfile);

//+------------------------------------------------------------------+
//| 4.9 MQL program execution environment                            |
//+------------------------------------------------------------------+

// Returns an integer property of the MQL program
int MQLInfoInteger(ENUM_MQL_INFO_INTEGER p);

// Returns a string property of the MQL program
string MQLInfoString(ENUM_MQL_INFO_STRING p);

// Returns an integer property of the terminal
int TerminalInfoInteger(ENUM_TERMINAL_INFO_INTEGER p);

// Returns a double property of the terminal
double TerminalInfoDouble(ENUM_TERMINAL_INFO_DOUBLE p);

// Returns a string property of the terminal
string TerminalInfoString(ENUM_TERMINAL_INFO_STRING p);

// Returns the program stop flag (analog of _StopFlag)
bool IsStopped();

// Returns the deinitialization reason code (analog of _UninitReason)
int UninitializeReason();

// Closes the terminal with the given return code
bool TerminalClose(int retcode);

// Sets the code returned by the terminal process after closing
void SetReturnError(int retcode);

// Returns the last error code (analog of _LastError)
int GetLastError();

// Resets _LastError to zero
void ResetLastError();

// Sets _LastError to ERR_USER_ERROR_FIRST + user_error
void SetUserError(ushort user_error);

// Pauses the program in the debugger (debug mode only)
void DebugBreak();

//+------------------------------------------------------------------+
//| 5.1 General principles for executing MQL programs                |
//+------------------------------------------------------------------+

// Stops the Expert Advisor or script after the current event is processed
void ExpertRemove();

//+------------------------------------------------------------------+
//| 5.3 Timeseries                                                   |
//+------------------------------------------------------------------+

// Returns the number of seconds in a timeframe
int PeriodSeconds(ENUM_TIMEFRAMES period = PERIOD_CURRENT);

// Returns a property of a timeseries (symbol/period)
long SeriesInfoInteger(const string symbol, ENUM_TIMEFRAMES timeframe, ENUM_SERIES_INFO_INTEGER property);
bool SeriesInfoInteger(const string symbol, ENUM_TIMEFRAMES timeframe, ENUM_SERIES_INFO_INTEGER property, long &result);

// Returns the number of bars available for a symbol/period (or in a time range)
int Bars(const string symbol, ENUM_TIMEFRAMES timeframe);
int Bars(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, datetime stop);

// Returns the number of bars available for a symbol/period
int iBars(const string symbol, ENUM_TIMEFRAMES timeframe);

// Finds the bar index by time
int iBarShift(const string symbol, ENUM_TIMEFRAMES timeframe, datetime time, bool exact = false);

// Copies bars into an array of MqlRates structures
int CopyRates(const string symbol, ENUM_TIMEFRAMES timeframe, int offset, int count, MqlRates &rates[]);
int CopyRates(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, int count, MqlRates &rates[]);
int CopyRates(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, datetime stop, MqlRates &rates[]);

// Copies bar opening times
int CopyTime(const string symbol, ENUM_TIMEFRAMES timeframe, int offset, int count, datetime &array[]);
int CopyTime(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, int count, datetime &array[]);
int CopyTime(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, datetime stop, datetime &array[]);

// Copies bar Open prices
int CopyOpen(const string symbol, ENUM_TIMEFRAMES timeframe, int offset, int count, double &array[]);
int CopyOpen(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, int count, double &array[]);
int CopyOpen(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, datetime stop, double &array[]);

// Copies bar High prices
int CopyHigh(const string symbol, ENUM_TIMEFRAMES timeframe, int offset, int count, double &array[]);
int CopyHigh(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, int count, double &array[]);
int CopyHigh(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, datetime stop, double &array[]);

// Copies bar Low prices
int CopyLow(const string symbol, ENUM_TIMEFRAMES timeframe, int offset, int count, double &array[]);
int CopyLow(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, int count, double &array[]);
int CopyLow(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, datetime stop, double &array[]);

// Copies bar Close prices
int CopyClose(const string symbol, ENUM_TIMEFRAMES timeframe, int offset, int count, double &array[]);
int CopyClose(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, int count, double &array[]);
int CopyClose(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, datetime stop, double &array[]);

// Copies bar tick volumes
int CopyTickVolume(const string symbol, ENUM_TIMEFRAMES timeframe, int offset, int count, long &array[]);
int CopyTickVolume(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, int count, long &array[]);
int CopyTickVolume(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, datetime stop, long &array[]);

// Copies bar exchange (real) volumes
int CopyRealVolume(const string symbol, ENUM_TIMEFRAMES timeframe, int offset, int count, long &array[]);
int CopyRealVolume(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, int count, long &array[]);
int CopyRealVolume(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, datetime stop, long &array[]);

// Copies bar spreads
int CopySpread(const string symbol, ENUM_TIMEFRAMES timeframe, int offset, int count, int &array[]);
int CopySpread(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, int count, int &array[]);
int CopySpread(const string symbol, ENUM_TIMEFRAMES timeframe, datetime start, datetime stop, int &array[]);

// Bar opening time by index (0 = the newest bar)
datetime iTime(const string symbol, ENUM_TIMEFRAMES timeframe, int offset);

// Bar Open price by index
double iOpen(const string symbol, ENUM_TIMEFRAMES timeframe, int offset);

// Bar High price by index
double iHigh(const string symbol, ENUM_TIMEFRAMES timeframe, int offset);

// Bar Low price by index
double iLow(const string symbol, ENUM_TIMEFRAMES timeframe, int offset);

// Bar Close price by index
double iClose(const string symbol, ENUM_TIMEFRAMES timeframe, int offset);

// Bar tick volume by index (same as iVolume)
long iTickVolume(const string symbol, ENUM_TIMEFRAMES timeframe, int offset);

// Bar tick volume by index (same as iTickVolume)
long iVolume(const string symbol, ENUM_TIMEFRAMES timeframe, int offset);

// Bar real trading volume by index
long iRealVolume(const string symbol, ENUM_TIMEFRAMES timeframe, int offset);

// Minimal bar spread by index
int iSpread(const string symbol, ENUM_TIMEFRAMES timeframe, int offset);

// Index of the bar with the largest value of a timeseries type in a range
int iHighest(const string symbol, ENUM_TIMEFRAMES timeframe, ENUM_SERIESMODE type, int count = WHOLE_ARRAY, int offset = 0);

// Index of the bar with the smallest value of a timeseries type in a range
int iLowest(const string symbol, ENUM_TIMEFRAMES timeframe, ENUM_SERIESMODE type, int count = WHOLE_ARRAY, int offset = 0);

// Copies ticks (MqlTick) starting from a time in ms; count = 0 means default limit
int CopyTicks(const string symbol, MqlTick &ticks[], uint flags = COPY_TICKS_ALL, ulong from = 0, uint count = 0);

// Copies ticks (MqlTick) in a time range in ms
int CopyTicksRange(const string symbol, MqlTick &ticks[], uint flags = COPY_TICKS_ALL, ulong from = 0, ulong to = 0);

//+------------------------------------------------------------------+
//| 5.4 Creating custom indicators                                   |
//+------------------------------------------------------------------+

// Binds a dynamic array to an indicator buffer
bool SetIndexBuffer(int index, double buffer[], ENUM_INDEXBUFFER_TYPE mode = INDICATOR_DATA);

// Sets an integer property of a plot (modifier: e.g. color number)
bool PlotIndexSetInteger(int index, ENUM_PLOT_PROPERTY_INTEGER property, int value);
bool PlotIndexSetInteger(int index, ENUM_PLOT_PROPERTY_INTEGER property, int modifier, int value);

// Returns an integer property of a plot
int PlotIndexGetInteger(int index, ENUM_PLOT_PROPERTY_INTEGER property);
int PlotIndexGetInteger(int index, ENUM_PLOT_PROPERTY_INTEGER property, int modifier);

// Sets a string property of a plot
bool PlotIndexSetString(int index, ENUM_PLOT_PROPERTY_STRING property, string value);

// Sets a double property of a plot
bool PlotIndexSetDouble(int index, ENUM_PLOT_PROPERTY_DOUBLE property, double value);

// Sets a double property of the indicator (modifier: level number)
bool IndicatorSetDouble(ENUM_CUSTOMIND_PROPERTY_DOUBLE property, double value);
bool IndicatorSetDouble(ENUM_CUSTOMIND_PROPERTY_DOUBLE property, int modifier, double value);

// Sets an integer property of the indicator (modifier: level number)
bool IndicatorSetInteger(ENUM_CUSTOMIND_PROPERTY_INTEGER property, int value);
bool IndicatorSetInteger(ENUM_CUSTOMIND_PROPERTY_INTEGER property, int modifier, int value);

// Sets a string property of the indicator (modifier: level number)
bool IndicatorSetString(ENUM_CUSTOMIND_PROPERTY_STRING property, string value);
bool IndicatorSetString(ENUM_CUSTOMIND_PROPERTY_STRING property, int modifier, string value);

//+------------------------------------------------------------------+
//| 5.5 Using ready-made indicators from MQL programs                |
//+------------------------------------------------------------------+

// Creates a custom indicator instance; returns its handle
int iCustom(const string symbol, ENUM_TIMEFRAMES timeframe, const string pathname, ...);

// Returns the number of bars calculated by an indicator
int BarsCalculated(int handle);

// Copies data of an indicator buffer into an array
int CopyBuffer(int handle, int buffer, int offset, int count, double &array[]);
int CopyBuffer(int handle, int buffer, datetime start, int count, double &array[]);
int CopyBuffer(int handle, int buffer, datetime start, datetime stop, double &array[]);

// Accelerator Oscillator
int iAC(const string symbol, ENUM_TIMEFRAMES timeframe);

// Accumulation/Distribution
int iAD(const string symbol, ENUM_TIMEFRAMES timeframe, ENUM_APPLIED_VOLUME volume);

// Average Directional Index (buffers: MAIN_LINE, PLUSDI_LINE, MINUSDI_LINE)
int iADX(const string symbol, ENUM_TIMEFRAMES timeframe, int period);

// Average Directional Index by Welles Wilder
int iADXWilder(const string symbol, ENUM_TIMEFRAMES timeframe, int period);

// Alligator (buffers: GATORJAW_LINE, GATORTEETH_LINE, GATORLIPS_LINE)
int iAlligator(const string symbol, ENUM_TIMEFRAMES timeframe, int jawPeriod, int jawShift, int teethPeriod, int teethShift, int lipsPeriod, int lipsShift, ENUM_MA_METHOD method, ENUM_APPLIED_PRICE price);

// Adaptive Moving Average
int iAMA(const string symbol, ENUM_TIMEFRAMES timeframe, int period, int fast, int slow, int shift, ENUM_APPLIED_PRICE price);

// Awesome Oscillator
int iAO(const string symbol, ENUM_TIMEFRAMES timeframe);

// Average True Range
int iATR(const string symbol, ENUM_TIMEFRAMES timeframe, int period);

// Bollinger Bands (buffers: BASE_LINE, UPPER_BAND, LOWER_BAND)
int iBands(const string symbol, ENUM_TIMEFRAMES timeframe, int period, int shift, double deviation, ENUM_APPLIED_PRICE price);

// Bears Power
int iBearsPower(const string symbol, ENUM_TIMEFRAMES timeframe, int period);

// Bulls Power
int iBullsPower(const string symbol, ENUM_TIMEFRAMES timeframe, int period);

// Market Facilitation Index by Bill Williams
int iBWMFI(const string symbol, ENUM_TIMEFRAMES timeframe, ENUM_APPLIED_VOLUME volume);

// Commodity Channel Index
int iCCI(const string symbol, ENUM_TIMEFRAMES timeframe, int period, ENUM_APPLIED_PRICE price);

// Chaikin Oscillator
int iChaikin(const string symbol, ENUM_TIMEFRAMES timeframe, int fast, int slow, ENUM_MA_METHOD method, ENUM_APPLIED_VOLUME volume);

// Double Exponential Moving Average
int iDEMA(const string symbol, ENUM_TIMEFRAMES timeframe, int period, int shift, ENUM_APPLIED_PRICE price);

// DeMarker
int iDeMarker(const string symbol, ENUM_TIMEFRAMES timeframe, int period);

// Envelopes (buffers: UPPER_LINE, LOWER_LINE)
int iEnvelopes(const string symbol, ENUM_TIMEFRAMES timeframe, int period, int shift, ENUM_MA_METHOD method, ENUM_APPLIED_PRICE price, double deviation);

// Force Index
int iForce(const string symbol, ENUM_TIMEFRAMES timeframe, int period, ENUM_MA_METHOD method, ENUM_APPLIED_VOLUME volume);

// Fractals (buffers: UPPER_LINE, LOWER_LINE)
int iFractals(const string symbol, ENUM_TIMEFRAMES timeframe);

// Fractal Adaptive Moving Average
int iFrAMA(const string symbol, ENUM_TIMEFRAMES timeframe, int period, int shift, ENUM_APPLIED_PRICE price);

// Gator Oscillator (buffers: UPPER_HISTOGRAM, LOWER_HISTOGRAM)
int iGator(const string symbol, ENUM_TIMEFRAMES timeframe, int jawPeriod, int jawShift, int teethPeriod, int teethShift, int lipsPeriod, int lipsShift, ENUM_MA_METHOD method, ENUM_APPLIED_PRICE price);

// Ichimoku Kinko Hyo (buffers: TENKANSEN_LINE ... CHIKOUSPAN_LINE)
int iIchimoku(const string symbol, ENUM_TIMEFRAMES timeframe, int tenkan, int kijun, int senkou);

// Momentum
int iMomentum(const string symbol, ENUM_TIMEFRAMES timeframe, int period, ENUM_APPLIED_PRICE price);

// Money Flow Index
int iMFI(const string symbol, ENUM_TIMEFRAMES timeframe, int period, ENUM_APPLIED_VOLUME volume);

// Moving Average
int iMA(const string symbol, ENUM_TIMEFRAMES timeframe, int period, int shift, ENUM_MA_METHOD method, ENUM_APPLIED_PRICE price);

// Moving Averages Convergence-Divergence (buffers: MAIN_LINE, SIGNAL_LINE)
int iMACD(const string symbol, ENUM_TIMEFRAMES timeframe, int fast, int slow, int signal, ENUM_APPLIED_PRICE price);

// On Balance Volume
int iOBV(const string symbol, ENUM_TIMEFRAMES timeframe, ENUM_APPLIED_VOLUME volume);

// Moving Average of Oscillator (MACD histogram)
int iOsMA(const string symbol, ENUM_TIMEFRAMES timeframe, int fast, int slow, int signal, ENUM_APPLIED_PRICE price);

// Relative Strength Index
int iRSI(const string symbol, ENUM_TIMEFRAMES timeframe, int period, ENUM_APPLIED_PRICE price);

// Relative Vigor Index (buffers: MAIN_LINE, SIGNAL_LINE)
int iRVI(const string symbol, ENUM_TIMEFRAMES timeframe, int period);

// Parabolic Stop And Reverse System
int iSAR(const string symbol, ENUM_TIMEFRAMES timeframe, double step, double maximum);

// Standard Deviation
int iStdDev(const string symbol, ENUM_TIMEFRAMES timeframe, int period, int shift, ENUM_MA_METHOD method, ENUM_APPLIED_PRICE price);

// Stochastic Oscillator (buffers: MAIN_LINE, SIGNAL_LINE)
int iStochastic(const string symbol, ENUM_TIMEFRAMES timeframe, int Kperiod, int Dperiod, int slowing, ENUM_MA_METHOD method, ENUM_STO_PRICE price);

// Triple Exponential Moving Average
int iTEMA(const string symbol, ENUM_TIMEFRAMES timeframe, int period, int shift, ENUM_APPLIED_PRICE price);

// Triple Exponential Moving Averages Oscillator
int iTriX(const string symbol, ENUM_TIMEFRAMES timeframe, int period, ENUM_APPLIED_PRICE price);

// Variable Index Dynamic Average
int iVIDyA(const string symbol, ENUM_TIMEFRAMES timeframe, int momentum, int smooth, int shift, ENUM_APPLIED_PRICE price);

// Volumes
int iVolumes(const string symbol, ENUM_TIMEFRAMES timeframe, ENUM_APPLIED_VOLUME volume);

// Williams Percent Range
int iWPR(const string symbol, ENUM_TIMEFRAMES timeframe, int period);

// Creates an indicator of any type with parameters in an MqlParam array
int IndicatorCreate(const string symbol, ENUM_TIMEFRAMES timeframe, ENUM_INDICATOR indicator, int count = 0, const MqlParam &parameters[] = NULL);

// Releases an indicator handle (unloads the indicator if unused)
bool IndicatorRelease(int handle);

// Returns the indicator type and its parameters by handle; returns the parameter count
int IndicatorParameters(int handle, ENUM_INDICATOR &type, MqlParam &params[]);

// Returns the subwindow number of an indicator by short name (current indicator if no args)
int ChartWindowFind();
int ChartWindowFind(long chartId, string shortname);

// Returns the number of indicators in a chart window
int ChartIndicatorsTotal(long chartId, int window);

// Returns the short name of an indicator by its index in a chart window
string ChartIndicatorName(long chartId, int window, int index);

// Returns the handle of an indicator by its short name in a chart window
int ChartIndicatorGet(long chartId, int window, const string shortname);

// Adds an indicator by handle to a chart window
bool ChartIndicatorAdd(long chartId, int window, int handle);

// Removes an indicator by short name from a chart window
bool ChartIndicatorDelete(long chartId, int window, const string shortname);

//+------------------------------------------------------------------+
//| 5.6 Working with timer                                           |
//+------------------------------------------------------------------+

// Starts the timer with a period in seconds
bool EventSetTimer(int seconds);

// Starts the timer with a period in milliseconds
bool EventSetMillisecondTimer(int milliseconds);

// Stops the timer
void EventKillTimer(void);

//+------------------------------------------------------------------+
//| 5.7 Working with charts                                          |
//+------------------------------------------------------------------+

// Symbol of the current chart (analog of _Symbol)
string Symbol();

// Timeframe of the current chart (analog of _Period)
ENUM_TIMEFRAMES Period();

// Point size of the current symbol (analog of _Point)
double Point();

// Number of decimal digits of the current symbol (analog of _Digits)
int Digits();

// ID of the current chart
long ChartID();

// ID of the first chart in the terminal
long ChartFirst();

// ID of the chart following the given one (-1 at the end of the list)
long ChartNext(long chartId);

// Symbol of a chart
string ChartSymbol(long chartId = 0);

// Timeframe of a chart
ENUM_TIMEFRAMES ChartPeriod(long chartId = 0);

// Sets an integer chart property (window: subwindow number for some properties)
bool ChartSetInteger(long chartId, ENUM_CHART_PROPERTY_INTEGER property, long value);
bool ChartSetInteger(long chartId, ENUM_CHART_PROPERTY_INTEGER property, int window, long value);

// Returns an integer chart property
long ChartGetInteger(long chartId, ENUM_CHART_PROPERTY_INTEGER property, int window = 0);
bool ChartGetInteger(long chartId, ENUM_CHART_PROPERTY_INTEGER property, int window, long &value);

// Sets a double chart property
bool ChartSetDouble(long chartId, ENUM_CHART_PROPERTY_DOUBLE property, double value);

// Returns a double chart property
double ChartGetDouble(long chartId, ENUM_CHART_PROPERTY_DOUBLE property, int window = 0);
bool ChartGetDouble(long chartId, ENUM_CHART_PROPERTY_DOUBLE property, int window, double &value);

// Sets a string chart property
bool ChartSetString(long chartId, ENUM_CHART_PROPERTY_STRING property, string value);

// Returns a string chart property
string ChartGetString(long chartId, ENUM_CHART_PROPERTY_STRING property);
bool ChartGetString(long chartId, ENUM_CHART_PROPERTY_STRING property, string &value);

// Subwindow where the program was dropped
int ChartWindowOnDropped();

// Price of the program drop point
double ChartPriceOnDropped();

// Time of the program drop point
datetime ChartTimeOnDropped();

// X screen coordinate of the program drop point, pixels
int ChartXOnDropped();

// Y screen coordinate of the program drop point, pixels
int ChartYOnDropped();

// Converts time/price to X/Y pixel coordinates of a chart window
bool ChartTimePriceToXY(long chartId, int window, datetime time, double price, int &x, int &y);

// Converts X/Y pixel coordinates to subwindow, time and price
bool ChartXYToTimePrice(long chartId, int x, int y, int &window, datetime &time, double &price);

// Scrolls a chart by bars relative to a position
bool ChartNavigate(long chartId, ENUM_CHART_POSITION position, int shift = 0);

// Forces a chart redraw
void ChartRedraw(long chartId = 0);

// Changes the symbol and timeframe of a chart
bool ChartSetSymbolPeriod(long chartId, string symbol, ENUM_TIMEFRAMES timeframe);

// Opens a new chart; returns its ID
long ChartOpen(const string symbol, ENUM_TIMEFRAMES timeframe);

// Closes a chart
bool ChartClose(long chartId = 0);

// Saves chart settings to a tpl template
bool ChartSaveTemplate(long chartId, const string filename);

// Applies a tpl template to a chart
bool ChartApplyTemplate(long chartId, const string filename);

// Saves a chart screenshot to a GIF, PNG or BMP file
bool ChartScreenShot(long chartId, string filename, int width, int height, ENUM_ALIGN_MODE alignment = ALIGN_RIGHT);

//+------------------------------------------------------------------+
//| 5.8 Graphical objects                                            |
//+------------------------------------------------------------------+

// Creates a graphical object with anchor points
bool ObjectCreate(long chartId, const string name, ENUM_OBJECT type, int window, datetime time1, double price1, datetime time2 = 0, double price2 = 0, ...);

// Deletes all objects of a window/type (or with a name prefix); returns their count
int ObjectsDeleteAll(long chartId, int window = -1, int type = -1);
int ObjectsDeleteAll(long chartId, const string prefix, int window = -1, int type = -1);

// Deletes an object by name
bool ObjectDelete(long chartId, const string name);

// Returns the number of objects of a window/type
int ObjectsTotal(long chartId, int window = -1, int type = -1);

// Returns the name of an object by index
string ObjectName(long chartId, int index, int window = -1, int type = -1);

// Finds an object by name; returns its subwindow or a negative value
int ObjectFind(long chartId, const string name);

// Sets an integer object property (modifier: level or point number)
bool ObjectSetInteger(long chartId, const string name, ENUM_OBJECT_PROPERTY_INTEGER property, long value);
bool ObjectSetInteger(long chartId, const string name, ENUM_OBJECT_PROPERTY_INTEGER property, int modifier, long value);

// Returns an integer object property
long ObjectGetInteger(long chartId, const string name, ENUM_OBJECT_PROPERTY_INTEGER property, int modifier = 0);
bool ObjectGetInteger(long chartId, const string name, ENUM_OBJECT_PROPERTY_INTEGER property, int modifier, long &value);

// Sets a double object property
bool ObjectSetDouble(long chartId, const string name, ENUM_OBJECT_PROPERTY_DOUBLE property, double value);
bool ObjectSetDouble(long chartId, const string name, ENUM_OBJECT_PROPERTY_DOUBLE property, int modifier, double value);

// Returns a double object property
double ObjectGetDouble(long chartId, const string name, ENUM_OBJECT_PROPERTY_DOUBLE property, int modifier = 0);
bool ObjectGetDouble(long chartId, const string name, ENUM_OBJECT_PROPERTY_DOUBLE property, int modifier, double &value);

// Sets a string object property
bool ObjectSetString(long chartId, const string name, ENUM_OBJECT_PROPERTY_STRING property, const string value);
bool ObjectSetString(long chartId, const string name, ENUM_OBJECT_PROPERTY_STRING property, int modifier, const string value);

// Returns a string object property
string ObjectGetString(long chartId, const string name, ENUM_OBJECT_PROPERTY_STRING property, int modifier = 0);
bool ObjectGetString(long chartId, const string name, ENUM_OBJECT_PROPERTY_STRING property, int modifier, string &value);

// Moves an anchor point of an object
bool ObjectMove(long chartId, const string name, int index, datetime time, double price);

// Price of an object line at the given time
double ObjectGetValueByTime(long chartId, const string name, datetime time, int line);

// Time of an object line at the given price
datetime ObjectGetTimeByValue(long chartId, const string name, double value, int line);

//+------------------------------------------------------------------+
//| 5.9 Interactive events on charts                                 |
//+------------------------------------------------------------------+

// Converts a virtual key code to a Unicode character
short TranslateKey(int key);

// Generates a custom chart event (id = CHARTEVENT_CUSTOM + customEventId)
bool EventChartCustom(long chartId, ushort customEventId, long lparam, double dparam, string sparam);

//+------------------------------------------------------------------+
//| 6.1 Financial instruments and Market Watch                       |
//+------------------------------------------------------------------+

// Number of all symbols or of symbols in Market Watch
int SymbolsTotal(bool selected);

// Symbol name by index (all or Market Watch)
string SymbolName(int index, bool selected);

// Adds a symbol to or removes it from Market Watch
bool SymbolSelect(const string name, bool select);

// Checks whether a symbol exists and whether it is custom
bool SymbolExist(const string name, bool &isCustom);

// Checks whether symbol data is synchronized with the server
bool SymbolIsSynchronized(const string name);

// Gets the last tick of a symbol
bool SymbolInfoTick(const string symbol, MqlTick &tick);

// Gets the start and end of a quoting session for a day of week
bool SymbolInfoSessionQuote(const string symbol, ENUM_DAY_OF_WEEK dayOfWeek, uint sessionIndex, datetime &from, datetime &to);

// Gets the start and end of a trading session for a day of week
bool SymbolInfoSessionTrade(const string symbol, ENUM_DAY_OF_WEEK dayOfWeek, uint sessionIndex, datetime &from, datetime &to);

// Gets initial and maintenance margin rates for an order type
bool SymbolInfoMarginRate(const string symbol, ENUM_ORDER_TYPE orderType, double &initial, double &maintenance);

// Returns an integer symbol property
long SymbolInfoInteger(const string symbol, ENUM_SYMBOL_INFO_INTEGER property);
bool SymbolInfoInteger(const string symbol, ENUM_SYMBOL_INFO_INTEGER property, long &value);

// Returns a double symbol property
double SymbolInfoDouble(const string symbol, ENUM_SYMBOL_INFO_DOUBLE property);
bool SymbolInfoDouble(const string symbol, ENUM_SYMBOL_INFO_DOUBLE property, double &value);

// Returns a string symbol property
string SymbolInfoString(const string symbol, ENUM_SYMBOL_INFO_STRING property);
bool SymbolInfoString(const string symbol, ENUM_SYMBOL_INFO_STRING property, string &value);

//+------------------------------------------------------------------+
//| 6.2 Depth of Market                                              |
//+------------------------------------------------------------------+

// Subscribes to Depth of Market (OnBookEvent) for a symbol
bool MarketBookAdd(const string symbol);

// Unsubscribes from Depth of Market for a symbol
bool MarketBookRelease(const string symbol);

// Gets the current Depth of Market as an MqlBookInfo array
bool MarketBookGet(string symbol, MqlBookInfo &book[]);

//+------------------------------------------------------------------+
//| 6.3 Trading account information                                  |
//+------------------------------------------------------------------+

// Returns a double account property
double AccountInfoDouble(ENUM_ACCOUNT_INFO_DOUBLE property);

// Returns an integer account property
long AccountInfoInteger(ENUM_ACCOUNT_INFO_INTEGER property);

// Returns a string account property
string AccountInfoString(ENUM_ACCOUNT_INFO_STRING property);

//+------------------------------------------------------------------+
//| 6.4 Creating Expert Advisors                                     |
//+------------------------------------------------------------------+

// Calculates the margin required for an order in the account currency
bool OrderCalcMargin(ENUM_ORDER_TYPE action, const string symbol, double volume, double price, double &margin);

// Calculates the profit of an operation in the account currency
bool OrderCalcProfit(ENUM_ORDER_TYPE action, const string symbol, double volume, double openPrice, double closePrice, double &profit);

// Checks a trade request without sending it
bool OrderCheck(const MqlTradeRequest &request, MqlTradeCheckResult &result);

// Sends a trade request synchronously
bool OrderSend(const MqlTradeRequest &request, MqlTradeResult &result);

// Sends a trade request asynchronously (result comes in OnTradeTransaction)
bool OrderSendAsync(const MqlTradeRequest &request, MqlTradeResult &result);

// Number of active (pending) orders
int OrdersTotal();

// Ticket of an active order by index (also selects it)
ulong OrderGetTicket(uint index);

// Selects an active order by ticket
bool OrderSelect(ulong ticket);

// Integer property of the selected order
long OrderGetInteger(ENUM_ORDER_PROPERTY_INTEGER property);
bool OrderGetInteger(ENUM_ORDER_PROPERTY_INTEGER property, long &value);

// Double property of the selected order
double OrderGetDouble(ENUM_ORDER_PROPERTY_DOUBLE property);
bool OrderGetDouble(ENUM_ORDER_PROPERTY_DOUBLE property, double &value);

// String property of the selected order
string OrderGetString(ENUM_ORDER_PROPERTY_STRING property);
bool OrderGetString(ENUM_ORDER_PROPERTY_STRING property, string &value);

// Number of open positions
int PositionsTotal();

// Symbol of a position by index (also selects it)
string PositionGetSymbol(int index);

// Ticket of a position by index (also selects it)
ulong PositionGetTicket(int index);

// Selects a position by symbol (netting accounts)
bool PositionSelect(const string symbol);

// Selects a position by ticket
bool PositionSelectByTicket(ulong ticket);

// Integer property of the selected position
long PositionGetInteger(ENUM_POSITION_PROPERTY_INTEGER property);
bool PositionGetInteger(ENUM_POSITION_PROPERTY_INTEGER property, long &value);

// Double property of the selected position
double PositionGetDouble(ENUM_POSITION_PROPERTY_DOUBLE property);
bool PositionGetDouble(ENUM_POSITION_PROPERTY_DOUBLE property, double &value);

// String property of the selected position
string PositionGetString(ENUM_POSITION_PROPERTY_STRING property);
bool PositionGetString(ENUM_POSITION_PROPERTY_STRING property, string &value);

// Requests the history of orders and deals in a time range
bool HistorySelect(datetime from, datetime to);

// Requests the history of orders and deals of one position
bool HistorySelectByPosition(ulong positionID);

// Selects a historical order by ticket
bool HistoryOrderSelect(ulong ticket);

// Selects a deal by ticket
bool HistoryDealSelect(ulong ticket);

// Number of orders in the selected history
int HistoryOrdersTotal();

// Ticket of a historical order by index
ulong HistoryOrderGetTicket(int index);

// Number of deals in the selected history
int HistoryDealsTotal();

// Ticket of a deal by index
ulong HistoryDealGetTicket(int index);

// Integer property of a historical order
long HistoryOrderGetInteger(ulong ticket, ENUM_ORDER_PROPERTY_INTEGER property);
bool HistoryOrderGetInteger(ulong ticket, ENUM_ORDER_PROPERTY_INTEGER property, long &value);

// Double property of a historical order
double HistoryOrderGetDouble(ulong ticket, ENUM_ORDER_PROPERTY_DOUBLE property);
bool HistoryOrderGetDouble(ulong ticket, ENUM_ORDER_PROPERTY_DOUBLE property, double &value);

// String property of a historical order
string HistoryOrderGetString(ulong ticket, ENUM_ORDER_PROPERTY_STRING property);
bool HistoryOrderGetString(ulong ticket, ENUM_ORDER_PROPERTY_STRING property, string &value);

// Integer property of a deal
long HistoryDealGetInteger(ulong ticket, ENUM_DEAL_PROPERTY_INTEGER property);
bool HistoryDealGetInteger(ulong ticket, ENUM_DEAL_PROPERTY_INTEGER property, long &value);

// Double property of a deal
double HistoryDealGetDouble(ulong ticket, ENUM_DEAL_PROPERTY_DOUBLE property);
bool HistoryDealGetDouble(ulong ticket, ENUM_DEAL_PROPERTY_DOUBLE property, double &value);

// String property of a deal
string HistoryDealGetString(ulong ticket, ENUM_DEAL_PROPERTY_STRING property);
bool HistoryDealGetString(ulong ticket, ENUM_DEAL_PROPERTY_STRING property, string &value);

//+------------------------------------------------------------------+
//| 6.5 Testing and optimization of Expert Advisors                  |
//+------------------------------------------------------------------+

// Returns a statistical result of the test
double TesterStatistics(ENUM_STATISTICS statistic);

// Reads the optimization range of an input parameter (integer form)
bool ParameterGetRange(const string name, bool &enable, long &value, long &start, long &step, long &stop);

// Reads the optimization range of an input parameter (double form)
bool ParameterGetRange(const string name, bool &enable, double &value, double &start, double &step, double &stop);

// Sets the optimization range of an input parameter (in OnTesterInit)
bool ParameterSetRange(const string name, bool enable, long value, long start, long step, long stop);
bool ParameterSetRange(const string name, bool enable, double value, double start, double step, double stop);

// Sends a data frame from an agent to the terminal (file or array)
bool FrameAdd(const string name, ulong id, double value, const string filename);
bool FrameAdd(const string name, ulong id, double value, const void &data[]);

// Moves the frame reading pointer to the beginning
bool FrameFirst();

// Sets the frame filter by name and ID
bool FrameFilter(const string name, ulong id);

// Reads the next frame
bool FrameNext(ulong &pass, string &name, ulong &id, double &value);
bool FrameNext(ulong &pass, string &name, ulong &id, double &value, void &data[]);

// Gets input parameters of a pass as "name=value" strings
bool FrameInputs(ulong pass, string &parameters[], uint &count);

// Hides indicators created by the EA in the visual test chart
void TesterHideIndicators(bool hide);

// Emulates a deposit in the tester
bool TesterDeposit(double money);

// Emulates a withdrawal in the tester
bool TesterWithdrawal(double money);

// Stops the test early
void TesterStop();

//+------------------------------------------------------------------+
//| 7.1 Resources                                                    |
//+------------------------------------------------------------------+

// Creates a dynamic resource from a file
bool ResourceCreate(const string resource, const string filepath);

// Creates a dynamic image resource from a pixel array
bool ResourceCreate(const string resource, const uint &data[], uint img_width, uint img_height, uint data_xoffset, uint data_yoffset, uint data_width, ENUM_COLOR_FORMAT color_format);

// Deletes a dynamic resource
bool ResourceFree(const string resource);

// Reads image resource pixels into an array
bool ResourceReadImage(const string resource, uint &data[], uint &width, uint &height);

// Saves a resource to a file
bool ResourceSave(const string resource, const string filename);

// Sets the font for TextOut (flags: ENUM_FONT_FLAGS | ENUM_FONT_WEIGHTS; orientation in 1/10 degree)
bool TextSetFont(const string name, int size, uint flags, int orientation = 0);

// Gets the size of a text in pixels with the current font
bool TextGetSize(const string text, uint &width, uint &height);

// Draws text into a pixel buffer (anchor: ENUM_TEXT_ANCHOR flags)
bool TextOut(const string text, int x, int y, uint anchor, uint &data[], uint width, uint height, uint color, ENUM_COLOR_FORMAT color_format);

//+------------------------------------------------------------------+
//| 7.2 Custom symbols                                               |
//+------------------------------------------------------------------+

// Creates a custom symbol in a path, optionally copying properties of an origin
bool CustomSymbolCreate(const string name, const string path = "", const string origin = NULL);

// Deletes a custom symbol
bool CustomSymbolDelete(const string name);

// Sets an integer property of a custom symbol
bool CustomSymbolSetInteger(const string name, ENUM_SYMBOL_INFO_INTEGER property, long value);

// Sets a double property of a custom symbol
bool CustomSymbolSetDouble(const string name, ENUM_SYMBOL_INFO_DOUBLE property, double value);

// Sets a string property of a custom symbol
bool CustomSymbolSetString(const string name, ENUM_SYMBOL_INFO_STRING property, string value);

// Sets margin rates of a custom symbol for an order type
bool CustomSymbolSetMarginRate(const string name, ENUM_ORDER_TYPE orderType, double initial, double maintenance);

// Sets a quoting session of a custom symbol
bool CustomSymbolSetSessionQuote(const string name, ENUM_DAY_OF_WEEK dayOfWeek, uint sessionIndex, datetime from, datetime to);

// Sets a trading session of a custom symbol
bool CustomSymbolSetSessionTrade(const string name, ENUM_DAY_OF_WEEK dayOfWeek, uint sessionIndex, datetime from, datetime to);

// Adds or updates bars of a custom symbol
int CustomRatesUpdate(const string symbol, const MqlRates &rates[], uint count = WHOLE_ARRAY);

// Replaces bars of a custom symbol in a time range
int CustomRatesReplace(const string symbol, datetime from, datetime to, const MqlRates &rates[], uint count = WHOLE_ARRAY);

// Deletes bars of a custom symbol in a time range
int CustomRatesDelete(const string symbol, datetime from, datetime to);

// Adds ticks to a custom symbol (in Market Watch)
int CustomTicksAdd(const string symbol, const MqlTick &ticks[], uint count = WHOLE_ARRAY);

// Replaces ticks of a custom symbol in a time range (ms)
int CustomTicksReplace(const string symbol, long from_msc, long to_msc, const MqlTick &ticks[], uint count = WHOLE_ARRAY);

// Deletes ticks of a custom symbol in a time range (ms)
int CustomTicksDelete(const string symbol, long from_msc, long to_msc);

// Sends a Depth of Market state for a custom symbol
int CustomBookAdd(const string symbol, const MqlBookInfo &books[], uint count = WHOLE_ARRAY);

//+------------------------------------------------------------------+
//| 7.3 Economic calendar                                            |
//+------------------------------------------------------------------+

// Gets the list of calendar countries
int CalendarCountries(MqlCalendarCountry &countries[]);

// Gets a country by ID
bool CalendarCountryById(const long id, MqlCalendarCountry &country);

// Gets event types of a country (ISO 3166-1 alpha-2 code)
int CalendarEventByCountry(const string country, MqlCalendarEvent &events[]);

// Gets event types by currency
int CalendarEventByCurrency(const string currency, MqlCalendarEvent &events[]);

// Gets an event type by ID
bool CalendarEventById(ulong id, MqlCalendarEvent &event);

// Gets event records in a time range, filtered by country and currency
int CalendarValueHistory(MqlCalendarValue &values[], datetime from, datetime to = 0, const string country = NULL, const string currency = NULL);

// Gets records of one event type in a time range
int CalendarValueHistoryByEvent(ulong id, MqlCalendarValue &values[], datetime from, datetime to = 0);

// Gets an event record by ID
bool CalendarValueById(ulong id, MqlCalendarValue &value);

// Gets records changed since change_id (by country/currency) and updates change_id
int CalendarValueLast(ulong &change_id, MqlCalendarValue &values[], const string country = NULL, const string currency = NULL);

// Gets records of an event type changed since change_id
int CalendarValueLastByEvent(ulong id, ulong &change_id, MqlCalendarValue &values[]);

//+------------------------------------------------------------------+
//| 7.4 Cryptography                                                 |
//+------------------------------------------------------------------+

// Encodes, encrypts, hashes or compresses data
int CryptEncode(ENUM_CRYPT_METHOD method, const uchar &data[], const uchar &key[], uchar &result[]);

// Decodes, decrypts or decompresses data
int CryptDecode(ENUM_CRYPT_METHOD method, const uchar &data[], const uchar &key[], uchar &result[]);

//+------------------------------------------------------------------+
//| 7.5 Network functions                                            |
//+------------------------------------------------------------------+

// Sends a push notification to the MetaQuotes ID set in the terminal
bool SendNotification(const string text);

// Sends an email using the terminal SMTP settings
bool SendMail(const string subject, const string text);

// Sends a file to the FTP server from the terminal settings
bool SendFTP(const string filename, const string path = NULL);

// Sends an HTTP/HTTPS request; returns the HTTP status code or -1
int WebRequest(const string method, const string url, const string cookie, const string referer, int timeout, const char &data[], int size, char &result[], string &response);
int WebRequest(const string method, const string url, const string headers, int timeout, const char &data[], char &result[], string &response);

// Creates a socket; returns its handle
int SocketCreate(uint flags = 0);

// Connects a socket to a server and port
bool SocketConnect(int socket, const string server, uint port, uint timeout);

// Closes a socket
bool SocketClose(const int socket);

// Checks whether a socket is connected
bool SocketIsConnected(const int socket);

// Returns the number of bytes available for reading
uint SocketIsReadable(const int socket);

// Checks whether data can be written to a socket
bool SocketIsWritable(const int socket);

// Sets send and receive timeouts of a socket, ms
bool SocketTimeouts(int socket, uint timeout_send, uint timeout_receive);

// Reads data from an insecure socket
int SocketRead(int socket, uchar &buffer[], uint maxlen, uint timeout);

// Writes data to an insecure socket
int SocketSend(int socket, const uchar &buffer[], uint maxlen);

// Starts a TLS (secure) connection on a socket
bool SocketTlsHandshake(int socket, const string host);

// Gets the server TLS certificate data
int SocketTlsCertificate(int socket, string &subject, string &issuer, string &serial, string &thumbprint, datetime &expiration);

// Reads data from a TLS socket (waits for data up to timeout)
int SocketTlsRead(int socket, uchar &buffer[], uint maxlen);

// Reads all currently available data from a TLS socket
int SocketTlsReadAvailable(int socket, uchar &buffer[], const uint maxlen);

// Writes data to a TLS socket
int SocketTlsSend(int socket, const uchar &buffer[], uint bufferlen);

//+------------------------------------------------------------------+
//| 7.6 SQLite database                                              |
//+------------------------------------------------------------------+

// Opens or creates a database (flags: ENUM_DATABASE_OPEN_FLAGS); returns a handle
int DatabaseOpen(const string filename, uint flags);

// Closes a database
void DatabaseClose(int database);

// Executes an SQL query without results
bool DatabaseExecute(int database, const string sql);

// Checks whether a table exists
bool DatabaseTableExists(int database, const string table);

// Prepares an SQL query (optionally with formatted arguments); returns a request handle
int DatabasePrepare(int database, const string sql, ...);

// Resets a prepared request for re-execution
bool DatabaseReset(int request);

// Deletes a prepared request
void DatabaseFinalize(int request);

// Binds a value to a request parameter
template<typename T> bool DatabaseBind(int request, int index, T value);

// Binds an array to a request parameter
template<typename T> bool DatabaseBindArray(int request, int index, T &array[]);

// Moves to the next record of a request result
bool DatabaseRead(int request);

// Moves to the next record and reads it into a structure
bool DatabaseReadBind(int request, void &object);

// Number of columns in a request result
int DatabaseColumnsCount(int request);

// Name of a column
bool DatabaseColumnName(int request, int column, string &name);

// Type of a column value
ENUM_DATABASE_FIELD_TYPE DatabaseColumnType(int request, int column);

// Size of a column value in bytes
int DatabaseColumnSize(int request, int column);

// Reads a column value as a string
bool DatabaseColumnText(int request, int column, string &value);

// Reads a column value as int
bool DatabaseColumnInteger(int request, int column, int &value);

// Reads a column value as long
bool DatabaseColumnLong(int request, int column, long &value);

// Reads a column value as double
bool DatabaseColumnDouble(int request, int column, double &value);

// Reads a column value as an array (BLOB)
bool DatabaseColumnBlob(int request, int column, void &data[]);

// Begins a transaction
bool DatabaseTransactionBegin(int database);

// Commits a transaction
bool DatabaseTransactionCommit(int database);

// Rolls back a transaction
bool DatabaseTransactionRollback(int database);

// Imports a CSV file (or ZIP with CSV) into a table (flags: ENUM_DATABASE_IMPORT_FLAGS)
long DatabaseImport(int database, const string table, const string filename, uint flags, const string separator, ulong skip_rows, const string comment_chars);

// Exports a table or query result to a CSV file (flags: ENUM_DATABASE_EXPORT_FLAGS)
long DatabaseExport(int database, const string table_or_sql, const string filename, uint flags, const string separator);

// Prints a table or query result to the log (flags: ENUM_DATABASE_PRINT_FLAGS)
long DatabasePrint(int database, const string table_or_sql, uint flags);

//+------------------------------------------------------------------+
//| 7.10 Built-in support for parallel computing: OpenCL             |
//+------------------------------------------------------------------+
// NOTE: The book describes these functions in prose only; prototypes follow the MQL5 documentation.

// Creates an OpenCL context on a device (CL_USE_ANY and others); returns a handle
int CLContextCreate(int device);

// Deletes an OpenCL context
void CLContextFree(int context);

// Compiles an OpenCL program from source; returns a handle
int CLProgramCreate(int context, const string source);
int CLProgramCreate(int context, const string source, string &build_log);

// Deletes an OpenCL program
void CLProgramFree(int program);

// Creates a kernel by the name of a kernel function; returns a handle
int CLKernelCreate(int program, const string kernel_name);

// Deletes a kernel
void CLKernelFree(int kernel);

// Sets a scalar kernel argument
template<typename T> bool CLSetKernelArg(int kernel, uint arg_index, T arg_value);

// Binds a buffer to a kernel argument
bool CLSetKernelArgMem(int kernel, uint arg_index, int cl_mem_handle);

// Creates an OpenCL buffer (flags: CL_MEM_READ_WRITE and others); returns a handle
int CLBufferCreate(int context, uint size, uint flags);

// Deletes an OpenCL buffer
void CLBufferFree(int buffer);

// Writes an array into an OpenCL buffer
uint CLBufferWrite(int buffer, const void &data[], uint buffer_offset = 0, uint data_offset = 0, uint data_count = WHOLE_ARRAY);

// Reads an OpenCL buffer into an array
uint CLBufferRead(int buffer, const void &data[], uint buffer_offset = 0, uint data_offset = 0, uint data_count = WHOLE_ARRAY);

// Runs a kernel (single task or over a work space of 1-3 dimensions)
bool CLExecute(int kernel);
bool CLExecute(int kernel, uint work_dim, const uint &global_work_offset[], const uint &global_work_size[]);
bool CLExecute(int kernel, uint work_dim, const uint &global_work_offset[], const uint &global_work_size[], const uint &local_work_size[]);

#endif // MQL5BOOK_API_MQH
#endif // __MQL5__
//+------------------------------------------------------------------+
