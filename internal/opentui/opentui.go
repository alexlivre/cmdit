package opentui

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"time"
	"unsafe"
)

// Library holds a loaded OpenTUI native library handle and bound functions.
type Library struct {
	Path string
	fn   nativeFuncs
}

// Load locates and loads libopentui.so / opentui.dll / libopentui.dylib and
// verifies that its ABI version matches ContextABIVersion (2).
func Load() (*Library, error) {
	path, err := FindLibrary()
	if err != nil {
		return nil, err
	}
	return LoadPath(path)
}

// LoadPath loads OpenTUI from an explicit shared library path.
func LoadPath(path string) (*Library, error) {
	handle, err := openLibrary(path)
	if err != nil {
		return nil, fmt.Errorf("load opentui library %q: %w", path, err)
	}
	lib := &Library{Path: path}
	bindAll(handle, &lib.fn)
	if abi := lib.fn.contextABIVersion(); abi != ContextABIVersion {
		return nil, fmt.Errorf("opentui ABI mismatch in %q: got %d, want %d", path, abi, ContextABIVersion)
	}
	return lib, nil
}

// ABIVersion returns the loaded native library's ABI version.
func (l *Library) ABIVersion() uint32 {
	return l.fn.contextABIVersion()
}

// FlushTerminalInput discards unread terminal input (tcflush / FlushConsoleInputBuffer).
func (l *Library) FlushTerminalInput() {
	_ = l.fn.terminalFlushInput()
}

// Context owns OpenTUI native resources. All calls must happen on the creating OS thread.
type Context struct {
	lib *Library
	ptr uintptr
}

// NewContext creates a new OpenTUI native context.
func (l *Library) NewContext(objectCapacity, renderCellsMax uint32) (*Context, error) {
	if objectCapacity == 0 {
		objectCapacity = 4096
	}
	if renderCellsMax == 0 {
		renderCellsMax = 250000 // supports up to 500x500 terminals
	}
	opts := contextOptions{
		StructSize:     uint32(unsafe.Sizeof(contextOptions{})),
		ABIVersion:     ContextABIVersion,
		ObjectCapacity: objectCapacity,
		RenderCellsMax: renderCellsMax,
	}
	var ctxPtr uintptr
	s := l.fn.contextCreate(uintptr(unsafe.Pointer(&opts)), uintptr(unsafe.Pointer(&ctxPtr)))
	runtime.KeepAlive(opts)
	if s != StatusOK {
		return nil, s
	}
	return &Context{lib: l, ptr: ctxPtr}, nil
}

// Destroy releases the context and all native allocations.
func (c *Context) Destroy() error {
	if c == nil || c.ptr == 0 {
		return nil
	}
	s := c.lib.fn.contextDestroy(c.ptr)
	if s == StatusOK {
		c.ptr = 0
	}
	return check(s)
}

// LastError returns the most recent owner-thread error recorded by the context.
func (c *Context) LastError() Status {
	if c == nil || c.ptr == 0 {
		return StatusInvalidArgument
	}
	out := contextError{
		StructSize: uint32(unsafe.Sizeof(contextError{})),
		ABIVersion: ContextABIVersion,
	}
	_ = c.lib.fn.contextLastError(c.ptr, uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(out)
	return out.Status
}

// Session represents an attached OpenTUI terminal renderer session and scene host.
type Session struct {
	ctx     *Context
	handle  Handle
	outBuf  []byte
	inRec   []rawInputEvent
	inPay   []byte
	nextNum uint32
}

// SessionConfig configures session memory and control packet reservations.
type SessionConfig struct {
	ChunkSize       uint32
	SpanCapacity    uint32
	MaxBytes        uint64
	ControlCapacity uint32
}

// NewSession creates a transport session bound to the context.
func (c *Context) NewSession(cfg SessionConfig) (*Session, error) {
	if cfg.ChunkSize == 0 {
		cfg.ChunkSize = 16 * 1024
	}
	if cfg.SpanCapacity == 0 {
		cfg.SpanCapacity = 256
	}
	if cfg.ControlCapacity == 0 {
		cfg.ControlCapacity = 8 * 1024
	}
	if cfg.MaxBytes == 0 {
		cfg.MaxBytes = 4 * 1024 * 1024
	}
	opts := sessionOptions{
		StructSize:      uint32(unsafe.Sizeof(sessionOptions{})),
		ABIVersion:      ContextABIVersion,
		ChunkSize:       cfg.ChunkSize,
		SpanCapacity:    cfg.SpanCapacity,
		MaxBytes:        cfg.MaxBytes,
		ControlCapacity: cfg.ControlCapacity,
	}
	var h Handle
	s := c.lib.fn.sessionCreate(c.ptr, uintptr(unsafe.Pointer(&opts)), uintptr(unsafe.Pointer(&h)))
	runtime.KeepAlive(opts)
	if s != StatusOK {
		return nil, s
	}
	return &Session{
		ctx:     c,
		handle:  h,
		outBuf:  make([]byte, 64*1024),
		inRec:   make([]rawInputEvent, 64),
		inPay:   make([]byte, 16*1024),
		nextNum: 1000,
	}, nil
}

// AttachRenderer attaches a native cell renderer with the given dimensions.
func (s *Session) AttachRenderer(width, height uint32, remote bool) error {
	var rem uint32
	if remote {
		rem = 1
	}
	opts := sessionRendererOptions{
		StructSize: uint32(unsafe.Sizeof(sessionRendererOptions{})),
		ABIVersion: ContextABIVersion,
		Width:      width,
		Height:     height,
		Remote:     rem,
	}
	st := s.ctx.lib.fn.sessionAttachRenderer(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), uintptr(unsafe.Pointer(&opts)))
	runtime.KeepAlive(opts)
	return check(st)
}

// AttachRendererWithEnv attaches a renderer passing the host environment map
// for automatic truecolor/SSH/multiplexer/Windows Terminal capability detection.
func (s *Session) AttachRendererWithEnv(width, height uint32, env map[string]string) error {
	var payload []byte
	var count uint32
	for k, v := range env {
		if k == "" || count >= 256 {
			continue
		}
		if len(payload)+8+len(k)+len(v) > 65536 {
			break
		}
		var hdr [8]byte
		binary.LittleEndian.PutUint32(hdr[0:4], uint32(len(k)))
		binary.LittleEndian.PutUint32(hdr[4:8], uint32(len(v)))
		payload = append(payload, hdr[:]...)
		payload = append(payload, k...)
		payload = append(payload, v...)
		count++
	}
	opts := sessionRendererEnvOptions{
		StructSize: uint32(unsafe.Sizeof(sessionRendererEnvOptions{})),
		ABIVersion: ContextABIVersion,
		Width:      width,
		Height:     height,
		RemoteMode: SessionRemoteAuto,
		EntryCount: count,
		ByteCount:  uint32(len(payload)),
	}
	var envPtr uintptr
	if len(payload) > 0 {
		envPtr = uintptr(unsafe.Pointer(&payload[0]))
	}
	st := s.ctx.lib.fn.sessionAttachWithEnv(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), uintptr(unsafe.Pointer(&opts)), envPtr)
	runtime.KeepAlive(opts)
	runtime.KeepAlive(payload)
	return check(st)
}

// SetupTerminal starts alternate screen, mouse, bracketed paste, and capability queries.
func (s *Session) SetupTerminal(flags, kittyFlags uint32) error {
	opts := sessionTerminalOptions{
		StructSize:         uint32(unsafe.Sizeof(sessionTerminalOptions{})),
		ABIVersion:         ContextABIVersion,
		Flags:              flags,
		KittyKeyboardFlags: kittyFlags,
	}
	st := s.ctx.lib.fn.sessionSetupTerminal(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), uintptr(unsafe.Pointer(&opts)))
	runtime.KeepAlive(opts)
	return check(st)
}

// Resize resizes the attached renderer.
func (s *Session) Resize(width, height uint32) error {
	if width == 0 {
		width = 1
	}
	if height == 0 {
		height = 1
	}
	return check(s.ctx.lib.fn.sessionResizeRenderer(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), width, height))
}

// SetTitle updates the terminal window title (OSC 0/2).
func (s *Session) SetTitle(title string) error {
	opts := sessionControlOptions{
		StructSize: uint32(unsafe.Sizeof(sessionControlOptions{})),
		ABIVersion: ContextABIVersion,
		Kind:       ControlTitle,
	}
	b := []byte(title)
	var p uintptr
	if len(b) > 0 {
		p = uintptr(unsafe.Pointer(&b[0]))
	}
	st := s.ctx.lib.fn.sessionControl(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), uintptr(unsafe.Pointer(&opts)), p, uint32(len(b)))
	runtime.KeepAlive(opts)
	runtime.KeepAlive(b)
	return check(st)
}

// SetCursor updates terminal hardware cursor position, visibility, and style.
func (s *Session) SetCursor(x, y int32, visible bool, style uint32, blinking bool, color Color) error {
	var vis, blk uint8
	if visible {
		vis = 1
	}
	if blinking {
		blk = 1
	}
	// OpenTUI cursor coordinates are 1-based and clamped >= 1.
	if x < 1 {
		x = 1
	}
	if y < 1 {
		y = 1
	}
	upd := sessionCursorUpdate{
		Fields:   CursorFieldPosition | CursorFieldStyle | CursorFieldBlinking | CursorFieldColor,
		X:        x,
		Y:        y,
		Visible:  vis,
		Style:    uint8(style),
		Blinking: blk,
		Color:    color,
	}
	opts := sessionControlOptions{
		StructSize: uint32(unsafe.Sizeof(sessionControlOptions{})),
		ABIVersion: ContextABIVersion,
		Kind:       ControlCursor,
	}
	st := s.ctx.lib.fn.sessionControl(
		s.ctx.ptr,
		uintptr(unsafe.Pointer(&s.handle)),
		uintptr(unsafe.Pointer(&opts)),
		uintptr(unsafe.Pointer(&upd)),
		uint32(unsafe.Sizeof(upd)),
	)
	runtime.KeepAlive(opts)
	runtime.KeepAlive(upd)
	return check(st)
}

// SendCapabilityResponse feeds a complete terminal reply (CSI/DCS/OSC/APC) back into OpenTUI.
func (s *Session) SendCapabilityResponse(raw []byte) error {
	if len(raw) == 0 {
		return nil
	}
	opts := sessionControlOptions{
		StructSize: uint32(unsafe.Sizeof(sessionControlOptions{})),
		ABIVersion: ContextABIVersion,
		Kind:       ControlCapabilityResponse,
	}
	st := s.ctx.lib.fn.sessionControl(
		s.ctx.ptr,
		uintptr(unsafe.Pointer(&s.handle)),
		uintptr(unsafe.Pointer(&opts)),
		uintptr(unsafe.Pointer(&raw[0])),
		uint32(len(raw)),
	)
	runtime.KeepAlive(opts)
	runtime.KeepAlive(raw)
	return check(st)
}

// Capabilities queries detected terminal capabilities.
func (s *Session) Capabilities() (Capabilities, error) {
	caps := Capabilities{
		StructSize: uint32(unsafe.Sizeof(Capabilities{})),
		ABIVersion: ContextABIVersion,
	}
	st := s.ctx.lib.fn.sessionGetCapabilities(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), uintptr(unsafe.Pointer(&caps)))
	runtime.KeepAlive(caps)
	return caps, check(st)
}

// WriteClipboardOSC52 writes text to the terminal clipboard via OSC 52.
func (s *Session) WriteClipboardOSC52(text string) (uint32, error) {
	b := []byte(text)
	var p uintptr
	if len(b) > 0 {
		p = uintptr(unsafe.Pointer(&b[0]))
	}
	var written uint32
	st := s.ctx.lib.fn.sessionClipboard(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), 0, p, uint32(len(b)), uintptr(unsafe.Pointer(&written)))
	runtime.KeepAlive(b)
	return written, check(st)
}

// Pump advances terminal lifecycle work without blocking.
func (s *Session) Pump(nowNS uint64, budget uint32) (PumpResult, error) {
	if budget == 0 {
		budget = 16
	}
	out := PumpResult{
		StructSize: uint32(unsafe.Sizeof(PumpResult{})),
		ABIVersion: ContextABIVersion,
	}
	st := s.ctx.lib.fn.sessionPump(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), nowNS, budget, uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(out)
	return out, check(st)
}

// InputEvent is a parsed terminal input event returned by FeedInput.
type InputEvent struct {
	Kind      uint8
	Action    uint8
	Modifiers uint8
	Flags     uint8
	Code      uint32
	BaseCode  uint32
	X         uint16
	Y         uint16
	Raw       []byte
	Text      string
}

// FeedInput feeds raw terminal bytes into OpenTUI's native input parser and
// returns parsed events, bytes consumed, and any partial-unit deadline.
func (s *Session) FeedInput(data []byte, nowNS uint64) ([]InputEvent, int, uint64, error) {
	var dataPtr uintptr
	if len(data) > 0 {
		dataPtr = uintptr(unsafe.Pointer(&data[0]))
	}
	drain := inputDrain{
		StructSize: uint32(unsafe.Sizeof(inputDrain{})),
		ABIVersion: ContextABIVersion,
	}
	st := s.ctx.lib.fn.sessionInputFeed(
		s.ctx.ptr,
		uintptr(unsafe.Pointer(&s.handle)),
		dataPtr,
		uint32(len(data)),
		nowNS,
		uintptr(unsafe.Pointer(&s.inRec[0])),
		uint32(len(s.inRec)),
		uintptr(unsafe.Pointer(&s.inPay[0])),
		uint32(len(s.inPay)),
		uintptr(unsafe.Pointer(&drain)),
	)
	runtime.KeepAlive(data)
	runtime.KeepAlive(s.inRec)
	runtime.KeepAlive(s.inPay)
	if st != StatusOK {
		return nil, 0, 0, st
	}
	events := make([]InputEvent, 0, drain.Count)
	for i := uint32(0); i < drain.Count; i++ {
		r := s.inRec[i]
		ev := InputEvent{
			Kind:      r.Kind,
			Action:    r.Action,
			Modifiers: r.Modifiers,
			Flags:     r.Flags,
			Code:      r.Code,
			BaseCode:  r.BaseCode,
			X:         r.X,
			Y:         r.Y,
		}
		if r.RawLen > 0 && r.RawOffset+r.RawLen <= uint32(len(s.inPay)) {
			rawCopy := make([]byte, r.RawLen)
			copy(rawCopy, s.inPay[r.RawOffset:r.RawOffset+r.RawLen])
			ev.Raw = rawCopy
		}
		if r.TextLen > 0 && r.TextOffset+r.TextLen <= uint32(len(s.inPay)) {
			ev.Text = string(s.inPay[r.TextOffset : r.TextOffset+r.TextLen])
		}
		events = append(events, ev)
	}
	return events, int(drain.Consumed), drain.DeadlineNS, nil
}

// SetInputExpect configures expected replies / Kitty keyboard state.
func (s *Session) SetInputExpect(flags uint32) error {
	return check(s.ctx.lib.fn.sessionInputExpect(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), flags))
}

// ReadOutput copies pending rendered terminal ANSI bytes and returns the ticket.
// If ticket.ByteCount == 0, the queue is empty.
func (s *Session) ReadOutput() ([]byte, OutputTicket, error) {
	var ticket OutputTicket
	st := s.ctx.lib.fn.sessionReadOutput(
		s.ctx.ptr,
		uintptr(unsafe.Pointer(&s.handle)),
		uintptr(unsafe.Pointer(&s.outBuf[0])),
		uint32(len(s.outBuf)),
		uintptr(unsafe.Pointer(&ticket)),
	)
	runtime.KeepAlive(s.outBuf)
	if st != StatusOK {
		return nil, ticket, st
	}
	if ticket.ByteCount == 0 {
		return nil, ticket, nil
	}
	out := make([]byte, ticket.ByteCount)
	copy(out, s.outBuf[:ticket.ByteCount])
	return out, ticket, nil
}

// CompleteOutput acknowledges delivery of a ticket from ReadOutput.
func (s *Session) CompleteOutput(ticket OutputTicket, success bool) error {
	var ok uint32
	if success {
		ok = 1
	}
	st := s.ctx.lib.fn.sessionCompleteOutput(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), uintptr(unsafe.Pointer(&ticket)), ok)
	runtime.KeepAlive(ticket)
	return check(st)
}

// DrainAll invokes writer for every queued output chunk until empty.
func (s *Session) DrainAll(writer func([]byte) error) error {
	for {
		data, ticket, err := s.ReadOutput()
		if err != nil {
			return err
		}
		if ticket.ByteCount == 0 {
			return nil
		}
		werr := writer(data)
		_ = s.CompleteOutput(ticket, werr == nil)
		if werr != nil {
			return werr
		}
	}
}

// Close initiates graceful session shutdown and terminal restoration.
func (s *Session) Close() error {
	return check(s.ctx.lib.fn.sessionClose(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle))))
}

// Cancel forcefully cancels pending output so Destroy can succeed after disconnect.
func (s *Session) Cancel() error {
	return check(s.ctx.lib.fn.sessionCancel(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle))))
}

// Destroy releases the session and all its scene nodes.
func (s *Session) Destroy() error {
	if s == nil || !s.handle.IsValid() {
		return nil
	}
	st := s.ctx.lib.fn.sessionDestroy(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)))
	if st == StatusOK {
		s.handle = Handle{}
	}
	return check(st)
}

// --- Scene graph & Yoga Flexbox ---

// CreateNode creates a scene node (SceneRoot, SceneBox, SceneText).
// num is an immutable nonzero public hit-test identifier (0 auto-assigns a unique ID >= 1000).
func (s *Session) CreateNode(kind uint32, num uint32) (Handle, error) {
	if num == 0 {
		s.nextNum++
		num = s.nextNum
	}
	var node Handle
	st := s.ctx.lib.fn.sceneCreateNode(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), kind, num, uintptr(unsafe.Pointer(&node)))
	return node, check(st)
}

// DestroyNode destroys an individual scene node.
func (s *Session) DestroyNode(node Handle) error {
	return check(s.ctx.lib.fn.sceneDestroyNode(s.ctx.ptr, uintptr(unsafe.Pointer(&node))))
}

// MoveNode attaches node as a child of parent at index. Pass zero Handle to detach.
func (s *Session) MoveNode(node, parent Handle, index uint32) error {
	var parentPtr uintptr
	if parent.IsValid() {
		parentPtr = uintptr(unsafe.Pointer(&parent))
	}
	return check(s.ctx.lib.fn.sceneMoveNode(s.ctx.ptr, uintptr(unsafe.Pointer(&node)), parentPtr, index))
}

// ClearChildren detaches all children of node.
func (s *Session) ClearChildren(node Handle) error {
	return check(s.ctx.lib.fn.sceneClearChildren(s.ctx.ptr, uintptr(unsafe.Pointer(&node))))
}

// SetStyle sets a Yoga flexbox style property on node.
func (s *Session) SetStyle(node Handle, group, kind, edge, unit uint32, value float32) error {
	return check(s.ctx.lib.fn.sceneSetStyle(s.ctx.ptr, uintptr(unsafe.Pointer(&node)), group, kind, edge, unit, value, StyleFlagsNone))
}

// Convenience flexbox setters.
func (s *Session) SetFlexDirection(node Handle, dir uint32) error {
	return s.SetStyle(node, StyleEnum, StyleEnumFlexDirection, EdgeNone, UnitUndefined, float32(dir))
}
func (s *Session) SetJustifyContent(node Handle, j uint32) error {
	return s.SetStyle(node, StyleEnum, StyleEnumJustifyContent, EdgeNone, UnitUndefined, float32(j))
}
func (s *Session) SetAlignItems(node Handle, a uint32) error {
	return s.SetStyle(node, StyleEnum, StyleEnumAlignItems, EdgeNone, UnitUndefined, float32(a))
}
func (s *Session) SetPositionType(node Handle, p uint32) error {
	return s.SetStyle(node, StyleEnum, StyleEnumPositionType, EdgeNone, UnitUndefined, float32(p))
}
func (s *Session) SetOverflow(node Handle, o uint32) error {
	return s.SetStyle(node, StyleEnum, StyleEnumOverflow, EdgeNone, UnitUndefined, float32(o))
}
func (s *Session) SetDisplay(node Handle, d uint32) error {
	return s.SetStyle(node, StyleEnum, StyleEnumDisplay, EdgeNone, UnitUndefined, float32(d))
}
func (s *Session) SetFlexGrow(node Handle, g float32) error {
	return s.SetStyle(node, StyleFloat, StyleFloatFlexGrow, EdgeNone, UnitUndefined, g)
}
func (s *Session) SetFlexShrink(node Handle, sh float32) error {
	return s.SetStyle(node, StyleFloat, StyleFloatFlexShrink, EdgeNone, UnitUndefined, sh)
}
func (s *Session) SetWidth(node Handle, v float32) error {
	return s.SetStyle(node, StyleValue, StyleValueWidth, EdgeNone, UnitPoint, v)
}
func (s *Session) SetWidthPercent(node Handle, v float32) error {
	return s.SetStyle(node, StyleValue, StyleValueWidth, EdgeNone, UnitPercent, v)
}
func (s *Session) SetHeight(node Handle, v float32) error {
	return s.SetStyle(node, StyleValue, StyleValueHeight, EdgeNone, UnitPoint, v)
}
func (s *Session) SetHeightPercent(node Handle, v float32) error {
	return s.SetStyle(node, StyleValue, StyleValueHeight, EdgeNone, UnitPercent, v)
}
func (s *Session) SetMinWidth(node Handle, v float32) error {
	return s.SetStyle(node, StyleValue, StyleValueMinWidth, EdgeNone, UnitPoint, v)
}
func (s *Session) SetMinHeight(node Handle, v float32) error {
	return s.SetStyle(node, StyleValue, StyleValueMinHeight, EdgeNone, UnitPoint, v)
}
func (s *Session) SetPadding(node Handle, edge uint32, v float32) error {
	return s.SetStyle(node, StyleValue, StyleValuePadding, edge, UnitPoint, v)
}
func (s *Session) SetMargin(node Handle, edge uint32, v float32) error {
	return s.SetStyle(node, StyleValue, StyleValueMargin, edge, UnitPoint, v)
}
func (s *Session) SetPosition(node Handle, edge uint32, v float32) error {
	return s.SetStyle(node, StyleValue, StyleValuePosition, edge, UnitPoint, v)
}
func (s *Session) SetGap(node Handle, gutter uint32, v float32) error {
	return s.SetStyle(node, StyleValue, StyleValueGap, gutter, UnitPoint, v)
}

// SetPaint sets background, border, opacity, focus, and z-index properties on a node.
func (s *Session) SetPaint(node Handle, opts PaintOptions) error {
	opts.StructSize = uint32(unsafe.Sizeof(PaintOptions{}))
	opts.ABIVersion = ContextABIVersion
	if opts.Opacity == 0 {
		opts.Opacity = 1
	}
	opts.Reserved = 0
	st := s.ctx.lib.fn.sceneSetPaint(s.ctx.ptr, uintptr(unsafe.Pointer(&node)), uintptr(unsafe.Pointer(&opts)))
	runtime.KeepAlive(opts)
	return check(st)
}

// SetBoxTitle sets a box node's border title and color.
func (s *Session) SetBoxTitle(node Handle, title string, align uint32, color Color, bottomTitle string, bottomAlign uint32) error {
	det := BoxDetails{
		StructSize:           uint32(unsafe.Sizeof(BoxDetails{})),
		ABIVersion:           ContextABIVersion,
		TitleAlignment:       align,
		BottomTitleAlignment: bottomAlign,
		Flags:                BoxDetailTitleColor,
		TitleColor:           color,
	}
	tb := []byte(title)
	bb := []byte(bottomTitle)
	var tp, bp uintptr
	if len(tb) > 0 {
		tp = uintptr(unsafe.Pointer(&tb[0]))
	}
	if len(bb) > 0 {
		bp = uintptr(unsafe.Pointer(&bb[0]))
	}
	st := s.ctx.lib.fn.sceneSetBoxDetails(
		s.ctx.ptr,
		uintptr(unsafe.Pointer(&node)),
		uintptr(unsafe.Pointer(&det)),
		tp, uint32(len(tb)),
		bp, uint32(len(bb)),
	)
	runtime.KeepAlive(det)
	runtime.KeepAlive(tb)
	runtime.KeepAlive(bb)
	return check(st)
}

// SetText sets plain UTF-8 text on a SceneText node.
func (s *Session) SetText(node Handle, text string) error {
	b := []byte(text)
	var p uintptr
	if len(b) > 0 {
		p = uintptr(unsafe.Pointer(&b[0]))
	}
	st := s.ctx.lib.fn.sceneSetText(s.ctx.ptr, uintptr(unsafe.Pointer(&node)), p, uint32(len(b)))
	runtime.KeepAlive(b)
	return check(st)
}

// StyledChunk is a high-level truecolor styled text span for OpenTUI SceneText nodes.
type StyledChunk struct {
	Text       string
	FG         Color
	HasFG      bool
	BG         Color
	HasBG      bool
	Attributes uint32
}

// SetStyledText replaces a SceneText node's content with truecolor styled spans.
func (s *Session) SetStyledText(node Handle, chunks []StyledChunk) error {
	if len(chunks) == 0 {
		return s.SetText(node, "")
	}
	total := 0
	for _, ch := range chunks {
		total += len(ch.Text)
	}
	if total == 0 {
		return s.SetText(node, "")
	}
	bytes := make([]byte, 0, total)
	raw := make([]rawStyledTextChunk, 0, len(chunks))
	chunkSz := uint32(unsafe.Sizeof(rawStyledTextChunk{}))
	for _, ch := range chunks {
		if len(ch.Text) == 0 {
			continue
		}
		bytes = append(bytes, ch.Text...)
		var flags uint32
		var fg, bg Color
		if ch.HasFG {
			flags |= StyledTextForeground
			fg = ch.FG
		}
		if ch.HasBG {
			flags |= StyledTextBackground
			bg = ch.BG
		}
		raw = append(raw, rawStyledTextChunk{
			StructSize: chunkSz,
			ABIVersion: ContextABIVersion,
			ByteCount:  uint32(len(ch.Text)),
			Flags:      flags,
			Foreground: fg,
			Background: bg,
			Attributes: ch.Attributes & 0xFF,
		})
	}
	if len(raw) == 0 {
		return s.SetText(node, "")
	}
	st := s.ctx.lib.fn.sceneSetStyledText(
		s.ctx.ptr,
		uintptr(unsafe.Pointer(&node)),
		uintptr(unsafe.Pointer(&bytes[0])),
		uint32(len(bytes)),
		uintptr(unsafe.Pointer(&raw[0])),
		uint32(len(raw)),
		0, 0,
	)
	runtime.KeepAlive(bytes)
	runtime.KeepAlive(raw)
	return check(st)
}

// SetTextOptions sets foreground/background/attributes/wrap/truncate/scroll/align on a SceneText node.
func (s *Session) SetTextOptions(node Handle, opts TextOptions) error {
	opts.StructSize = uint32(unsafe.Sizeof(TextOptions{}))
	opts.ABIVersion = ContextABIVersion
	st := s.ctx.lib.fn.sceneSetTextOptions(s.ctx.ptr, uintptr(unsafe.Pointer(&node)), uintptr(unsafe.Pointer(&opts)))
	runtime.KeepAlive(opts)
	return check(st)
}

// SetFocus focuses or blurs a scene node (1/0).
func (s *Session) SetFocus(node Handle, focused bool) error {
	var f uint32
	if focused {
		f = 1
	}
	return check(s.ctx.lib.fn.sceneSetFocus(s.ctx.ptr, uintptr(unsafe.Pointer(&node)), f))
}

// Paint prepares a hook-free scene frame draft.
func (s *Session) Paint(bg Color, useMouse bool) (SceneFrameRequest, error) {
	var um uint32
	if useMouse {
		um = 1
	}
	req := SceneFrameRequest{
		StructSize: uint32(unsafe.Sizeof(SceneFrameRequest{})),
		ABIVersion: ContextABIVersion,
	}
	st := s.ctx.lib.fn.scenePaint(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), uintptr(unsafe.Pointer(&bg)), um, 0, uintptr(unsafe.Pointer(&req)))
	runtime.KeepAlive(bg)
	runtime.KeepAlive(req)
	return req, check(st)
}

// CommitFrame submits a painted frame draft for ANSI diff encoding and output.
func (s *Session) CommitFrame(req SceneFrameRequest, force bool) (uint32, error) {
	var f uint32
	if force {
		f = 1
	}
	var outStatus uint32
	st := s.ctx.lib.fn.sceneFrameCommit(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), uintptr(unsafe.Pointer(&req)), f, uintptr(unsafe.Pointer(&outStatus)))
	runtime.KeepAlive(req)
	return outStatus, check(st)
}

// CancelFrame cancels a painted draft if not committed.
func (s *Session) CancelFrame(frameID uint64) error {
	return check(s.ctx.lib.fn.sceneFrameCancel(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), frameID))
}

// PaintAndCommit paints and commits the current scene graph in one step.
func (s *Session) PaintAndCommit(bg Color, useMouse, force bool) (uint32, error) {
	req, err := s.Paint(bg, useMouse)
	if err != nil {
		return RenderFailed, err
	}
	status, err := s.CommitFrame(req, force)
	if err != nil {
		_ = s.CancelFrame(req.FrameID)
		return RenderFailed, err
	}
	return status, nil
}

// HitTest returns the public node number at screen cell (x, y), or 0 if none.
func (s *Session) HitTest(x, y int32) (uint32, error) {
	var num uint32
	st := s.ctx.lib.fn.sceneHitTest(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), x, y, uintptr(unsafe.Pointer(&num)))
	return num, check(st)
}

// Stats queries rendering and damage-tracking statistics.
func (s *Session) Stats() (SceneStats, error) {
	out := SceneStats{
		StructSize: uint32(unsafe.Sizeof(SceneStats{})),
		ABIVersion: ContextABIVersion,
	}
	st := s.ctx.lib.fn.sceneGetStats(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(out)
	return out, check(st)
}

// CursorState returns the renderer's current cursor state.
func (s *Session) CursorState() (CursorState, error) {
	out := CursorState{
		StructSize: uint32(unsafe.Sizeof(CursorState{})),
		ABIVersion: ContextABIVersion,
	}
	st := s.ctx.lib.fn.sceneGetCursorState(s.ctx.ptr, uintptr(unsafe.Pointer(&s.handle)), uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(out)
	return out, check(st)
}

// --- Native Host Clipboard Service ---

// ClipboardService wraps OpenTUI's native host clipboard (Wayland/X11/Win32/Cocoa).
type ClipboardService struct {
	ctx    *Context
	active bool
}

// NewClipboardService initializes the context's native clipboard service.
func (c *Context) NewClipboardService() (*ClipboardService, error) {
	rc := c.lib.fn.clipboardCreate(c.ptr, 4, 4, 0, 0)
	if rc != 0 {
		return nil, fmt.Errorf("opentui clipboard service create failed (%d)", rc)
	}
	return &ClipboardService{ctx: c, active: true}, nil
}

// Write copies UTF-8 text to the native OS clipboard (synchronous bounded poll).
func (cs *ClipboardService) Write(text string, timeout time.Duration) error {
	if cs == nil || !cs.active {
		return fmt.Errorf("clipboard service inactive")
	}
	b := []byte(text)
	var p uintptr
	if len(b) > 0 {
		p = uintptr(unsafe.Pointer(&b[0]))
	}
	ms := uint32(timeout.Milliseconds())
	if ms == 0 {
		ms = 500
	}
	var op Handle
	if rc := cs.ctx.lib.fn.clipboardWriteStart(cs.ctx.ptr, p, uint32(len(b)), 0, ms, uintptr(unsafe.Pointer(&op))); rc != 0 {
		return fmt.Errorf("clipboard write start failed (%d)", rc)
	}
	runtime.KeepAlive(b)
	defer cs.ctx.lib.fn.clipboardOpDestroy(cs.ctx.ptr, uintptr(unsafe.Pointer(&op)))

	deadline := time.Now().Add(timeout + 200*time.Millisecond)
	for time.Now().Before(deadline) {
		_ = cs.ctx.lib.fn.clipboardDrain(cs.ctx.ptr)
		st := cs.ctx.lib.fn.clipboardOpPoll(cs.ctx.ptr, uintptr(unsafe.Pointer(&op)))
		if st == ClipboardOpWritten || st == ClipboardOpCleared {
			return nil
		}
		if st != ClipboardOpPending {
			return fmt.Errorf("clipboard write status %d", st)
		}
		time.Sleep(5 * time.Millisecond)
	}
	return fmt.Errorf("clipboard write timed out")
}

// Read reads UTF-8 text from the native OS clipboard (synchronous bounded poll).
func (cs *ClipboardService) Read(timeout time.Duration) (string, error) {
	if cs == nil || !cs.active {
		return "", fmt.Errorf("clipboard service inactive")
	}
	req := []byte("text/plain;charset=utf-8")
	ms := uint32(timeout.Milliseconds())
	if ms == 0 {
		ms = 500
	}
	var op Handle
	if rc := cs.ctx.lib.fn.clipboardReadStart(
		cs.ctx.ptr,
		uintptr(unsafe.Pointer(&req[0])), uint32(len(req)),
		0, 2*1024*1024, 0, 0, ms,
		uintptr(unsafe.Pointer(&op)),
	); rc != 0 {
		return "", fmt.Errorf("clipboard read start failed (%d)", rc)
	}
	runtime.KeepAlive(req)
	defer cs.ctx.lib.fn.clipboardOpDestroy(cs.ctx.ptr, uintptr(unsafe.Pointer(&op)))

	deadline := time.Now().Add(timeout + 200*time.Millisecond)
	for time.Now().Before(deadline) {
		_ = cs.ctx.lib.fn.clipboardDrain(cs.ctx.ptr)
		st := cs.ctx.lib.fn.clipboardOpPoll(cs.ctx.ptr, uintptr(unsafe.Pointer(&op)))
		if st == ClipboardOpEmpty {
			return "", nil
		}
		if st == ClipboardOpRead {
			var length uint32
			if cs.ctx.lib.fn.clipboardOpDataLen(cs.ctx.ptr, uintptr(unsafe.Pointer(&op)), uintptr(unsafe.Pointer(&length))) != 0 {
				return "", fmt.Errorf("clipboard data length failed")
			}
			if length == 0 {
				return "", nil
			}
			buf := make([]byte, length)
			if cs.ctx.lib.fn.clipboardOpDataCopy(cs.ctx.ptr, uintptr(unsafe.Pointer(&op)), uintptr(unsafe.Pointer(&buf[0])), length) != 0 {
				return "", fmt.Errorf("clipboard data copy failed")
			}
			return string(buf), nil
		}
		if st != ClipboardOpPending {
			return "", fmt.Errorf("clipboard read status %d", st)
		}
		time.Sleep(5 * time.Millisecond)
	}
	return "", fmt.Errorf("clipboard read timed out")
}

// Destroy shuts down and frees the native clipboard service.
func (cs *ClipboardService) Destroy() {
	if cs == nil || !cs.active {
		return
	}
	_ = cs.ctx.lib.fn.clipboardBeginShutdown(cs.ctx.ptr)
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		_ = cs.ctx.lib.fn.clipboardDrain(cs.ctx.ptr)
		if cs.ctx.lib.fn.clipboardPollShutdown(cs.ctx.ptr) == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	_ = cs.ctx.lib.fn.clipboardDestroy(cs.ctx.ptr)
	cs.active = false
}
