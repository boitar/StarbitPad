//go:build windows

package hud

import (
	"runtime"
	"slices"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	wmDestroy   = 0x0002
	wmClose     = 0x0010
	wmBadgeSync = 0x8000 + 17

	wsPopup         = 0x80000000
	wsExTopmost     = 0x00000008
	wsExTransparent = 0x00000020
	wsExToolWindow  = 0x00000080
	wsExLayered     = 0x00080000
	wsExNoActivate  = 0x08000000

	swHide         = 0
	swpNoSize      = 0x0001
	swpNoMove      = 0x0002
	swpNoActivate  = 0x0010
	swpShowWindow  = 0x0040
	ulwAlpha       = 0x00000002
	acSrcOver      = 0x00
	acSrcAlpha     = 0x01
	biRGB          = 0
	dibRGBColors   = 0
	badgeClassName = "StarbitPadBadgeOverlay"
)

var (
	badgeUser32   = syscall.NewLazyDLL("user32.dll")
	badgeGdi32    = syscall.NewLazyDLL("gdi32.dll")
	badgeKernel32 = syscall.NewLazyDLL("kernel32.dll")

	procRegisterClassExW        = badgeUser32.NewProc("RegisterClassExW")
	procCreateWindowExW         = badgeUser32.NewProc("CreateWindowExW")
	procDefWindowProcW          = badgeUser32.NewProc("DefWindowProcW")
	procDestroyWindow           = badgeUser32.NewProc("DestroyWindow")
	procShowWindow              = badgeUser32.NewProc("ShowWindow")
	procSetWindowPos            = badgeUser32.NewProc("SetWindowPos")
	procUpdateLayeredWindow     = badgeUser32.NewProc("UpdateLayeredWindow")
	procGetMessageW             = badgeUser32.NewProc("GetMessageW")
	procTranslateMessage        = badgeUser32.NewProc("TranslateMessage")
	procDispatchMessageW        = badgeUser32.NewProc("DispatchMessageW")
	procPostMessageW            = badgeUser32.NewProc("PostMessageW")
	procPostQuitMessage         = badgeUser32.NewProc("PostQuitMessage")
	procSetThreadDpiAware       = badgeUser32.NewProc("SetThreadDpiAwarenessContext")
	procGetModuleHandleW        = badgeKernel32.NewProc("GetModuleHandleW")
	procBadgeCreateCompatibleDC = badgeGdi32.NewProc("CreateCompatibleDC")
	procBadgeDeleteDC           = badgeGdi32.NewProc("DeleteDC")
	procBadgeCreateDIBSection   = badgeGdi32.NewProc("CreateDIBSection")
	procBadgeSelectObject       = badgeGdi32.NewProc("SelectObject")
	procBadgeDeleteObject       = badgeGdi32.NewProc("DeleteObject")
	procBadgeGdiFlush           = badgeGdi32.NewProc("GdiFlush")

	badgeClassOnce sync.Once
	badgeWndProc   uintptr
	badgeRegistry  sync.Map // hwnd -> *BadgeOverlay
)

type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type winMSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

type winPoint32 struct{ X, Y int32 }
type winSize32 struct{ CX, CY int32 }

type blendFunction struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type dibHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type dibInfo struct {
	Header dibHeader
	Colors [1]uint32
}

// BadgeOverlay manages a transparent, click-through, non-activating Win32
// layered window that paints pixel keycap hints directly beside game buttons.
type BadgeOverlay struct {
	mu      sync.Mutex
	hwnd    uintptr
	desired []BadgeItem
	closed  bool
	ready   chan struct{}
	done    chan struct{}
}

func NewBadgeOverlay() *BadgeOverlay {
	o := &BadgeOverlay{
		ready: make(chan struct{}),
		done:  make(chan struct{}),
	}
	go o.run()
	<-o.ready
	return o
}

func (o *BadgeOverlay) Update(items []BadgeItem) {
	if o == nil {
		return
	}
	o.mu.Lock()
	if o.closed || o.hwnd == 0 || slices.Equal(o.desired, items) {
		o.mu.Unlock()
		return
	}
	o.desired = slices.Clone(items)
	hwnd := o.hwnd
	o.mu.Unlock()
	procPostMessageW.Call(hwnd, wmBadgeSync, 0, 0)
}

func (o *BadgeOverlay) Hide() {
	o.Update(nil)
}

func (o *BadgeOverlay) Close() {
	if o == nil {
		return
	}
	o.mu.Lock()
	if o.closed {
		o.mu.Unlock()
		return
	}
	o.closed = true
	o.desired = nil
	hwnd := o.hwnd
	o.mu.Unlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmClose, 0, 0)
		select {
		case <-o.done:
		case <-time.After(time.Second):
		}
	}
}

func (o *BadgeOverlay) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(o.done)

	// Per-Monitor V2 DPI awareness so UpdateLayeredWindow uses exact physical pixels.
	procSetThreadDpiAware.Call(^uintptr(3))

	inst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString(badgeClassName)
	badgeClassOnce.Do(func() {
		badgeWndProc = syscall.NewCallback(badgeOverlayProc)
		wc := wndClassExW{
			Size:      uint32(unsafe.Sizeof(wndClassExW{})),
			WndProc:   badgeWndProc,
			Instance:  inst,
			ClassName: className,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})

	// Keep WS_EX_TOPMOST alongside WS_EX_LAYERED | WS_EX_TRANSPARENT | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE
	// (matching menu_windows.go) so keycap badges stay visible above borderless fullscreen games while
	// remaining alpha-layered, click-through, excluded from the taskbar/Alt-Tab, and non-activating.
	exStyle := uintptr(wsExTopmost | wsExLayered | wsExTransparent | wsExToolWindow | wsExNoActivate)
	title, _ := syscall.UTF16PtrFromString("StarbitPad Badges")
	hwnd, _, _ := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsPopup,
		0, 0, 1, 1,
		0, 0, inst, 0,
	)
	if hwnd == 0 {
		close(o.ready)
		return
	}
	badgeRegistry.Store(hwnd, o)
	defer badgeRegistry.Delete(hwnd)

	o.mu.Lock()
	o.hwnd = hwnd
	o.mu.Unlock()
	close(o.ready)

	var msg winMSG
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}

	o.mu.Lock()
	o.hwnd = 0
	o.mu.Unlock()
}

func badgeOverlayProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmBadgeSync:
		if raw, ok := badgeRegistry.Load(hwnd); ok {
			raw.(*BadgeOverlay).syncWindow(hwnd)
		}
		return 0
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (o *BadgeOverlay) syncWindow(hwnd uintptr) {
	o.mu.Lock()
	items := slices.Clone(o.desired)
	closed := o.closed
	o.mu.Unlock()
	if closed || len(items) == 0 {
		procShowWindow.Call(hwnd, swHide)
		return
	}
	surface, ok := RenderBadges(items)
	if !ok {
		procShowWindow.Call(hwnd, swHide)
		return
	}
	if !paintLayeredSurface(hwnd, surface) {
		procShowWindow.Call(hwnd, swHide)
	}
}

func paintLayeredSurface(hwnd uintptr, surface BadgeSurface) bool {
	memDC, _, _ := procBadgeCreateCompatibleDC.Call(0)
	if memDC == 0 {
		return false
	}
	defer procBadgeDeleteDC.Call(memDC)

	info := dibInfo{
		Header: dibHeader{
			Size:        uint32(unsafe.Sizeof(dibHeader{})),
			Width:       int32(surface.Width),
			Height:      -int32(surface.Height), // top-down DIB
			Planes:      1,
			BitCount:    32,
			Compression: biRGB,
		},
	}
	var bits unsafe.Pointer
	bitmap, _, _ := procBadgeCreateDIBSection.Call(
		memDC,
		uintptr(unsafe.Pointer(&info)),
		dibRGBColors,
		uintptr(unsafe.Pointer(&bits)),
		0, 0,
	)
	if bitmap == 0 || bits == nil {
		if bitmap != 0 {
			procBadgeDeleteObject.Call(bitmap)
		}
		return false
	}
	defer procBadgeDeleteObject.Call(bitmap)

	prev, _, _ := procBadgeSelectObject.Call(memDC, bitmap)
	if prev == 0 || prev == ^uintptr(0) {
		return false
	}
	defer procBadgeSelectObject.Call(memDC, prev)

	dst := unsafe.Slice((*byte)(bits), len(surface.Pixels))
	copy(dst, surface.Pixels)
	if flushed, _, _ := procBadgeGdiFlush.Call(); flushed == 0 {
		return false
	}

	ptDst := winPoint32{X: int32(surface.X), Y: int32(surface.Y)}
	ptSrc := winPoint32{X: 0, Y: 0}
	size := winSize32{CX: int32(surface.Width), CY: int32(surface.Height)}
	blend := blendFunction{
		BlendOp:             acSrcOver,
		SourceConstantAlpha: 255,
		AlphaFormat:         acSrcAlpha,
	}
	ok, _, _ := procUpdateLayeredWindow.Call(
		hwnd,
		0,
		uintptr(unsafe.Pointer(&ptDst)),
		uintptr(unsafe.Pointer(&size)),
		memDC,
		uintptr(unsafe.Pointer(&ptSrc)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ulwAlpha,
	)
	if ok == 0 {
		return false
	}
	procSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpShowWindow)
	return true
}
