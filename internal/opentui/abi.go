// Package opentui provides a CGo-free Go binding to OpenTUI's native Zig
// rendering, Yoga flexbox layout, input parsing, and clipboard engine
// (ABI version 2, matching /home/macmxrl/code/opentui/packages/native/include/opentui.h).
package opentui

import "fmt"

// NativeVersion is the pinned OpenTUI native release version matching opentui.h.
const NativeVersion = "v0.9.19"

// ContextABIVersion matches OT_CONTEXT_ABI_VERSION.
const ContextABIVersion uint32 = 2

// Status codes (ot_status).
type Status int32

const (
	StatusOK                  Status = 0
	StatusInvalidArgument     Status = -1
	StatusUnsupportedVersion  Status = -2
	StatusOutOfMemory         Status = -3
	StatusWrongThread         Status = -4
	StatusInternalError       Status = -5
	StatusContextBusy         Status = -6
	StatusWrongContext        Status = -7
	StatusWrongKind           Status = -8
	StatusStaleHandle         Status = -9
	StatusWrongSession        Status = -10
	StatusOutputBackpressure  Status = -11
	StatusSessionClosed       Status = -12
	StatusOutputBusy          Status = -13
	StatusStaleOutput         Status = -14
	StatusOutputFailed        Status = -15
	StatusObjectLimit         Status = -16
	StatusRendererAttached    Status = -17
	StatusRendererNotAttached Status = -18
	StatusInvalidPhase        Status = -19
	StatusControlPacketLimit  Status = -20
	StatusLeaseLimit          Status = -21
	StatusLeaseBytesLimit     Status = -22
	StatusStaleLease          Status = -23
	StatusUnsupportedResource Status = -24
	StatusStaleFrame          Status = -25
	StatusLayoutLimit         Status = -26
	StatusFrameBusy           Status = -27
	StatusFrameRequestLimit   Status = -28
)

func (s Status) Error() string {
	switch s {
	case StatusOK:
		return "opentui: ok"
	case StatusInvalidArgument:
		return "opentui: invalid argument"
	case StatusUnsupportedVersion:
		return "opentui: unsupported ABI version"
	case StatusOutOfMemory:
		return "opentui: out of memory"
	case StatusWrongThread:
		return "opentui: wrong thread"
	case StatusInternalError:
		return "opentui: internal error"
	case StatusContextBusy:
		return "opentui: context busy"
	case StatusOutputBackpressure:
		return "opentui: output backpressure"
	case StatusSessionClosed:
		return "opentui: session closed"
	case StatusOutputBusy:
		return "opentui: output busy"
	case StatusOutputFailed:
		return "opentui: output failed"
	case StatusInvalidPhase:
		return "opentui: invalid phase"
	case StatusUnsupportedResource:
		return "opentui: unsupported resource"
	case StatusFrameBusy:
		return "opentui: frame busy"
	default:
		return fmt.Sprintf("opentui: status %d", int32(s))
	}
}

func check(s Status) error {
	if s == StatusOK {
		return nil
	}
	return s
}

// Scene node kinds.
const (
	SceneRoot     uint32 = 0
	SceneBox      uint32 = 1
	SceneText     uint32 = 2
	SceneEditor   uint32 = 5
	SceneTextView uint32 = 7
)

// Text alignment.
const (
	AlignLeft   uint32 = 0
	AlignCenter uint32 = 1
	AlignRight  uint32 = 2
)

// Style groups.
const (
	StyleEnum      uint32 = 0
	StyleFloat     uint32 = 1
	StyleValue     uint32 = 2
	StyleBorder    uint32 = 3
	StyleDimension uint32 = 4
)

// Style flags.
const (
	StyleFlagsNone         uint32 = 0
	StyleDisableFlexShrink uint32 = 1
	StyleContent           uint32 = 2
)

// Style enum kinds.
const (
	StyleEnumDirection      uint32 = 0
	StyleEnumFlexDirection  uint32 = 1
	StyleEnumJustifyContent uint32 = 2
	StyleEnumAlignContent   uint32 = 3
	StyleEnumAlignItems     uint32 = 4
	StyleEnumAlignSelf      uint32 = 5
	StyleEnumPositionType   uint32 = 6
	StyleEnumFlexWrap       uint32 = 7
	StyleEnumOverflow       uint32 = 8
	StyleEnumDisplay        uint32 = 9
	StyleEnumBoxSizing      uint32 = 10
	StyleEnumLayoutMode     uint32 = 11
)

// Style float kinds.
const (
	StyleFloatFlex        uint32 = 0
	StyleFloatFlexGrow    uint32 = 1
	StyleFloatFlexShrink  uint32 = 2
	StyleFloatAspectRatio uint32 = 3
)

// Style value kinds.
const (
	StyleValueWidth     uint32 = 0
	StyleValueHeight    uint32 = 1
	StyleValueMinWidth  uint32 = 2
	StyleValueMinHeight uint32 = 3
	StyleValueMaxWidth  uint32 = 4
	StyleValueMaxHeight uint32 = 5
	StyleValueFlexBasis uint32 = 6
	StyleValueMargin    uint32 = 7
	StyleValuePadding   uint32 = 8
	StyleValuePosition  uint32 = 9
	StyleValueGap       uint32 = 10
)

// Units.
const (
	UnitUndefined uint32 = 0
	UnitPoint     uint32 = 1
	UnitPercent   uint32 = 2
	UnitAuto      uint32 = 3
)

// Edges.
const (
	EdgeNone       uint32 = 0
	EdgeLeft       uint32 = 0
	EdgeTop        uint32 = 1
	EdgeRight      uint32 = 2
	EdgeBottom     uint32 = 3
	EdgeStart      uint32 = 4
	EdgeEnd        uint32 = 5
	EdgeHorizontal uint32 = 6
	EdgeVertical   uint32 = 7
	EdgeAll        uint32 = 8
)

// Gutter kinds for Gap.
const (
	GutterColumn uint32 = 0
	GutterRow    uint32 = 1
	GutterAll    uint32 = 2
)

// Flexbox enums.
const (
	FlexDirectionColumn        uint32 = 0
	FlexDirectionColumnReverse uint32 = 1
	FlexDirectionRow           uint32 = 2
	FlexDirectionRowReverse    uint32 = 3

	JustifyFlexStart    uint32 = 0
	JustifyCenter       uint32 = 1
	JustifyFlexEnd      uint32 = 2
	JustifySpaceBetween uint32 = 3
	JustifySpaceAround  uint32 = 4
	JustifySpaceEvenly  uint32 = 5

	AlignAuto         uint32 = 0
	AlignFlexStart    uint32 = 1
	AlignFlexCenter   uint32 = 2
	AlignFlexEnd      uint32 = 3
	AlignStretch      uint32 = 4
	AlignBaseline     uint32 = 5
	AlignSpaceBetween uint32 = 6
	AlignSpaceAround  uint32 = 7
	AlignSpaceEvenly  uint32 = 8

	PositionStatic   uint32 = 0
	PositionRelative uint32 = 1
	PositionAbsolute uint32 = 2

	FlexWrapNone    uint32 = 0
	FlexWrapWrap    uint32 = 1
	FlexWrapReverse uint32 = 2

	OverflowVisible uint32 = 0
	OverflowHidden  uint32 = 1
	OverflowScroll  uint32 = 2

	DisplayFlex uint32 = 0
	DisplayNone uint32 = 1
)

// Border sides & styles.
const (
	BorderNone   uint32 = 0
	BorderLeft   uint32 = 1
	BorderBottom uint32 = 2
	BorderRight  uint32 = 4
	BorderTop    uint32 = 8
	BorderAll    uint32 = 15

	BorderSingle  uint32 = 0
	BorderDouble  uint32 = 1
	BorderRounded uint32 = 2
	BorderHeavy   uint32 = 3
)

// Box detail flags.
const (
	BoxDetailTitleColor uint32 = 1
	BoxDetailChars      uint32 = 2
)

// Color intent and packed RGBA encoding (uint16_t[4]).
const (
	ColorRGB     uint32 = 0
	ColorIndexed uint32 = 1
	ColorDefault uint32 = 2
	colorShift          = 8
)

// Color is a packed OpenTUI RGBA cell color with color intent metadata.
type Color [4]uint16

// RGB returns an opaque truecolor RGB OpenTUI color.
func RGB(r, g, b uint8) Color {
	return Color{uint16(r), uint16(g), uint16(b), 255}
}

// RGB3 converts an [3]uint8 RGB triplet to an opaque OpenTUI Color.
func RGB3(c [3]uint8) Color {
	return Color{uint16(c[0]), uint16(c[1]), uint16(c[2]), 255}
}

// RGBA returns a truecolor RGBA OpenTUI color.
func RGBA(r, g, b, a uint8) Color {
	return Color{uint16(r), uint16(g), uint16(b), uint16(a)}
}

// Transparent is a fully transparent color.
var Transparent = Color{0, 0, 0, 0}

// DefaultColor asks OpenTUI to use the terminal's default color.
var DefaultColor = Color{255, 255 | (uint16(ColorDefault) << colorShift), 255, 255}

// Text attributes (OT_ATTR_*).
const (
	AttrBold          uint32 = 1
	AttrDim           uint32 = 2
	AttrItalic        uint32 = 4
	AttrUnderline     uint32 = 8
	AttrBlink         uint32 = 16
	AttrInverse       uint32 = 32
	AttrHidden        uint32 = 64
	AttrStrikethrough uint32 = 128
)

// Styled text chunk flags.
const (
	StyledTextForeground uint32 = 1
	StyledTextBackground uint32 = 2
	StyledTextLink       uint32 = 4
)

// Cursor styles.
const (
	CursorStyleBlock     uint32 = 0
	CursorStyleLine      uint32 = 1
	CursorStyleUnderline uint32 = 2
	CursorStyleDefault   uint32 = 3
)

// Cursor update bitmask.
const (
	CursorFieldPosition uint32 = 1
	CursorFieldStyle    uint32 = 2
	CursorFieldBlinking uint32 = 4
	CursorFieldColor    uint32 = 8
)

// Render results.
const (
	RenderPresented uint32 = 0
	RenderPending   uint32 = 1
	RenderSkipped   uint32 = 2
	RenderFailed    uint32 = 3
)

// Session remote mode.
const (
	SessionRemoteAuto   uint32 = 0
	SessionRemoteLocal  uint32 = 1
	SessionRemoteRemote uint32 = 2
)

// Terminal setup flags.
const (
	TerminalControlPacketBytes uint32 = 4096
	TerminalAlternateScreen    uint32 = 1
	TerminalMouse              uint32 = 2
	TerminalMouseMovement      uint32 = 4
	TerminalClearOnClose       uint32 = 8
	TerminalReplySentinel      uint32 = 16
	TerminalSyncAlways         uint32 = 32
	TerminalSyncNever          uint32 = 64
	TerminalHostMultiplexer    uint32 = 128
)

// Kitty keyboard flags.
const (
	KittyDisambiguate     uint32 = 1
	KittyEventTypes       uint32 = 2
	KittyAlternateKeys    uint32 = 4
	KittyAllKeysAsEscapes uint32 = 8
	KittyReportText       uint32 = 16
)

// Session control kinds.
const (
	ControlCapabilityResponse uint32 = 1
	ControlTitle              uint32 = 2
	ControlMouse              uint32 = 3
	ControlKittyKeyboardFlags uint32 = 4
	ControlRestoreModes       uint32 = 5
	ControlCursor             uint32 = 8
	ControlEndReplySentinel   uint32 = 12
)

// Pump status values.
const (
	PumpIdle          uint32 = 0
	PumpAgain         uint32 = 1
	PumpOutputPending uint32 = 2
	PumpWaitUntil     uint32 = 3
	PumpClosed        uint32 = 4
)

// Input event kinds.
const (
	InputKey   uint8 = 1
	InputMouse uint8 = 2
	InputPaste uint8 = 3
	InputFocus uint8 = 4
	InputReply uint8 = 5
)

// Input actions.
const (
	InputKeyPress   uint8 = 1
	InputKeyRepeat  uint8 = 2
	InputKeyRelease uint8 = 3

	InputMouseDown   uint8 = 1
	InputMouseUp     uint8 = 2
	InputMouseMove   uint8 = 3
	InputMouseDrag   uint8 = 4
	InputMouseScroll uint8 = 5

	InputFocusOut uint8 = 0
	InputFocusIn  uint8 = 1
)

// Input modifier bits (Kitty layout).
const (
	ModShift uint8 = 1
	ModAlt   uint8 = 2
	ModCtrl  uint8 = 4
	ModSuper uint8 = 8
)

// Input key flags.
const (
	InputKeyKitty uint8 = 1
	InputKeyTyped uint8 = 4
)

// Input key codes (Unicode scalars + Kitty functional keys).
const (
	KeyEscape    uint32 = 27
	KeyEnter     uint32 = 13
	KeyTab       uint32 = 9
	KeyBackspace uint32 = 127
	KeyInsert    uint32 = 57348
	KeyDelete    uint32 = 57349
	KeyLeft      uint32 = 57350
	KeyRight     uint32 = 57351
	KeyUp        uint32 = 57352
	KeyDown      uint32 = 57353
	KeyPageUp    uint32 = 57354
	KeyPageDown  uint32 = 57355
	KeyHome      uint32 = 57356
	KeyEnd       uint32 = 57357
	KeyF1        uint32 = 57364
	KeyF2        uint32 = 57365
	KeyF3        uint32 = 57366
	KeyF4        uint32 = 57367
	KeyF5        uint32 = 57368
	KeyF6        uint32 = 57369
	KeyF7        uint32 = 57370
	KeyF8        uint32 = 57371
	KeyF9        uint32 = 57372
	KeyF10       uint32 = 57373
	KeyF11       uint32 = 57374
	KeyF12       uint32 = 57375
	KeyKPEnter   uint32 = 57414
)

// Input expect flags.
const (
	InputExpectReplies        uint32 = 1
	InputExpectKittyKeyboard  uint32 = 2
	InputExpectCursorPosition uint32 = 4
	InputExpectSentinel       uint32 = 8
	InputExpectEscapePrefix   uint32 = 16
)

const (
	InputEventsMin       uint32 = 4
	InputPayloadBytesMin uint32 = 4384
)

// Clipboard operation statuses (distinct uint8 domain).
const (
	ClipboardOpPending uint8 = 0
	ClipboardOpRead    uint8 = 1
	ClipboardOpEmpty   uint8 = 2
	ClipboardOpWritten uint8 = 3
	ClipboardOpCleared uint8 = 4
)

// --- Exact C ABI v2 struct layouts (verified against opentui.h via cc) ---

// Handle represents ot_handle (16 bytes).
type Handle struct {
	ContextID  uint64
	Slot       uint32
	Generation uint32
}

// IsValid returns true if the handle is non-zero.
func (h Handle) IsValid() bool {
	return h.ContextID != 0 || h.Slot != 0 || h.Generation != 0
}

type contextOptions struct {
	StructSize     uint32
	ABIVersion     uint32
	Flags          uint32
	ObjectCapacity uint32
	RenderCellsMax uint32
	Reserved       [3]uint32
} // 32 bytes

type contextError struct {
	StructSize uint32
	ABIVersion uint32
	Status     Status
	Reserved   uint32
} // 16 bytes

type sessionOptions struct {
	StructSize      uint32
	ABIVersion      uint32
	ChunkSize       uint32
	SpanCapacity    uint32
	MaxBytes        uint64
	ControlCapacity uint32
	Reserved        uint32
} // 32 bytes

type sessionRendererOptions struct {
	StructSize uint32
	ABIVersion uint32
	Width      uint32
	Height     uint32
	Remote     uint32
	Reserved   uint32
} // 24 bytes

type sessionRendererEnvOptions struct {
	StructSize uint32
	ABIVersion uint32
	Width      uint32
	Height     uint32
	RemoteMode uint32
	EntryCount uint32
	ByteCount  uint32
	Reserved   uint32
} // 32 bytes

type sessionTerminalOptions struct {
	StructSize         uint32
	ABIVersion         uint32
	Flags              uint32
	KittyKeyboardFlags uint32
} // 16 bytes

type sessionControlOptions struct {
	StructSize uint32
	ABIVersion uint32
	Kind       uint32
	Argument   uint32
	Reserved   uint32
} // 20 bytes

type sessionCursorUpdate struct {
	Fields       uint32
	X            int32
	Y            int32
	Visible      uint8
	Style        uint8
	Blinking     uint8
	MousePointer uint8
	Color        [4]uint16
} // 24 bytes

// Capabilities represents ot_session_capabilities (144 bytes).
type Capabilities struct {
	StructSize         uint32
	ABIVersion         uint32
	Flags              uint32
	WidthMethod        uint32
	Multiplexer        uint32
	ImageProtocol      uint32
	OSC52Support       uint32
	KittyKeyboardFlags uint32
	TermNameLen        uint32
	TermVersionLen     uint32
	TermFromXTVersion  uint32
	Reserved           uint32
	TermName           [64]byte
	TermVersion        [32]byte
} // 144 bytes

// PumpResult represents ot_session_pump_result (24 bytes).
type PumpResult struct {
	StructSize uint32
	ABIVersion uint32
	Status     uint32
	Reserved   uint32
	DeadlineNS uint64
} // 24 bytes

// OutputTicket represents ot_output_ticket (32 bytes).
type OutputTicket struct {
	Session   Handle
	RequestID uint64
	ByteCount uint32
	Reserved  uint32
} // 32 bytes

type rawInputEvent struct {
	Kind       uint8
	Action     uint8
	Modifiers  uint8
	Flags      uint8
	Code       uint32
	BaseCode   uint32
	X          uint16
	Y          uint16
	RawOffset  uint32
	RawLen     uint32
	TextOffset uint32
	TextLen    uint32
} // 32 bytes

type inputDrain struct {
	StructSize uint32
	ABIVersion uint32
	Consumed   uint32
	Count      uint32
	PayloadLen uint32
	Discarded  uint32
	DeadlineNS uint64
} // 32 bytes

// PaintOptions represents ot_scene_paint_options (80 bytes).
type PaintOptions struct {
	StructSize         uint32
	ABIVersion         uint32
	ZIndex             int32
	Opacity            float32
	TranslateX         float64
	TranslateY         float64
	BorderSides        uint32
	ShouldFill         uint32
	Background         Color
	BorderColor        Color
	BorderStyle        uint32
	Focusable          uint32
	FocusedBorderColor Color
	Reserved           uint32
} // 80 bytes

// BoxDetails represents ot_scene_box_details (76 bytes).
type BoxDetails struct {
	StructSize           uint32
	ABIVersion           uint32
	TitleAlignment       uint32
	BottomTitleAlignment uint32
	Flags                uint32
	Reserved             uint32
	TitleColor           Color
	BorderCharacters     [11]uint32
} // 76 bytes

// TextOptions represents ot_scene_text_options (80 bytes).
type TextOptions struct {
	StructSize      uint32
	ABIVersion      uint32
	Foreground      Color
	Background      Color
	Attributes      uint32
	WrapMode        uint32
	Truncate        uint32
	FirstLineOffset uint32
	ScrollX         float64
	ScrollY         float64
	TabIndicator    uint32
	TabColorSet     uint32
	TabColor        Color
	TextAlign       uint32
	_               uint32 // match C trailing padding to 80 bytes
} // 80 bytes

type rawStyledTextChunk struct {
	StructSize    uint32
	ABIVersion    uint32
	ByteCount     uint32
	Flags         uint32
	Foreground    Color
	Background    Color
	Attributes    uint32
	Reserved      uint32
	LinkOffset    uint32
	LinkByteCount uint32
} // 48 bytes

// SceneFrameRequest represents ot_scene_frame_request (112 bytes).
type SceneFrameRequest struct {
	StructSize     uint32
	ABIVersion     uint32
	Session        Handle
	Root           Handle
	Node           Handle
	FrameID        uint64
	RequestID      uint64
	LayoutEpoch    uint64
	HookGeneration uint64
	Kind           uint32
	Num            uint32
	Width          uint32
	Height         uint32
	Reserved       [2]uint32
} // 112 bytes

// CursorState represents ot_scene_cursor_state (48 bytes).
type CursorState struct {
	StructSize uint32
	ABIVersion uint32
	X          uint32
	Y          uint32
	Visible    uint32
	Style      uint32
	Blinking   uint32
	Reserved   uint32
	R          float32
	G          float32
	B          float32
	A          float32
} // 48 bytes

// SceneStats represents ot_scene_stats (224 bytes).
type SceneStats struct {
	StructSize             uint32
	ABIVersion             uint32
	LastFrameTime          float64
	AverageFrameTime       float64
	RenderTime             float64
	StdoutWriteTime        float64
	FrameCount             uint64
	CellsUpdated           uint32
	AverageCellsUpdated    uint32
	RenderTimeValid        uint32
	StdoutWriteTimeValid   uint32
	WorkFrameID            uint64
	CandidateVisits        uint64
	PaintVisits            uint64
	ViewPreparations       uint64
	GeometryReads          uint64
	YogaSolves             uint64
	FeedbackOperations     uint64
	VisibilitySteps        uint64
	ViewportChildRefreshes uint64
	OverlapTests           uint64
	MembersPainted         uint64
	MemberCells            uint64
	CellsCleared           uint64
	HitCellsWritten        uint64
	HitCellsCleared        uint64
	HitCellsCompared       uint64
	RowsCompared           uint64
	RowsDiffed             uint64
	FullPathReasons        uint32
	HostRequests           uint32
	LayoutRounds           uint32
	DamageRows             uint32
} // 224 bytes
