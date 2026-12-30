package opentui

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestABIStructSizes(t *testing.T) {
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Handle", unsafe.Sizeof(Handle{}), 16},
		{"contextOptions", unsafe.Sizeof(contextOptions{}), 32},
		{"contextError", unsafe.Sizeof(contextError{}), 16},
		{"sessionOptions", unsafe.Sizeof(sessionOptions{}), 32},
		{"sessionRendererOptions", unsafe.Sizeof(sessionRendererOptions{}), 24},
		{"sessionRendererEnvOptions", unsafe.Sizeof(sessionRendererEnvOptions{}), 32},
		{"sessionTerminalOptions", unsafe.Sizeof(sessionTerminalOptions{}), 16},
		{"sessionControlOptions", unsafe.Sizeof(sessionControlOptions{}), 20},
		{"sessionCursorUpdate", unsafe.Sizeof(sessionCursorUpdate{}), 24},
		{"Capabilities", unsafe.Sizeof(Capabilities{}), 144},
		{"PumpResult", unsafe.Sizeof(PumpResult{}), 24},
		{"OutputTicket", unsafe.Sizeof(OutputTicket{}), 32},
		{"rawInputEvent", unsafe.Sizeof(rawInputEvent{}), 32},
		{"inputDrain", unsafe.Sizeof(inputDrain{}), 32},
		{"PaintOptions", unsafe.Sizeof(PaintOptions{}), 80},
		{"BoxDetails", unsafe.Sizeof(BoxDetails{}), 76},
		{"TextOptions", unsafe.Sizeof(TextOptions{}), 80},
		{"rawStyledTextChunk", unsafe.Sizeof(rawStyledTextChunk{}), 48},
		{"SceneFrameRequest", unsafe.Sizeof(SceneFrameRequest{}), 112},
		{"CursorState", unsafe.Sizeof(CursorState{}), 48},
		{"SceneStats", unsafe.Sizeof(SceneStats{}), 224},
	}
	for _, tc := range checks {
		if tc.got != tc.want {
			t.Errorf("sizeof(%s) = %d, want %d", tc.name, tc.got, tc.want)
		}
	}
}

func TestHeadlessSceneRenderAndInput(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	lib, err := Load()
	if err != nil {
		t.Skipf("OpenTUI native library unavailable: %v", err)
	}
	if lib.ABIVersion() != ContextABIVersion {
		t.Fatalf("ABI = %d, want %d", lib.ABIVersion(), ContextABIVersion)
	}

	ctx, err := lib.NewContext(1024, 10000)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	defer func() {
		if err := ctx.Destroy(); err != nil {
			t.Errorf("ctx.Destroy: %v", err)
		}
	}()

	sess, err := ctx.NewSession(SessionConfig{})
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	defer func() {
		_ = sess.Cancel()
		if err := sess.Destroy(); err != nil {
			t.Errorf("sess.Destroy: %v", err)
		}
	}()

	if err := sess.AttachRenderer(80, 24, false); err != nil {
		t.Fatalf("AttachRenderer: %v", err)
	}

	root, err := sess.CreateNode(SceneRoot, 0)
	if err != nil {
		t.Fatalf("CreateNode root: %v", err)
	}
	if err := sess.SetFlexDirection(root, FlexDirectionColumn); err != nil {
		t.Fatalf("SetFlexDirection: %v", err)
	}

	box, err := sess.CreateNode(SceneBox, 42)
	if err != nil {
		t.Fatalf("CreateNode box: %v", err)
	}
	_ = sess.SetWidth(box, 40)
	_ = sess.SetHeight(box, 5)
	_ = sess.SetPaint(box, PaintOptions{
		Opacity:     1,
		BorderSides: BorderAll,
		BorderStyle: BorderRounded,
		ShouldFill:  1,
		Background:  RGB(22, 24, 29),
		BorderColor: RGB(245, 169, 79),
	})
	_ = sess.SetBoxTitle(box, "cmdit OpenTUI", AlignLeft, RGB(245, 169, 79), "", AlignLeft)
	_ = sess.MoveNode(box, root, 0)

	txt, err := sess.CreateNode(SceneText, 0)
	if err != nil {
		t.Fatalf("CreateNode text: %v", err)
	}
	_ = sess.SetStyledText(txt, []StyledChunk{
		{Text: "Hello ", FG: RGB(224, 228, 236), HasFG: true, Attributes: AttrBold},
		{Text: "OpenTUI!", FG: RGB(122, 162, 247), HasFG: true, Attributes: AttrItalic},
	})
	_ = sess.MoveNode(txt, box, 0)

	status, err := sess.PaintAndCommit(RGB(17, 19, 23), true, true)
	if err != nil {
		t.Fatalf("PaintAndCommit: %v", err)
	}
	if status != RenderPending && status != RenderPresented {
		t.Fatalf("unexpected render status %d", status)
	}

	var out bytes.Buffer
	if err := sess.DrainAll(func(chunk []byte) error {
		out.Write(chunk)
		return nil
	}); err != nil {
		t.Fatalf("DrainAll: %v", err)
	}
	rendered := out.String()
	if !strings.Contains(rendered, "Hello") || !strings.Contains(rendered, "OpenTUI!") || !strings.Contains(rendered, "cmdit OpenTUI") {
		t.Fatalf("rendered ANSI missing expected text; len=%d", len(rendered))
	}

	hit, err := sess.HitTest(5, 2)
	if err != nil {
		t.Fatalf("HitTest: %v", err)
	}
	if hit != 42 {
		t.Errorf("HitTest(5,2) = %d, want 42", hit)
	}

	// Verify native input parser handles Ctrl+S (0x13), text, arrows, and bracketed paste.
	now := uint64(time.Now().UnixNano())
	events, consumed, _, err := sess.FeedInput([]byte{'a', 0x13, '\x1b', '[', 'A'}, now)
	if err != nil {
		t.Fatalf("FeedInput: %v", err)
	}
	if consumed != 5 || len(events) < 3 {
		t.Fatalf("expected 5 bytes consumed and >=3 events, got consumed=%d events=%d", consumed, len(events))
	}
	if events[0].Kind != InputKey || events[0].Text != "a" {
		t.Errorf("event[0] = %+v, want key 'a'", events[0])
	}
	if events[1].Kind != InputKey || events[1].Modifiers&ModCtrl == 0 {
		t.Errorf("event[1] = %+v, want ctrl modifier", events[1])
	}
	if events[2].Kind != InputKey || events[2].Code != KeyUp {
		t.Errorf("event[2] = %+v, want KeyUp", events[2])
	}

	stats, err := sess.Stats()
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if stats.FrameCount < 1 {
		t.Errorf("expected FrameCount >= 1, got %d", stats.FrameCount)
	}
}
