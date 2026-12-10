package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"example.com/petit-planet-suite/internal/ble"
	"example.com/petit-planet-suite/internal/config"
	"example.com/petit-planet-suite/internal/gamepad"
	"example.com/petit-planet-suite/internal/hud"
	"example.com/petit-planet-suite/internal/input"
	"example.com/petit-planet-suite/internal/mapper"
	"example.com/petit-planet-suite/internal/model"
	"example.com/petit-planet-suite/internal/sound"
	"example.com/petit-planet-suite/internal/switchusb"
	"example.com/petit-planet-suite/internal/uinav"
	"github.com/egoist/mygo"
)

//go:embed assets/icons/starbitpad.ico
var appIconICO []byte

var SnapshotChanged = mygo.NewEvent[model.Snapshot]("snapshotChanged")

type Controller struct {
	mu                  sync.RWMutex
	saveMu              sync.Mutex
	engineMu            sync.Mutex
	settings            model.Settings
	state               model.Snapshot
	backend             *gamepad.Backend
	switchUSB           *switchusb.Backend
	ble                 *ble.Controller
	sound               *sound.Player
	engine              *mapper.Engine
	main, hud           *mygo.Window
	menu                *mygo.Window
	badges              *hud.BadgeOverlay
	tray                *mygo.Tray
	windowIconCleanup   func()
	configPath          string
	paused, quitting    bool
	stopped             chan struct{}
	workerDone          chan struct{}
	workerStarted       bool
	navProfiles         uinav.Profiles
	calibrationDeadline time.Time
	calibrationToken    uint64
	noticeToken         uint64
	screenClickBusy     bool
	screenClickCancel   context.CancelFunc
}

func copySettings(s model.Settings) model.Settings {
	layers := make(map[string]map[string]model.Action, len(s.Layers))
	for layer, actions := range s.Layers {
		layers[layer] = maps.Clone(actions)
	}
	s.Layers = layers
	s.QuickMenu.Sectors = slices.Clone(s.QuickMenu.Sectors)
	return s
}

func (c *Controller) Snapshot() model.Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	s := c.state
	s.Settings = copySettings(c.settings)
	s.Gamepad.Buttons = maps.Clone(s.Gamepad.Buttons)
	s.Devices = append([]model.Device{}, s.Devices...)
	s.BLEDevices = append([]model.BLEDevice{}, s.BLEDevices...)
	s.Paused, s.OverlayEnabled = c.paused, c.settings.OverlayEnabled
	s.QuickMenu = c.state.QuickMenu
	if !c.calibrationDeadline.IsZero() {
		s.CalibrationRemaining = max(0, int(time.Until(c.calibrationDeadline).Seconds()+0.999))
	}
	return s
}

func (c *Controller) updateSettings(update func(*model.Settings), release bool) error {
	c.saveMu.Lock()
	defer c.saveMu.Unlock()
	c.mu.RLock()
	s := copySettings(c.settings)
	c.mu.RUnlock()
	update(&s)
	s = config.Normalize(s)
	if err := config.Save(c.configPath, s); err != nil {
		return fmt.Errorf("保存配置失败：%w", err)
	}
	c.engineMu.Lock()
	defer c.engineMu.Unlock()
	if release {
		c.releaseLocked()
	}
	c.mu.Lock()
	previousMapping, currentMapping := c.settings.MappingEnabled && !c.paused, s.MappingEnabled && !c.paused
	c.settings = s
	if c.sound != nil {
		c.sound.SetEnabled(s.SoundEnabled)
	}
	c.mu.Unlock()
	c.playSound(sound.MappingChange(previousMapping, currentMapping))
	return nil
}

func (c *Controller) SetSettings(s model.Settings) error {
	next, err := config.SyncControls(s)
	if err != nil {
		return err
	}
	return c.updateSettings(func(dst *model.Settings) { *dst = copySettings(next) }, true)
}

func (c *Controller) PreviewSettings(s model.Settings) error {
	next, err := config.SyncControls(s)
	if err != nil {
		return err
	}
	c.engineMu.Lock()
	defer c.engineMu.Unlock()
	c.mu.Lock()
	c.settings.CameraMode, c.settings.CameraLevel, c.settings.CursorLevel = next.CameraMode, next.CameraLevel, next.CursorLevel
	c.settings.CameraSensitivity, c.settings.ResponseCurve, c.settings.CursorSpeed = next.CameraSensitivity, next.ResponseCurve, next.CursorSpeed
	c.settings.VerticalScale, c.settings.LeftDeadzone, c.settings.RightDeadzone = next.VerticalScale, next.LeftDeadzone, next.RightDeadzone
	c.settings.TriggerThreshold, c.settings.OverlayOpacity = next.TriggerThreshold, next.OverlayOpacity
	c.settings.QuickMenu.Opacity = next.QuickMenu.Opacity
	c.mu.Unlock()
	return nil
}

func (c *Controller) ApplyPreset(id string) error {
	if _, ok := config.Catalog.Presets[id]; !ok {
		return fmt.Errorf("未知映射预设 %q", id)
	}
	preset := config.Preset(id)
	return c.updateSettings(func(s *model.Settings) {
		s.Profile, s.SelectedEcosystem, s.Layers = preset.Profile, preset.SelectedEcosystem, preset.Layers
	}, true)
}
func (c *Controller) SetLayerAction(layer, button, key, mode string) error {
	return c.updateSettings(func(s *model.Settings) {
		if s.Layers[layer] == nil {
			s.Layers[layer] = map[string]model.Action{}
		}
		s.Layers[layer][button] = model.Action{Key: key, Mode: mode}
	}, true)
}
func (c *Controller) SetSelectedDevice(id string) error {
	return c.updateSettings(func(s *model.Settings) { s.SelectedDevice = id }, true)
}
func (c *Controller) SetMappingEnabled(enabled bool) error {
	return c.updateSettings(func(s *model.Settings) { s.MappingEnabled = enabled }, true)
}

func (c *Controller) playSound(event sound.Event) {
	if c.sound == nil || event == "" {
		return
	}
	c.sound.Play(event)
}
func (c *Controller) SetOverlayEnabled(enabled bool) error {
	return c.updateSettings(func(s *model.Settings) { s.OverlayEnabled = enabled }, false)
}
func (c *Controller) toggleHUD() {
	c.setError(c.updateSettings(func(s *model.Settings) { s.OverlayEnabled = !s.OverlayEnabled }, false))
}
func (c *Controller) SetOverlayOptions(position string, opacity float64, compact bool) error {
	return c.updateSettings(func(s *model.Settings) {
		s.OverlayPosition, s.OverlayOpacity, s.OverlayCompact = position, opacity, compact
	}, false)
}
func (c *Controller) SetQuickMenu(menu model.QuickMenu) error {
	return c.updateSettings(func(s *model.Settings) { s.QuickMenu = menu }, true)
}

func (c *Controller) StartHomeCalibration() {
	c.mu.Lock()
	c.calibrationToken++
	token := c.calibrationToken
	c.calibrationDeadline = time.Now().Add(4 * time.Second)
	c.state.Notice = "请切回游戏，将鼠标停在「返回我家」按钮上（4…）"
	c.mu.Unlock()
	go func() {
		timer := time.NewTimer(4 * time.Second)
		defer timer.Stop()
		<-timer.C
		c.mu.Lock()
		if token != c.calibrationToken {
			c.mu.Unlock()
			return
		}
		c.calibrationDeadline = time.Time{}
		c.mu.Unlock()
		io := input.NativeScreenIO{}
		area, err := io.ForegroundClient()
		if err == nil {
			var x, y int
			x, y, err = io.CursorPosition()
			if err == nil {
				var point model.ScreenPoint
				point, err = input.Calibrate(area, x, y)
				if err == nil {
					err = c.saveHomeCalibration(token, point)
				}
			}
		}
		if err == context.Canceled {
			return
		} else if err != nil {
			c.notify("光标不在游戏窗口内，校准已取消，请重试。")
		} else {
			c.playSound(sound.CalibrateOK)
			c.notify("返回我家位置已校准。")
		}
	}()
}

func (c *Controller) saveHomeCalibration(token uint64, point model.ScreenPoint) error {
	c.saveMu.Lock()
	defer c.saveMu.Unlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if token != c.calibrationToken || c.quitting {
		return context.Canceled
	}
	s := copySettings(c.settings)
	s.QuickMenu = config.SetHomePoint(s.QuickMenu, point)
	if err := config.Save(c.configPath, s); err != nil {
		return err
	}
	c.settings = s
	return nil
}

func (c *Controller) notify(message string) {
	c.mu.Lock()
	c.noticeToken++
	token := c.noticeToken
	c.state.Notice = message
	c.mu.Unlock()
	go func() {
		time.Sleep(4 * time.Second)
		c.mu.Lock()
		if token == c.noticeToken {
			c.state.Notice = ""
		}
		c.mu.Unlock()
	}()
}

func (c *Controller) ClearHomeCalibration() error {
	c.mu.Lock()
	c.calibrationToken++
	c.calibrationDeadline = time.Time{}
	c.mu.Unlock()
	if err := c.updateSettings(func(s *model.Settings) {
		s.QuickMenu = config.SetHomePoint(s.QuickMenu, model.ScreenPoint{})
	}, false); err != nil {
		return err
	}
	c.notify("返回我家校准已清除。")
	return nil
}
func (c *Controller) TogglePaused() bool {
	c.engineMu.Lock()
	defer c.engineMu.Unlock()
	return c.togglePausedLocked()
}

func (c *Controller) togglePausedLocked() bool {
	c.mu.Lock()
	c.paused = !c.paused
	paused := c.paused
	enabled := c.settings.MappingEnabled
	c.mu.Unlock()
	c.releaseLocked()
	c.playSound(sound.MappingChange(enabled && paused, enabled && !paused))
	return paused
}
func (c *Controller) StartBLEScan() error { return c.ble.StartScan() }
func (c *Controller) StopBLEScan() error  { return c.ble.StopScan() }
func (c *Controller) ConnectBLE(address string) error {
	if err := c.ble.Connect(address); err != nil {
		return err
	}
	return c.SetSelectedDevice("switch2-ble")
}
func (c *Controller) DisconnectBLE() error {
	err := c.ble.Disconnect()
	c.engineMu.Lock()
	c.releaseLocked()
	c.engineMu.Unlock()
	return err
}
func (c *Controller) ResetDefaults() error            { return c.SetSettings(config.Defaults()) }
func (c *Controller) DefaultSettings() model.Settings { return config.Defaults() }
func (c *Controller) ExportSettings() (string, error) {
	c.mu.RLock()
	s := c.settings
	c.mu.RUnlock()
	data, err := config.Encode(s)
	return string(data), err
}
func (c *Controller) ImportSettings(data string) error {
	settings, err := config.Decode([]byte(data))
	if err != nil {
		return err
	}
	return c.SetSettings(settings)
}

func (c *Controller) setError(err error) {
	if err == nil {
		return
	}
	c.mu.Lock()
	c.state.LastError = err.Error()
	c.mu.Unlock()
}

func (c *Controller) releaseLocked() {
	if c.screenClickCancel != nil {
		c.screenClickCancel()
	}
	c.engine.ReleaseAll()
	c.setError(input.Flush())
	if c.badges != nil {
		c.badges.Hide()
	}
	c.mu.Lock()
	c.state.QuickMenu = model.QuickMenuState{Selected: -1}
	c.mu.Unlock()
}

func (c *Controller) stop() {
	c.engineMu.Lock()
	defer c.engineMu.Unlock()
	c.mu.Lock()
	if c.quitting {
		c.mu.Unlock()
		return
	}
	c.quitting = true
	c.calibrationToken++
	c.mu.Unlock()
	if c.screenClickCancel != nil {
		c.screenClickCancel()
	}
	close(c.stopped)
	if c.badges != nil {
		c.badges.Hide()
	}
	if c.workerStarted {
		c.engine.ReleaseAll()
		if err := input.FlushWithRetries(8); err != nil {
			c.setError(err)
			log.Printf("退出时仍有待释放输入 %v：%v", input.HeldActions(), err)
		}
	}
}

func overlayVK(key string) int {
	if suffix, ok := strings.CutPrefix(key, "F"); ok {
		if n, err := strconv.Atoi(suffix); err == nil && n >= 1 && n <= 24 {
			return 0x6f + n
		}
	}
	return 0x78
}

func (c *Controller) run() {
	defer close(c.workerDone)
	if err := input.BeginPeriod(); err == nil {
		defer input.EndPeriod()
	} else {
		c.setError(err)
	}
	ticker := time.NewTicker(4 * time.Millisecond)
	defer ticker.Stop()
	var devices []model.Device
	var nextRefresh time.Time
	var overlayWasDown, pauseWasDown bool
	var connectionTracker sound.ConnectionTracker
	var quickMenuWasVisible bool
	previousDevice := ""
	feedbackDevice := ""
	var feedbackUntil time.Time
	stopFeedback := func() {
		if feedbackDevice != "" {
			c.backend.Feedback(feedbackDevice, 0)
			feedbackDevice = ""
		}
	}
	defer stopFeedback()
	hudToggle := make(chan struct{}, 1)
	go func() {
		for {
			select {
			case <-c.stopped:
				return
			case <-hudToggle:
				c.toggleHUD()
			}
		}
	}()
	for {
		select {
		case <-c.stopped:
			return
		case <-ticker.C:
		}
		now := time.Now()
		if !now.Before(nextRefresh) {
			devices = c.backend.Devices()
			if c.switchUSB != nil {
				devices = append(devices, c.switchUSB.Devices()...)
				if message := c.switchUSB.Error(); message != "" {
					c.setError(fmt.Errorf("Switch 2 Pro USB：%s", message))
				}
			}
			nextRefresh = now.Add(150 * time.Millisecond)
		}
		bleState := c.ble.LatestState()
		all := append([]model.Device{}, devices...)
		if bleState.Connected {
			all = append(all, model.Device{ID: "switch2-ble", Name: bleState.Name, Ecosystem: "switch2"})
		}

		c.mu.RLock()
		devicePreference := c.settings.SelectedDevice
		c.mu.RUnlock()
		selected := chooseDevice(devicePreference, all)
		var pad model.GamepadState
		var connected bool
		if selected == "switch2-ble" {
			pad = model.GamepadState{ID: selected, Name: bleState.Name, Ecosystem: "switch2", Axes: bleState.Axes, Triggers: bleState.Triggers, Buttons: bleState.ButtonMap}
			connected = bleState.Connected && bleState.Valid
		} else if strings.HasPrefix(selected, "switch2-usb:") && c.switchUSB != nil {
			pad, connected = c.switchUSB.Read(selected)
		} else if selected != "" {
			pad, connected = c.backend.Read(selected)
		}
		c.engineMu.Lock()
		c.mu.RLock()
		settings, paused, quitting := c.settings, c.paused, c.quitting
		c.mu.RUnlock()
		if quitting {
			c.engineMu.Unlock()
			return
		}
		if devicePreference != settings.SelectedDevice {
			// An IPC request selected a different device while this read was in flight.
			c.engineMu.Unlock()
			continue
		}
		c.playSound(connectionTracker.Update(connected, now))
		deviceChanged := pad.ID != previousDevice
		if deviceChanged {
			c.releaseLocked()
			c.engine = mapper.NewEngine()
			c.engine.SetNavigator(uinav.NewNavigator(c.navProfiles, uinav.NewDesktop()))
			previousDevice = pad.ID
		}
		overlayDown := input.IsDown(overlayVK(settings.ToggleOverlayKey))
		pauseDown := input.IsDown(0x79)
		keyboardPause := pauseDown && !pauseWasDown
		toggleOverlay := overlayDown && !overlayWasDown
		overlayWasDown, pauseWasDown = overlayDown, pauseDown
		active := connected && !deviceChanged && !paused && !keyboardPause
		if active {
			if settings.GlobalTest {
				active = !input.ForegroundIsOwnProcess()
			} else {
				active = input.ForegroundIsGame()
			}
		}
		pad.CursorVisible = active && settings.AutoCursor && input.CursorVisible()
		out := c.engine.Step(pad, settings, active, now)
		if keyboardPause || (out.TogglePause && !deviceChanged) {
			paused = c.togglePausedLocked()
		}
		if active && settings.MappingEnabled && !out.TogglePause {
			c.applyOutput(out)
		} else {
			if c.screenClickCancel != nil {
				c.screenClickCancel()
			}
			c.setError(input.Flush())
		}
		if c.badges != nil {
			if active && !paused && settings.MappingEnabled && !out.QuickMenu.Visible && len(out.ActionPrompts) > 0 {
				eco := pad.Ecosystem
				if eco == "" {
					eco = settings.SelectedEcosystem
				}
				items := make([]hud.BadgeItem, 0, len(out.ActionPrompts))
				for _, prompt := range out.ActionPrompts {
					if label := hud.BadgeLabel(eco, prompt.Slot); label != "" {
						items = append(items, hud.BadgeItem{
							Slot:  prompt.Slot,
							Label: label,
							X:     prompt.Anchor.X,
							Y:     prompt.Anchor.Y,
							Scale: prompt.Scale,
						})
					}
				}
				c.badges.Update(items)
			} else {
				c.badges.Hide()
			}
		}
		c.mu.Lock()
		c.state.QuickMenu = out.QuickMenu
		c.mu.Unlock()
		if out.QuickMenu.Visible && !quickMenuWasVisible {
			c.playSound(sound.QuickMenuOpen)
		}
		quickMenuWasVisible = out.QuickMenu.Visible
		c.engineMu.Unlock()

		if feedbackDevice != "" && (now.After(feedbackUntil) || feedbackDevice != pad.ID || !active || paused || !settings.Vibration || !settings.MappingEnabled) {
			stopFeedback()
		}
		if active && !paused && settings.MappingEnabled && settings.Vibration && len(out.Events) > 0 && now.After(feedbackUntil.Add(120*time.Millisecond)) {
			for _, event := range out.Events {
				if event.Down {
					feedbackUntil = now.Add(45 * time.Millisecond)
					if c.backend.Feedback(pad.ID, 45*time.Millisecond) {
						feedbackDevice = pad.ID
					}
					break
				}
			}
		}
		bleStatus, bleDevices := c.ble.Snapshot()
		c.mu.Lock()
		c.state.Gamepad, c.state.Connected, c.state.Devices = pad, connected, all
		c.state.ActiveLayer, c.state.CursorMode = out.Layer, out.CursorMode
		c.state.ToolRing = out.ToolRing
		c.state.BLEStatus, c.state.BLEDevices = bleStatus, bleDevices
		c.mu.Unlock()
		if toggleOverlay || (out.ToggleOverlay && !deviceChanged) {
			select {
			case hudToggle <- struct{}{}:
			default:
			}
		}
	}
}

func chooseDevice(selected string, devices []model.Device) string {
	for _, device := range devices {
		if device.ID == selected {
			return selected
		}
	}
	if len(devices) != 0 {
		return devices[0].ID
	}
	return ""
}

func (c *Controller) applyOutput(out mapper.Output) {
	if c.screenClickBusy {
		return
	}
	if err := input.Apply(input.Frame{Actions: out.Events, MouseX: out.MouseX, MouseY: out.MouseY, Wheels: out.Wheels}); err != nil {
		c.setError(err)
		return
	}
	if out.ScreenClick != nil {
		if !out.ScreenClick.Calibrated {
			c.notify(input.ErrUncalibrated.Error())
			return
		}
		c.setError(input.Flush())
		ctx, cancel := context.WithCancel(context.Background())
		c.screenClickBusy, c.screenClickCancel = true, cancel
		go func(point model.ScreenPoint) {
			defer cancel()
			err := input.ExecuteScreenClickContext(ctx, point, input.NativeScreenIO{}, func(d time.Duration) {
				timer := time.NewTimer(d)
				defer timer.Stop()
				select {
				case <-ctx.Done():
				case <-timer.C:
				}
			})
			c.engineMu.Lock()
			c.engine.ReleaseAll()
			c.setError(input.Flush())
			c.screenClickBusy, c.screenClickCancel = false, nil
			c.engineMu.Unlock()
			if ctx.Err() != nil {
				return
			} else if err != nil {
				c.notify(err.Error())
			} else {
				c.notify("已返回我家。")
			}
		}(out.ScreenClick.ScreenPoint)
		return
	}
	c.setError(uinav.ApplyIntent(out.Navigation, input.DefaultDispatcher().Tap, input.SendWheel))
}

func (c *Controller) uiLoop() {
	ticker := time.NewTicker(8 * time.Millisecond)
	defer ticker.Stop()
	lastPosition := ""
	lastHeight := 0
	lastOpacity := 0.0
	lastMenuOpacity := 0.0
	shown := false
	menuShown := false
	var menuBounds hud.ClientBoundsValue
	nextSnapshot := time.Time{}
	for {
		select {
		case <-c.stopped:
			return
		case <-ticker.C:
		}
		s := c.Snapshot()
		if s.CalibrationRemaining > 0 {
			c.mu.Lock()
			c.state.Notice = fmt.Sprintf("请切回游戏，将鼠标停在「返回我家」按钮上（%d…）", s.CalibrationRemaining)
			c.mu.Unlock()
		}
		height := 120
		if s.ActiveLayer == "rb" || !s.Settings.OverlayCompact {
			height = 280
		}
		pos, opacity := s.Settings.OverlayPosition, s.Settings.OverlayOpacity
		if pos != lastPosition || height != lastHeight {
			mygo.RunOnMain(func() { c.setError(hud.Place(c.hud.NativeHandle(), pos, 640, height)) })
			lastPosition, lastHeight = pos, height
		}
		if opacity != lastOpacity {
			c.hud.SetOpacity(opacity)
			lastOpacity = opacity
		}
		menuOpacity := s.Settings.QuickMenu.Opacity
		if menuOpacity != lastMenuOpacity {
			c.menu.SetOpacity(menuOpacity)
			mygo.RunOnMain(func() { _ = hud.SetWindowOpacity(c.menu.NativeHandle(), menuOpacity) })
			lastMenuOpacity = menuOpacity
		}
		hudVisible := s.OverlayEnabled && !s.QuickMenu.Visible
		if hudVisible != shown {
			if hudVisible {
				c.hud.ShowInactive()
			} else {
				c.hud.Hide()
			}
			shown = hudVisible
		}
		if s.QuickMenu.Visible && !input.ForegroundIsGame() {
			c.mu.Lock()
			c.state.QuickMenu = model.QuickMenuState{Selected: -1}
			c.state.Notice = "游戏已失去焦点，快捷菜单已收起。"
			c.mu.Unlock()
			s.QuickMenu.Visible = false
		}
		if s.QuickMenu.Visible != menuShown {
			if s.QuickMenu.Visible {
				target := input.ForegroundWindow()
				bounds, err := hud.ClientBounds(target)
				if err == nil {
					err = hud.PlaceOverClient(c.menu.NativeHandle(), target)
				}
				if err != nil {
					c.mu.Lock()
					c.state.QuickMenu.Visible = false
					c.state.Notice = err.Error()
					c.mu.Unlock()
					c.engineMu.Lock()
					c.releaseLocked()
					c.engineMu.Unlock()
					s.QuickMenu.Visible = false
				} else {
					menuBounds = bounds
					c.menu.SetOpacity(menuOpacity)
					mygo.RunOnMain(func() { _ = hud.SetWindowOpacity(c.menu.NativeHandle(), menuOpacity) })
					c.menu.ShowInactive()
				}
			} else {
				c.menu.Hide()
			}
			menuShown = s.QuickMenu.Visible
		}
		if menuShown && s.QuickMenu.Visible {
			bounds, err := hud.ClientBounds(input.ForegroundWindow())
			if err != nil {
				c.menu.Hide()
				menuShown = false
				c.engineMu.Lock()
				c.releaseLocked()
				c.engineMu.Unlock()
				s.QuickMenu.Visible = false
			} else if bounds != menuBounds {
				if err := hud.PlaceOverClient(c.menu.NativeHandle(), input.ForegroundWindow()); err != nil {
					c.menu.Hide()
					menuShown = false
					c.engineMu.Lock()
					c.releaseLocked()
					c.engineMu.Unlock()
					s.QuickMenu.Visible = false
				} else {
					menuBounds = bounds
				}
			}
		}
		if time.Now().After(nextSnapshot) {
			_ = SnapshotChanged.Emit(c.main, s)
			if shown {
				_ = SnapshotChanged.Emit(c.hud, s)
			}
			if menuShown {
				_ = SnapshotChanged.Emit(c.menu, s)
			}
			nextSnapshot = time.Now().Add(33 * time.Millisecond)
		}
	}
}

func (c *Controller) showMain() {
	if c.main == nil {
		return
	}
	c.main.Restore()
	c.main.Show()
	c.main.Focus()
}

func (c *Controller) createWindows() {
	c.main = mygo.NewWindow(mygo.WindowOptions{Title: "StarbitPad · 星布谷地手柄助手", URL: "/", Width: 1320, Height: 860, MinWidth: 980, MinHeight: 680, BackgroundColor: "#11141D", StateKey: "main"})
	if cleanup, err := hud.SetWindowIconFromICO(c.main.NativeHandle(), appIconICO); err == nil {
		c.windowIconCleanup = cleanup
	} else {
		c.setError(fmt.Errorf("设置窗口图标失败：%w", err))
	}
	c.hud = mygo.NewWindow(mygo.WindowOptions{Title: "操作提示", URL: "/?mode=hud", Width: 640, Height: 120, Frameless: true, Transparent: true, AlwaysOnTop: true, IgnoreMouseEvents: true, DisableShadow: true, DisableResize: true, DisableFocus: true, SkipTaskbar: true, Hidden: true, BackgroundColor: "#00000000"})
	c.menu = mygo.NewWindow(mygo.WindowOptions{Title: "星海快捷菜单", URL: "/?mode=menu", Width: 1920, Height: 1080, Frameless: true, Transparent: true, AlwaysOnTop: true, IgnoreMouseEvents: true, DisableShadow: true, DisableResize: true, DisableFocus: true, SkipTaskbar: true, Hidden: true, BackgroundColor: "#00000000"})
	c.badges = hud.NewBadgeOverlay()
	c.main.OnClose(func(event *mygo.CloseEvent) {
		c.mu.RLock()
		quitting := c.quitting
		c.mu.RUnlock()
		if quitting {
			return
		}
		event.PreventDefault()
		if c.tray == nil {
			mygo.App.Quit()
			return
		}
		c.main.Hide()
		c.engineMu.Lock()
		c.releaseLocked()
		c.engineMu.Unlock()
	})
	trayIcon, err := hud.TrayPNGFromICO(appIconICO, hud.SmallIconSize())
	if err != nil {
		c.setError(fmt.Errorf("准备托盘图标失败：%w", err))
		return
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{ID: "starbitpad", Icon: trayIcon, ToolTip: "StarbitPad · 星布谷地手柄助手"})
	if err != nil {
		c.setError(fmt.Errorf("托盘不可用：%w", err))
		return
	}
	c.tray = tray
	tray.OnClick(func() {
		if c.main.IsVisible() {
			c.main.Hide()
		} else {
			c.showMain()
		}
	})
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "显示主窗口", Click: func(*mygo.MenuItem, *mygo.Window) { c.showMain() }},
		{Label: "切换悬浮窗 (F9)", Click: func(*mygo.MenuItem, *mygo.Window) { c.toggleHUD() }},
		{Label: "暂停 / 恢复 (F10)", Click: func(*mygo.MenuItem, *mygo.Window) { c.TogglePaused() }},
		mygo.Separator(),
		{Label: "退出", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }},
	})
	tray.OnRightClick(func() { menu.Popup(nil) })
}

func startApplication(diagnosePath string, noElevate bool) error {
	c := &Controller{settings: config.Defaults(), engine: mapper.NewEngine(), stopped: make(chan struct{}), workerDone: make(chan struct{})}
	mygo.Bind(c)
	mygo.App.SetName("StarbitPad")
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { c.stop() })
	var diagnostic chan error
	if diagnosePath != "" {
		diagnostic = make(chan error, 1)
	}
	mygo.App.WhenReady(func() {
		if os.Getenv("MYGO_GENERATE") != "" {
			return
		}
		if diagnosePath == "" && !noElevate && !input.IsAdmin() {
			started, err := input.Elevate(os.Args[1:])
			if started {
				mygo.App.Quit()
				return
			}
			if err != nil {
				c.setError(fmt.Errorf("以普通权限继续：%w", err))
			}
		}
		if diagnosePath == "" {
			if !mygo.App.RequestSingleInstanceLock() {
				mygo.App.Quit()
				return
			}
			mygo.App.OnSecondInstance(func([]string, string) { c.showMain() })
		}
		c.backend = gamepad.New()
		if diagnostic != nil {
			c.ble = ble.NewController(nil)
			go func() { diagnostic <- runDiagnostic(diagnosePath, c.backend, c.ble); mygo.App.Quit() }()
			return
		}
		exe, err := os.Executable()
		if err != nil {
			c.setError(err)
			mygo.App.Quit()
			return
		}
		c.configPath = filepath.Join(filepath.Dir(exe), "config.json")
		profiles, err := uinav.LoadProfiles(exe)
		c.navProfiles = profiles
		if err != nil {
			c.setError(fmt.Errorf("读取菜单导航配置失败：%w", err))
		}
		settings, err := config.Load(c.configPath)
		if err != nil {
			c.setError(fmt.Errorf("读取配置失败，使用默认配置：%w", err))
			settings = config.Defaults()
		}
		c.settings = settings
		c.sound = sound.New(settings.SoundEnabled, nil)
		native := c.backend.Snapshot()
		c.state.SDLAvailable, c.state.SDLVersion = native.Available, native.Version
		if native.Error != "" {
			c.state.LastError = native.Error
		}
		if !native.SDLHIDAPILibUSB || !native.SDLSwitch2 {
			c.switchUSB = switchusb.New()
		}
		c.ble = ble.NewController(nil)
		c.createWindows()
		c.workerStarted = true
		go c.run()
		go c.uiLoop()
	})
	err := mygo.App.Run()
	c.stop()
	if c.workerStarted {
		<-c.workerDone
	}
	if c.badges != nil {
		c.badges.Close()
	}
	if c.windowIconCleanup != nil {
		c.windowIconCleanup()
	}
	if c.switchUSB != nil {
		_ = c.switchUSB.Close()
	}
	if c.backend != nil {
		_ = c.backend.Close()
	}
	if c.ble != nil {
		_ = c.ble.Close()
	}
	if err != nil {
		return err
	}
	if diagnostic != nil && c.backend != nil {
		return <-diagnostic
	}
	return nil
}

func runDiagnostic(path string, backend *gamepad.Backend, wireless *ble.Controller) error {
	type sample struct {
		At    time.Time          `json:"at"`
		State model.GamepadState `json:"state"`
	}
	samples := []sample{}
	if wireless != nil {
		_ = wireless.StartScan()
	}
	devices := []model.Device{}
	seen := map[string]bool{}
	deadline := time.Now().Add(2 * time.Second)
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for time.Now().Before(deadline) {
		for _, device := range backend.Devices() {
			if !seen[device.ID] {
				devices = append(devices, device)
				seen[device.ID] = true
			}
			if state, ok := backend.Read(device.ID); ok {
				state.Buttons = maps.Clone(state.Buttons)
				samples = append(samples, sample{At: time.Now(), State: state})
			}
		}
		<-ticker.C
	}
	status := "未发现手柄"
	if len(devices) > 0 {
		status = "发现设备，暂无可读状态"
	}
	if len(samples) > 0 {
		status = "读取设备状态成功（持续采样 2 秒）"
	}
	native := backend.Snapshot()
	usbDevices, usbProbeError := switchusb.Probe()
	exe, _ := os.Executable()
	libusb := syscall.NewLazyDLL(filepath.Join(filepath.Dir(exe), "libusb-1.0.dll"))
	libusbErr := libusb.NewProc("libusb_get_version").Find()
	report := map[string]any{
		"generatedAt": time.Now(), "platform": runtime.GOOS + "/" + runtime.GOARCH,
		"sdlAvailable": native.Available, "sdlVersion": native.Version, "sdlError": native.Error,
		"sdlHidapiLibusbHint": native.SDLHIDAPILibUSB, "sdlSwitch2Driver": native.SDLSwitch2, "libusbLoadable": libusbErr == nil,
		"switch2UsbFallbackNeeded": !native.SDLHIDAPILibUSB || !native.SDLSwitch2,
		"switch2UsbInterfaces":     usbDevices, "switch2UsbConnectionTested": false,
		"xinputAvailable": native.XInputAvailable, "xinputError": native.XInputError,
		"devices": devices, "samples": samples, "status": status, "inputSent": false, "elevationRequested": false, "windowsCreated": 0,
	}
	if usbProbeError != nil {
		report["switch2UsbProbeError"] = usbProbeError.Error()
	}
	if wireless != nil {
		_ = wireless.StopScan()
		status, nearby := wireless.Snapshot()
		report["bleScanStatus"], report["bleNearbyCount"] = status, len(nearby)
		report["bleConnectionTested"] = false
	}
	if libusbErr != nil {
		report["libusbError"] = libusbErr.Error()
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func main() {
	diagnose := flag.String("diagnose", "", "输出只读设备诊断 JSON")
	noElevate := flag.Bool("no-elevate", false, "以普通权限运行")
	probeGDI := flag.Bool("probe-gdi", false, "输出一秒只读 Win32 GDI 取色诊断")
	flag.Parse()
	diagnosticRequested := false
	flag.Visit(func(option *flag.Flag) { diagnosticRequested = diagnosticRequested || option.Name == "diagnose" })
	if diagnosticRequested && strings.TrimSpace(*diagnose) == "" {
		fmt.Fprintln(os.Stderr, "--diagnose 需要有效的报告路径")
		os.Exit(2)
	}
	if len(flag.Args()) != 0 {
		fmt.Fprintln(os.Stderr, "未知参数：", strings.Join(flag.Args(), " "))
		os.Exit(2)
	}
	if *probeGDI {
		if diagnosticRequested {
			fmt.Fprintln(os.Stderr, "--probe-gdi 与 --diagnose 请分开运行")
			os.Exit(2)
		}
		if err := uinav.Probe(os.Stdout); err != nil {
			log.Print(err)
			os.Exit(1)
		}
		return
	}
	if err := startApplication(*diagnose, *noElevate); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
