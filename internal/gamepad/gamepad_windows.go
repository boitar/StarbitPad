//go:build windows

package gamepad

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"

	"example.com/petit-planet-suite/internal/model"
)

const (
	sdlInitGamepad = 0x00002000

	buttonSouth     = 0
	buttonEast      = 1
	buttonWest      = 2
	buttonNorth     = 3
	buttonBack      = 4
	buttonGuide     = 5
	buttonStart     = 6
	buttonL3        = 7
	buttonR3        = 8
	buttonLB        = 9
	buttonRB        = 10
	buttonDpadUp    = 11
	buttonDpadDown  = 12
	buttonDpadLeft  = 13
	buttonDpadRight = 14
	buttonMisc1     = 15
	buttonPaddleR1  = 16
	buttonPaddleL1  = 17
	buttonPaddleR2  = 18
	buttonPaddleL2  = 19
	buttonTouchpad  = 20
)

var requiredSDLExports = []string{
	"SDL_SetHint", "SDL_Init", "SDL_Quit", "SDL_GetVersion", "SDL_GetError",
	"SDL_PumpEvents", "SDL_GetGamepads", "SDL_free", "SDL_GetGamepadNameForID",
	"SDL_GetGamepadTypeForID", "SDL_GetGamepadVendorForID", "SDL_GetGamepadProductForID",
	"SDL_GetGamepadPlayerIndexForID", "SDL_OpenGamepad", "SDL_GamepadConnected",
	"SDL_CloseGamepad", "SDL_GetGamepadAxis", "SDL_GetGamepadButton",
}

type xinputGamepad struct {
	Buttons      uint16
	LeftTrigger  byte
	RightTrigger byte
	LeftX        int16
	LeftY        int16
	RightX       int16
	RightY       int16
}

type xinputState struct {
	Packet  uint32
	Gamepad xinputGamepad
}

type Snapshot struct {
	Available       bool
	XInputAvailable bool
	Version         string
	Error           string
	XInputError     string
	SDLPath         string
	SDLHIDAPILibUSB bool
	SDLSwitch2      bool
	Devices         []model.Device
}

type actorRequest struct {
	call   func(*sdlRuntime) any
	result chan any
}

type sdlRuntime struct {
	dll             *syscall.LazyDLL
	procs           map[string]*syscall.LazyProc
	getGamepads     func(*int32) *uint32
	getGamepadName  func(uint32) *byte
	getError        func() *byte
	free            func(unsafe.Pointer)
	gamepads        map[uint32]uintptr
	available       bool
	initialized     bool
	version         string
	lastError       string
	dllPath         string
	hasLibUSBHint   bool
	hasSwitch2Hint  bool
	xinput          *syscall.LazyProc
	xinputLoadErr   string
	xinputAttempted bool
}

type Backend struct {
	gate     sync.RWMutex
	closed   bool
	requests chan actorRequest
	stop     chan struct{}
	done     chan struct{}
	ready    chan struct{}
}

func New() *Backend {
	backend := &Backend{
		requests: make(chan actorRequest),
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
		ready:    make(chan struct{}),
	}
	go backend.run()
	<-backend.ready
	return backend
}

func (b *Backend) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(b.done)
	runtimeState := newSDLRuntime()
	close(b.ready)
	for {
		select {
		case request := <-b.requests:
			request.result <- request.call(runtimeState)
		case <-b.stop:
			runtimeState.shutdown()
			return
		}
	}
}

func newSDLRuntime() *sdlRuntime {
	state := &sdlRuntime{gamepads: make(map[uint32]uintptr)}
	executable, err := os.Executable()
	if err != nil {
		state.lastError = "无法定位程序目录：" + err.Error()
		return state
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		state.lastError = "无法定位程序目录：" + err.Error()
		return state
	}
	state.dllPath = filepath.Join(filepath.Dir(executable), "SDL3.dll")
	state.dll = syscall.NewLazyDLL(state.dllPath)
	if err := state.dll.Load(); err != nil {
		state.lastError = "SDL3.dll 加载失败：" + err.Error()
		return state
	}
	state.hasLibUSBHint = dllContainsCString(state.dllPath, "SDL_HIDAPI_LIBUSB")
	state.hasSwitch2Hint = dllContainsCString(state.dllPath, "SDL_JOYSTICK_HIDAPI_SWITCH2")
	state.procs = make(map[string]*syscall.LazyProc, len(requiredSDLExports))
	for _, name := range requiredSDLExports {
		procedure := state.dll.NewProc(name)
		if err := procedure.Find(); err != nil {
			state.lastError = fmt.Sprintf("SDL3.dll 缺少必需导出 %s：%v", name, err)
			return state
		}
		state.procs[name] = procedure
	}
	purego.RegisterFunc(&state.getGamepads, state.procs["SDL_GetGamepads"].Addr())
	purego.RegisterFunc(&state.getGamepadName, state.procs["SDL_GetGamepadNameForID"].Addr())
	purego.RegisterFunc(&state.getError, state.procs["SDL_GetError"].Addr())
	purego.RegisterFunc(&state.free, state.procs["SDL_free"].Addr())
	for _, hint := range [][2]string{
		{"SDL_JOYSTICK_ALLOW_BACKGROUND_EVENTS", "1"},
		{"SDL_JOYSTICK_HIDAPI_PS4", "1"},
		{"SDL_JOYSTICK_HIDAPI_PS5", "1"},
		{"SDL_JOYSTICK_HIDAPI_SWITCH", "1"},
		{"SDL_JOYSTICK_HIDAPI_SWITCH2", "1"},
		{"SDL_GAMECONTROLLER_USE_BUTTON_LABELS", "0"},
	} {
		state.callString("SDL_SetHint", hint[0], hint[1])
	}
	if state.hasLibUSBHint {
		state.callString("SDL_SetHint", "SDL_HIDAPI_LIBUSB", "1")
	}
	initialized, _, _ := state.procs["SDL_Init"].Call(sdlInitGamepad)
	if initialized == 0 {
		state.lastError = state.errorText()
		return state
	}
	state.initialized = true
	state.available = true
	version, _, _ := state.procs["SDL_GetVersion"].Call()
	state.version = fmt.Sprintf("%d.%d.%d", version/1000000, (version/1000)%1000, version%1000)
	return state
}

func dllContainsCString(path, value string) bool {
	contents, err := os.ReadFile(path)
	return err == nil && containsCString(contents, value)
}

func (b *Backend) call(call func(*sdlRuntime) any) (any, bool) {
	b.gate.RLock()
	defer b.gate.RUnlock()
	if b.closed {
		return nil, false
	}
	request := actorRequest{call: call, result: make(chan any, 1)}
	select {
	case b.requests <- request:
	case <-b.done:
		return nil, false
	}
	select {
	case result := <-request.result:
		return result, true
	case <-b.done:
		return nil, false
	}
}

func (b *Backend) Snapshot() Snapshot {
	result, ok := b.call(func(state *sdlRuntime) any {
		return Snapshot{
			Available: state.available, Version: state.version, Error: state.lastError,
			XInputAvailable: state.xinputProcedure() != nil, XInputError: state.xinputLoadErr,
			SDLPath: state.dllPath, SDLHIDAPILibUSB: state.hasLibUSBHint, SDLSwitch2: state.hasSwitch2Hint,
			Devices: state.devices(),
		}
	})
	if !ok {
		return Snapshot{Error: "手柄后端已关闭"}
	}
	return result.(Snapshot)
}

func (b *Backend) Available() bool { return b.Snapshot().Available }
func (b *Backend) Version() string { return b.Snapshot().Version }
func (b *Backend) Error() string   { return b.Snapshot().Error }

func (b *Backend) Close() error {
	b.gate.Lock()
	if !b.closed {
		b.closed = true
		close(b.stop)
	}
	b.gate.Unlock()
	<-b.done
	return nil
}

func (b *Backend) Devices() []model.Device { return b.Snapshot().Devices }

func (b *Backend) Read(id string) (model.GamepadState, bool) {
	result, ok := b.call(func(state *sdlRuntime) any {
		return state.read(id)
	})
	if !ok {
		return model.GamepadState{}, false
	}
	pair := result.(readResult)
	return pair.state, pair.ok
}

type readResult struct {
	state model.GamepadState
	ok    bool
}

func (s *sdlRuntime) devices() []model.Device {
	devices := make([]model.Device, 0, 8)
	presentIDs := make(map[uint32]struct{})
	xinputSlots := make(map[uint32]struct{})
	if s.available {
		s.procs["SDL_PumpEvents"].Call()
		var count int32
		pointer := s.getGamepads(&count)
		if pointer != nil && count > 0 {
			ids := append([]uint32(nil), unsafe.Slice(pointer, int(count))...)
			for _, id := range ids {
				presentIDs[id] = struct{}{}
				if s.gamepads[id] == 0 {
					handle, _, _ := s.procs["SDL_OpenGamepad"].Call(uintptr(id))
					if handle == 0 {
						continue
					}
					s.gamepads[id] = handle
				}
				if !s.gamepadConnected(s.gamepads[id]) {
					continue
				}
				name := cString(s.getGamepadName(id))
				vendor := uint16(callUint32(s.procs["SDL_GetGamepadVendorForID"], id))
				product := uint16(callUint32(s.procs["SDL_GetGamepadProductForID"], id))
				gamepadType := uint32(callUint32(s.procs["SDL_GetGamepadTypeForID"], id))
				ecosystem := classify(name, vendor, product, gamepadType)
				if ecosystem == "xbox" {
					playerIndex, _, _ := s.procs["SDL_GetGamepadPlayerIndexForID"].Call(uintptr(id))
					if slot := int32(playerIndex); slot >= 0 && slot < 4 {
						xinputSlots[uint32(slot)] = struct{}{}
					}
				}
				devices = append(devices, model.Device{ID: fmt.Sprintf("sdl:%d", id), Name: name, Ecosystem: ecosystem})
			}
		}
		if pointer != nil {
			s.free(unsafe.Pointer(pointer))
		}
		s.closeMissingGamepads(presentIDs)
	}
	for _, slot := range s.xinputDeviceSlots() {
		if _, duplicate := xinputSlots[slot]; duplicate {
			continue
		}
		devices = append(devices, model.Device{ID: fmt.Sprintf("xinput:%d", slot), Name: fmt.Sprintf("Xbox / XInput %d", slot+1), Ecosystem: "xbox"})
	}
	return devices
}

func (s *sdlRuntime) closeMissingGamepads(present map[uint32]struct{}) {
	for id, handle := range s.gamepads {
		if _, connected := present[id]; connected && s.gamepadConnected(handle) {
			continue
		}
		s.procs["SDL_CloseGamepad"].Call(handle)
		delete(s.gamepads, id)
	}
}

func (s *sdlRuntime) read(id string) readResult {
	if strings.HasPrefix(id, "xinput:") {
		pad, ok := s.readXInput(strings.TrimPrefix(id, "xinput:"))
		return readResult{state: pad, ok: ok}
	}
	deviceID, err := parseDeviceID(strings.TrimPrefix(id, "sdl:"))
	if err != nil || !strings.HasPrefix(id, "sdl:") || !s.available {
		return readResult{}
	}
	s.procs["SDL_PumpEvents"].Call()
	instance := s.gamepads[deviceID]
	if instance == 0 {
		var count int32
		pointer := s.getGamepads(&count)
		found := false
		if pointer != nil && count > 0 {
			ids := unsafe.Slice(pointer, int(count))
			for _, candidate := range ids {
				if candidate == deviceID {
					found = true
					break
				}
			}
		}
		if pointer != nil {
			s.free(unsafe.Pointer(pointer))
		}
		if !found {
			return readResult{}
		}
		instance, _, _ = s.procs["SDL_OpenGamepad"].Call(uintptr(deviceID))
		if instance == 0 {
			return readResult{}
		}
		s.gamepads[deviceID] = instance
	}
	if !s.gamepadConnected(instance) {
		s.procs["SDL_CloseGamepad"].Call(instance)
		delete(s.gamepads, deviceID)
		return readResult{}
	}
	name := cString(s.getGamepadName(deviceID))
	vendor := uint16(callUint32(s.procs["SDL_GetGamepadVendorForID"], deviceID))
	product := uint16(callUint32(s.procs["SDL_GetGamepadProductForID"], deviceID))
	gamepadType := uint32(callUint32(s.procs["SDL_GetGamepadTypeForID"], deviceID))
	var axes [4]float64
	for index := range axes {
		value, _, _ := s.procs["SDL_GetGamepadAxis"].Call(instance, uintptr(index))
		axes[index] = normalizeSignedAxis(int16(value))
		if index == 1 || index == 3 {
			axes[index] = -axes[index]
		}
	}
	var triggers [2]float64
	for index := range triggers {
		value, _, _ := s.procs["SDL_GetGamepadAxis"].Call(instance, uintptr(index+4))
		triggers[index] = normalizeTriggerAxis(int16(value))
	}
	buttons := map[string]bool{
		"south": s.gamepadButton(instance, buttonSouth), "east": s.gamepadButton(instance, buttonEast),
		"west": s.gamepadButton(instance, buttonWest), "north": s.gamepadButton(instance, buttonNorth),
		"lb": s.gamepadButton(instance, buttonLB), "rb": s.gamepadButton(instance, buttonRB),
		"back": s.gamepadButton(instance, buttonBack), "start": s.gamepadButton(instance, buttonStart),
		"l3": s.gamepadButton(instance, buttonL3), "r3": s.gamepadButton(instance, buttonR3),
		"dpadUp": s.gamepadButton(instance, buttonDpadUp), "dpadDown": s.gamepadButton(instance, buttonDpadDown),
		"dpadLeft": s.gamepadButton(instance, buttonDpadLeft), "dpadRight": s.gamepadButton(instance, buttonDpadRight),
		"guide": s.gamepadButton(instance, buttonGuide), "touchpad": s.gamepadButton(instance, buttonTouchpad),
		"misc1":       s.gamepadButton(instance, buttonMisc1),
		"paddleLeft1": s.gamepadButton(instance, buttonPaddleL1), "paddleRight1": s.gamepadButton(instance, buttonPaddleR1),
		"paddleLeft2": s.gamepadButton(instance, buttonPaddleL2), "paddleRight2": s.gamepadButton(instance, buttonPaddleR2),
	}
	return readResult{
		state: model.GamepadState{ID: id, Name: name, Ecosystem: classify(name, vendor, product, gamepadType), Axes: axes, Triggers: triggers, Buttons: buttons},
		ok:    true,
	}
}

func parseDeviceID(value string) (uint32, error) {
	parsed, err := strconv.ParseUint(value, 10, 32)
	return uint32(parsed), err
}

func (s *sdlRuntime) gamepadConnected(handle uintptr) bool {
	connected, _, _ := s.procs["SDL_GamepadConnected"].Call(handle)
	return connected != 0
}

func (s *sdlRuntime) gamepadButton(handle uintptr, button int) bool {
	pressed, _, _ := s.procs["SDL_GetGamepadButton"].Call(handle, uintptr(button))
	return pressed != 0
}

func (s *sdlRuntime) readXInput(value string) (model.GamepadState, bool) {
	slotValue, err := strconv.ParseUint(value, 10, 32)
	if err != nil || slotValue > 3 {
		return model.GamepadState{}, false
	}
	slot := uint32(slotValue)
	procedure := s.xinputProcedure()
	if procedure == nil {
		return model.GamepadState{}, false
	}
	var state xinputState
	result, _, _ := procedure.Call(uintptr(slot), uintptr(unsafe.Pointer(&state)))
	if result != 0 {
		return model.GamepadState{}, false
	}
	pressed := func(mask uint16) bool { return state.Gamepad.Buttons&mask != 0 }
	return model.GamepadState{
		ID: idForXInput(slot), Name: fmt.Sprintf("Xbox / XInput %d", slot+1), Ecosystem: "xbox",
		Axes: [4]float64{
			normalizeSignedAxis(state.Gamepad.LeftX), -normalizeSignedAxis(state.Gamepad.LeftY),
			normalizeSignedAxis(state.Gamepad.RightX), -normalizeSignedAxis(state.Gamepad.RightY),
		},
		Triggers: [2]float64{float64(state.Gamepad.LeftTrigger) / 255, float64(state.Gamepad.RightTrigger) / 255},
		Buttons: map[string]bool{
			"south": pressed(0x1000), "east": pressed(0x2000), "west": pressed(0x4000), "north": pressed(0x8000),
			"lb": pressed(0x0100), "rb": pressed(0x0200), "back": pressed(0x0020), "start": pressed(0x0010),
			"l3": pressed(0x0040), "r3": pressed(0x0080), "dpadUp": pressed(0x0001), "dpadDown": pressed(0x0002),
			"dpadLeft": pressed(0x0004), "dpadRight": pressed(0x0008),
		},
	}, true
}

func (s *sdlRuntime) xinputDeviceSlots() []uint32 {
	procedure := s.xinputProcedure()
	if procedure == nil {
		return nil
	}
	connected := make([]uint32, 0, 4)
	for slot := uint32(0); slot < 4; slot++ {
		var state xinputState
		result, _, _ := procedure.Call(uintptr(slot), uintptr(unsafe.Pointer(&state)))
		if result == 0 {
			connected = append(connected, slot)
		}
	}
	return connected
}

func (s *sdlRuntime) xinputProcedure() *syscall.LazyProc {
	if s.xinputAttempted {
		return s.xinput
	}
	s.xinputAttempted = true
	for _, name := range []string{"xinput1_4.dll", "xinput1_3.dll", "xinput9_1_0.dll"} {
		dll := syscall.NewLazyDLL(name)
		if err := dll.Load(); err != nil {
			s.xinputLoadErr = err.Error()
			continue
		}
		procedure := dll.NewProc("XInputGetState")
		err := procedure.Find()
		if err == nil {
			s.xinput = procedure
			return procedure
		}
		s.xinputLoadErr = err.Error()
	}
	return nil
}

func idForXInput(slot uint32) string { return fmt.Sprintf("xinput:%d", slot) }

func callUint32(procedure *syscall.LazyProc, value uint32) uintptr {
	result, _, _ := procedure.Call(uintptr(value))
	return result
}

func (s *sdlRuntime) callString(name, first, second string) uintptr {
	firstPointer, _ := syscall.BytePtrFromString(first)
	secondPointer, _ := syscall.BytePtrFromString(second)
	result, _, _ := s.procs[name].Call(uintptr(unsafe.Pointer(firstPointer)), uintptr(unsafe.Pointer(secondPointer)))
	runtime.KeepAlive(firstPointer)
	runtime.KeepAlive(secondPointer)
	return result
}

func (s *sdlRuntime) errorText() string {
	pointer := s.getError()
	if text := cString(pointer); text != "" {
		return text
	}
	return "SDL 初始化失败"
}

func (s *sdlRuntime) shutdown() {
	for id, handle := range s.gamepads {
		s.procs["SDL_CloseGamepad"].Call(handle)
		delete(s.gamepads, id)
	}
	if s.initialized {
		s.procs["SDL_Quit"].Call()
		s.initialized = false
		s.available = false
	}
}

func cString(pointer *byte) string {
	if pointer == nil {
		return ""
	}
	value := unsafe.Pointer(pointer)
	bytes := make([]byte, 0, 64)
	for index := 0; index < 4096; index++ {
		current := *(*byte)(unsafe.Add(value, index))
		if current == 0 {
			break
		}
		bytes = append(bytes, current)
	}
	return string(bytes)
}
