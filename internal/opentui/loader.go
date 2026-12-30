package opentui

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// LibraryFileName returns the shared library filename for the current OS.
func LibraryFileName() string {
	switch runtime.GOOS {
	case "windows":
		return "opentui.dll"
	case "darwin":
		return "libopentui.dylib"
	default:
		return "libopentui.so"
	}
}

// PlatformSlug returns the platform artifact directory name used by OpenTUI.
func PlatformSlug() string {
	arch := runtime.GOARCH
	switch arch {
	case "amd64":
		arch = "x64"
	}
	return fmt.Sprintf("%s-%s", runtime.GOOS, arch)
}

// CandidatePaths lists ordered search paths for the OpenTUI native library.
func CandidatePaths() []string {
	name := LibraryFileName()
	slug := PlatformSlug()
	var paths []string

	// 1. Explicit override
	if dir := os.Getenv("OPENTUI_LIB_DIR"); dir != "" {
		paths = append(paths, filepath.Join(dir, name))
	}

	// 2. Alongside executable
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		paths = append(paths,
			filepath.Join(exeDir, name),
			filepath.Join(exeDir, "lib", name),
			filepath.Join(exeDir, "lib", slug, name),
		)
	}

	// 3. Working directory cache (development builds)
	if cwd, err := os.Getwd(); err == nil {
		paths = append(paths,
			filepath.Join(cwd, ".opentui-cache", slug, name),
			filepath.Join(cwd, "lib", slug, name),
			filepath.Join(cwd, name),
		)
		// Walk up a couple levels for `go test` running inside subpackages.
		cur := cwd
		for i := 0; i < 4; i++ {
			parent := filepath.Dir(cur)
			if parent == cur {
				break
			}
			paths = append(paths, filepath.Join(parent, ".opentui-cache", slug, name))
			cur = parent
		}
	}

	// 4. Local OpenTUI source checkout build output
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths,
			filepath.Join(home, "code", "opentui", "packages", "native", "lib", slug, name),
			filepath.Join(home, "code", "opentui", "packages", "native", "lib", "x86_64-linux-gnu", name),
			filepath.Join(home, "code", "opentui", "packages", "native", "lib", "x86_64-windows-gnu", name),
		)
		// 5. User data directory (installed by install.sh / install.ps1)
		if runtime.GOOS == "windows" {
			if appData := os.Getenv("LOCALAPPDATA"); appData != "" {
				paths = append(paths,
					filepath.Join(appData, "cmdit", name),
					filepath.Join(appData, "cmdit", "lib", name),
				)
			}
		} else {
			if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
				paths = append(paths, filepath.Join(xdg, "cmdit", "lib", name))
			}
			paths = append(paths,
				filepath.Join(home, ".local", "share", "cmdit", "lib", name),
				filepath.Join("/usr/local/lib", name),
				filepath.Join("/usr/lib", name),
			)
		}
	}

	return paths
}

// FindLibrary returns the first existing path to the OpenTUI native library.
func FindLibrary() (string, error) {
	candidates := CandidatePaths()
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("opentui native library %q not found (set OPENTUI_LIB_DIR or run scripts/fetch-opentui; checked %d paths)", LibraryFileName(), len(candidates))
}

// nativeFuncs holds all dynamically bound OpenTUI ABI v2 entry points.
type nativeFuncs struct {
	contextABIVersion func() uint32
	contextCreate     func(opts uintptr, outCtx uintptr) Status
	contextDestroy    func(ctx uintptr) Status
	contextLastError  func(ctx uintptr, outErr uintptr) Status

	sessionCreate          func(ctx uintptr, opts uintptr, outSession uintptr) Status
	sessionAttachRenderer  func(ctx uintptr, session uintptr, opts uintptr) Status
	sessionAttachWithEnv   func(ctx uintptr, session uintptr, opts uintptr, env uintptr) Status
	sessionSetupTerminal   func(ctx uintptr, session uintptr, opts uintptr) Status
	sessionSuspend         func(ctx uintptr, session uintptr) Status
	sessionResume          func(ctx uintptr, session uintptr) Status
	sessionResizeRenderer  func(ctx uintptr, session uintptr, width uint32, height uint32) Status
	sessionControl         func(ctx uintptr, session uintptr, opts uintptr, bytes uintptr, byteCount uint32) Status
	sessionGetCapabilities func(ctx uintptr, session uintptr, outCaps uintptr) Status
	sessionClipboard       func(ctx uintptr, session uintptr, target uint32, bytes uintptr, byteCount uint32, outWritten uintptr) Status
	sessionPump            func(ctx uintptr, session uintptr, nowNS uint64, workBudget uint32, outResult uintptr) Status
	sessionInputFeed       func(ctx uintptr, session uintptr, bytes uintptr, byteCount uint32, nowNS uint64, records uintptr, capacity uint32, payload uintptr, payloadCap uint32, outDrain uintptr) Status
	sessionInputExpect     func(ctx uintptr, session uintptr, flags uint32) Status
	sessionWrite           func(ctx uintptr, session uintptr, bytes uintptr, byteCount uint32) Status
	sessionReadOutput      func(ctx uintptr, session uintptr, bytes uintptr, capacity uint32, outTicket uintptr) Status
	sessionCompleteOutput  func(ctx uintptr, session uintptr, ticket uintptr, success uint32) Status
	sessionClose           func(ctx uintptr, session uintptr) Status
	sessionCancel          func(ctx uintptr, session uintptr) Status
	sessionDestroy         func(ctx uintptr, session uintptr) Status
	terminalFlushInput     func() Status

	sceneCreateNode     func(ctx uintptr, session uintptr, kind uint32, num uint32, outNode uintptr) Status
	sceneDestroyNode    func(ctx uintptr, node uintptr) Status
	sceneMoveNode       func(ctx uintptr, node uintptr, parent uintptr, index uint32) Status
	sceneClearChildren  func(ctx uintptr, node uintptr) Status
	sceneSetStyle       func(ctx uintptr, node uintptr, group uint32, kind uint32, edge uint32, unit uint32, value float32, flags uint32) Status
	sceneSetPaint       func(ctx uintptr, node uintptr, opts uintptr) Status
	sceneSetBoxDetails  func(ctx uintptr, node uintptr, details uintptr, title uintptr, titleLen uint32, bottom uintptr, bottomLen uint32) Status
	sceneSetText        func(ctx uintptr, node uintptr, bytes uintptr, byteCount uint32) Status
	sceneSetStyledText  func(ctx uintptr, node uintptr, bytes uintptr, byteCount uint32, chunks uintptr, chunkCount uint32, urls uintptr, urlLen uint32) Status
	sceneSetTextOptions func(ctx uintptr, node uintptr, opts uintptr) Status
	sceneSetFocus       func(ctx uintptr, node uintptr, focused uint32) Status
	scenePaint          func(ctx uintptr, session uintptr, bg uintptr, useMouse uint32, excludedHitNum uint32, outFrame uintptr) Status
	sceneFrameCommit    func(ctx uintptr, session uintptr, frame uintptr, force uint32, outStatus uintptr) Status
	sceneFrameCancel    func(ctx uintptr, session uintptr, frameID uint64) Status
	sceneHitTest        func(ctx uintptr, session uintptr, x int32, y int32, outNum uintptr) Status
	sceneGetStats       func(ctx uintptr, session uintptr, outStats uintptr) Status
	sceneGetCursorState func(ctx uintptr, session uintptr, outCursor uintptr) Status

	clipboardCreate        func(ctx uintptr, maxOps uint32, maxTransfers uint32, waylandSeat uintptr, seatLen uint32) int32
	clipboardBeginShutdown func(ctx uintptr) uint8
	clipboardPollShutdown  func(ctx uintptr) uint8
	clipboardDestroy       func(ctx uintptr) uint8
	clipboardDrain         func(ctx uintptr) uint8
	clipboardReadStart     func(ctx uintptr, req uintptr, reqLen uint32, selection uint8, maxBytes uint32, maxPixels uint32, maxConv uint32, timeoutMS uint32, outOp uintptr) uint8
	clipboardWriteStart    func(ctx uintptr, text uintptr, textLen uint32, selection uint8, timeoutMS uint32, outOp uintptr) uint8
	clipboardOpPoll        func(ctx uintptr, op uintptr) uint8
	clipboardOpDataLen     func(ctx uintptr, op uintptr, outLen uintptr) uint8
	clipboardOpDataCopy    func(ctx uintptr, op uintptr, outBytes uintptr, cap uint32) uint8
	clipboardOpDestroy     func(ctx uintptr, op uintptr) uint8
}

func bindAll(lib uintptr, fn *nativeFuncs) {
	reg := func(fptr any, name string) {
		registerLibFunc(fptr, lib, name)
	}
	reg(&fn.contextABIVersion, "ot_context_abi_version")
	reg(&fn.contextCreate, "ot_context_create")
	reg(&fn.contextDestroy, "ot_context_destroy")
	reg(&fn.contextLastError, "ot_context_get_last_error")

	reg(&fn.sessionCreate, "ot_session_create")
	reg(&fn.sessionAttachRenderer, "ot_session_attach_renderer")
	reg(&fn.sessionAttachWithEnv, "ot_session_attach_renderer_with_env")
	reg(&fn.sessionSetupTerminal, "ot_session_setup_terminal")
	reg(&fn.sessionSuspend, "ot_session_suspend")
	reg(&fn.sessionResume, "ot_session_resume")
	reg(&fn.sessionResizeRenderer, "ot_session_resize_renderer")
	reg(&fn.sessionControl, "ot_session_control")
	reg(&fn.sessionGetCapabilities, "ot_session_get_capabilities")
	reg(&fn.sessionClipboard, "ot_session_clipboard")
	reg(&fn.sessionPump, "ot_session_pump")
	reg(&fn.sessionInputFeed, "ot_session_input_feed")
	reg(&fn.sessionInputExpect, "ot_session_input_expect")
	reg(&fn.sessionWrite, "ot_session_write")
	reg(&fn.sessionReadOutput, "ot_session_read_output")
	reg(&fn.sessionCompleteOutput, "ot_session_complete_output")
	reg(&fn.sessionClose, "ot_session_close")
	reg(&fn.sessionCancel, "ot_session_cancel")
	reg(&fn.sessionDestroy, "ot_session_destroy")
	reg(&fn.terminalFlushInput, "ot_terminal_flush_input")

	reg(&fn.sceneCreateNode, "ot_scene_create_node")
	reg(&fn.sceneDestroyNode, "ot_scene_destroy_node")
	reg(&fn.sceneMoveNode, "ot_scene_move_node")
	reg(&fn.sceneClearChildren, "ot_scene_clear_children")
	reg(&fn.sceneSetStyle, "ot_scene_set_style")
	reg(&fn.sceneSetPaint, "ot_scene_set_paint")
	reg(&fn.sceneSetBoxDetails, "ot_scene_set_box_details")
	reg(&fn.sceneSetText, "ot_scene_set_text")
	reg(&fn.sceneSetStyledText, "ot_scene_set_styled_text")
	reg(&fn.sceneSetTextOptions, "ot_scene_set_text_options")
	reg(&fn.sceneSetFocus, "ot_scene_set_focus")
	reg(&fn.scenePaint, "ot_scene_paint")
	reg(&fn.sceneFrameCommit, "ot_scene_frame_commit")
	reg(&fn.sceneFrameCancel, "ot_scene_frame_cancel")
	reg(&fn.sceneHitTest, "ot_scene_hit_test")
	reg(&fn.sceneGetStats, "ot_scene_get_stats")
	reg(&fn.sceneGetCursorState, "ot_scene_get_cursor_state")

	reg(&fn.clipboardCreate, "ot_clipboard_service_create")
	reg(&fn.clipboardBeginShutdown, "ot_clipboard_service_begin_shutdown")
	reg(&fn.clipboardPollShutdown, "ot_clipboard_service_poll_shutdown")
	reg(&fn.clipboardDestroy, "ot_clipboard_service_destroy")
	reg(&fn.clipboardDrain, "ot_clipboard_service_drain")
	reg(&fn.clipboardReadStart, "ot_clipboard_read_operation_start")
	reg(&fn.clipboardWriteStart, "ot_clipboard_write_operation_start")
	reg(&fn.clipboardOpPoll, "ot_clipboard_operation_poll")
	reg(&fn.clipboardOpDataLen, "ot_clipboard_operation_result_data_length")
	reg(&fn.clipboardOpDataCopy, "ot_clipboard_operation_result_data_copy")
	reg(&fn.clipboardOpDestroy, "ot_clipboard_operation_destroy")
}
