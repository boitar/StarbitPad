//go:build windows

package ble

import (
	"encoding/hex"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"example.com/petit-planet-suite/internal/model"
	"github.com/go-ole/go-ole"
	"github.com/saltosystems/winrt-go"
	winBluetooth "github.com/saltosystems/winrt-go/windows/devices/bluetooth"
	"github.com/saltosystems/winrt-go/windows/devices/bluetooth/advertisement"
	"github.com/saltosystems/winrt-go/windows/foundation"
	"golang.org/x/sys/windows"
	bluetooth "tinygo.org/x/bluetooth"
)

var winRT = windows.NewLazySystemDLL("combase.dll")
var roInitialize = winRT.NewProc("RoInitialize")
var roUninitialize = winRT.NewProc("RoUninitialize")
var keepMTA = winRT.NewProc("CoIncrementMTAUsage")
var releaseMTA = winRT.NewProc("CoDecrementMTAUsage")

// Pin the MTA for each stack operation. S_FALSE also succeeds and must be
// balanced, otherwise repeated scans can leave Go's recycled threads in COM.
func openApartment() (func(), error) {
	runtime.LockOSThread()
	hr, _, _ := roInitialize.Call(1)
	if int32(hr) < 0 {
		runtime.UnlockOSThread()
		return nil, fmt.Errorf("WinRT 初始化返回 0x%08x", uint32(hr))
	}
	return func() { roUninitialize.Call(); runtime.UnlockOSThread() }, nil
}

const (
	switch2ServiceUUID                = "ab7de9be-89fe-49ad-828f-118f09df7fd0"
	switch2ProCharacteristicUUID      = "7492866c-ec3e-4619-8258-32755ffcc0f8"
	switch2FallbackCharacteristicUUID = "ab7de9be-89fe-49ad-828f-118f09df7fd2"
	connectTimeout                    = 10 * time.Second
	scanStopTimeout                   = 3 * time.Second
)

type StatusSnapshot struct {
	Status    string
	Devices   []model.BLEDevice
	Scanning  bool
	Connected bool
	State     State
}

type Controller struct {
	mu           sync.Mutex
	scanControl  sync.Mutex
	connectMu    sync.Mutex
	adapter      *bluetooth.Adapter
	devices      map[string]model.BLEDevice
	status       string
	scanning     bool
	scanDone     chan struct{}
	scanStop     chan struct{}
	scanStopping bool
	scanSequence uint64
	connected    *bluetooth.Device
	linkSequence uint64
	address      string
	deviceName   string
	state        State
	onReport     func(State)
	mtaCookie    uintptr
}

func NewController(onReport func(State)) *Controller {
	controller := &Controller{
		adapter:  &bluetooth.Adapter{},
		devices:  make(map[string]model.BLEDevice),
		status:   "蓝牙尚未启动",
		onReport: onReport,
	}
	if keepMTA.Find() == nil && releaseMTA.Find() == nil {
		keepMTA.Call(uintptr(unsafe.Pointer(&controller.mtaCookie)))
	}
	controller.adapter.SetConnectionStateHandler(controller.connectionChanged)
	return controller
}

func (c *Controller) Close() error {
	err := c.Disconnect()
	if c.mtaCookie != 0 {
		releaseMTA.Call(c.mtaCookie)
		c.mtaCookie = 0
	}
	return err
}

func (c *Controller) StartScan() error {
	c.scanControl.Lock()
	defer c.scanControl.Unlock()

	c.mu.Lock()
	if c.scanning {
		c.mu.Unlock()
		return nil
	}
	c.scanSequence++
	sequence := c.scanSequence
	done := make(chan struct{})
	c.scanDone = done
	c.scanStop = make(chan struct{})
	c.scanStopping = false
	stop := c.scanStop
	c.scanning = true
	c.status = "正在扫描附近的蓝牙设备"
	c.devices = make(map[string]model.BLEDevice)
	c.mu.Unlock()

	go c.scan(sequence, done, stop)
	return nil
}

// The scan goroutine exclusively owns the WinRT watcher. StopScan signals it;
// no other goroutine reads a COM pointer while its owner removes handlers.
func (c *Controller) scan(sequence uint64, done, stop chan struct{}) {
	err := c.scanOwned(sequence, stop)
	c.finishScan(sequence, done, err)
}

func (c *Controller) scanOwned(sequence uint64, stop <-chan struct{}) error {
	release, err := openApartment()
	if err != nil {
		return fmt.Errorf("蓝牙运行时不可用：%w", err)
	}
	defer release()
	watcher, err := advertisement.NewBluetoothLEAdvertisementWatcher()
	if err != nil {
		return fmt.Errorf("无法启动蓝牙扫描，请检查适配器：%w", err)
	}
	defer watcher.Release()
	if err := watcher.SetScanningMode(advertisement.BluetoothLEScanningModeActive); err != nil {
		return err
	}
	receivedGUID := winrt.ParameterizedInstanceGUID(foundation.GUIDTypedEventHandler,
		advertisement.SignatureBluetoothLEAdvertisementWatcher, advertisement.SignatureBluetoothLEAdvertisementReceivedEventArgs)
	received := foundation.NewTypedEventHandler(ole.NewGUID(receivedGUID), func(_ *foundation.TypedEventHandler, _, arg unsafe.Pointer) {
		args := (*advertisement.BluetoothLEAdvertisementReceivedEventArgs)(arg)
		address, addressErr := args.GetBluetoothAddress()
		if addressErr != nil {
			return
		}
		mac := bluetooth.MAC{}
		for index := range mac {
			mac[index] = byte(address)
			address >>= 8
		}
		id := mac.String()
		rssi, _ := args.GetRawSignalStrengthInDBm()
		name := ""
		if payload, payloadErr := args.GetAdvertisement(); payloadErr == nil && payload != nil {
			name, _ = payload.GetLocalName()
			payload.Release()
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if !c.scanning || c.scanSequence != sequence || c.scanStopping {
			return
		}
		previous, exists := c.devices[id]
		if !exists && len(c.devices) >= 256 {
			return
		}
		if strings.TrimSpace(name) == "" {
			name = previous.Name
		}
		if name == "" {
			name = "未命名蓝牙设备"
		}
		c.devices[id] = model.BLEDevice{Address: id, Name: name, RSSI: int(rssi)}
	})
	defer received.Release()
	receivedToken, err := watcher.AddReceived(received)
	if err != nil {
		return err
	}
	defer watcher.RemoveReceived(receivedToken)
	stopped := make(chan error, 1)
	stoppedGUID := winrt.ParameterizedInstanceGUID(foundation.GUIDTypedEventHandler,
		advertisement.SignatureBluetoothLEAdvertisementWatcher, advertisement.SignatureBluetoothLEAdvertisementWatcherStoppedEventArgs)
	stoppedHandler := foundation.NewTypedEventHandler(ole.NewGUID(stoppedGUID), func(_ *foundation.TypedEventHandler, _, arg unsafe.Pointer) {
		args := (*advertisement.BluetoothLEAdvertisementWatcherStoppedEventArgs)(arg)
		code, statusErr := args.GetError()
		if statusErr == nil && code != winBluetooth.BluetoothErrorSuccess {
			statusErr = fmt.Errorf("蓝牙扫描已停止（系统错误 %d），请检查适配器是否开启", code)
		}
		select {
		case stopped <- statusErr:
		default:
		}
	})
	defer stoppedHandler.Release()
	stoppedToken, err := watcher.AddStopped(stoppedHandler)
	if err != nil {
		return err
	}
	defer watcher.RemoveStopped(stoppedToken)
	if err := watcher.Start(); err != nil {
		return fmt.Errorf("蓝牙扫描失败，请检查适配器：%w", err)
	}
	select {
	case err := <-stopped:
		return err
	case <-stop:
		if err := watcher.Stop(); err != nil {
			return fmt.Errorf("停止蓝牙扫描失败：%w", err)
		}
		select {
		case err := <-stopped:
			return err
		case <-time.After(scanStopTimeout):
			return errors.New("蓝牙扫描停止超时")
		}
	}
}

func (c *Controller) finishScan(sequence uint64, done chan struct{}, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.scanSequence != sequence || c.scanDone != done {
		return
	}
	c.scanning = false
	if err != nil {
		c.status = err.Error()
	} else if c.connected != nil && c.state.Connected {
		c.status = "Switch 2 Pro 蓝牙已连接"
	} else {
		c.status = "扫描已停止"
	}
	close(done)
}

func (c *Controller) StopScan() error {
	c.scanControl.Lock()
	defer c.scanControl.Unlock()
	c.mu.Lock()
	if !c.scanning {
		c.mu.Unlock()
		return nil
	}
	done := c.scanDone
	if !c.scanStopping {
		c.scanStopping = true
		close(c.scanStop)
	}
	c.status = "正在停止蓝牙扫描"
	c.mu.Unlock()
	select {
	case <-done:
		return nil
	case <-time.After(scanStopTimeout + time.Second):
		err := errors.New("停止蓝牙扫描超时，请检查适配器状态")
		c.setStatus(err.Error())
		return err
	}
}

func (c *Controller) Connect(address string) error {
	if err := c.StopScan(); err != nil {
		return err
	}
	mac, err := bluetooth.ParseMAC(address)
	if err != nil {
		return fmt.Errorf("无效的蓝牙地址：%w", err)
	}
	c.connectMu.Lock()
	defer c.connectMu.Unlock()

	c.mu.Lock()
	previous := c.connected
	c.connected = nil
	c.linkSequence++
	sequence := c.linkSequence
	c.address = ""
	c.clearReportLocked()
	c.mu.Unlock()
	release, err := openApartment()
	if err != nil {
		c.connectionFailed("未检测到可用蓝牙适配器", err)
		return err
	}
	defer release()
	if previous != nil {
		_ = previous.Disconnect()
	}
	c.mu.Lock()
	c.address = strings.ToUpper(address)
	c.deviceName = c.nameForAddress(address)
	c.clearReportLocked()
	c.status = "正在连接蓝牙手柄"
	c.mu.Unlock()
	device, err := c.adapter.Connect(
		bluetooth.Address{MACAddress: bluetooth.NewMACAddress(mac, false)},
		bluetooth.ConnectionParams{ConnectionTimeout: bluetooth.NewDuration(connectTimeout)},
	)
	if err != nil {
		message := "蓝牙连接失败"
		if strings.Contains(strings.ToLower(err.Error()), "timeout") {
			message = "蓝牙连接超时，请确认手柄处于配对模式并靠近电脑"
		}
		c.connectionFailed(message, err)
		return fmt.Errorf("%s：%w", message, err)
	}
	if err := c.discoverInput(device, sequence); err != nil {
		_ = device.Disconnect()
		c.connectionFailed("手柄服务初始化失败", err)
		return err
	}
	connected, err := device.Connected()
	if err != nil || !connected {
		_ = device.Disconnect()
		if err == nil {
			err = errors.New("连接在输入订阅完成前断开")
		}
		c.connectionFailed("蓝牙连接已断开", err)
		return err
	}
	c.mu.Lock()
	c.connected = &device
	if c.deviceName == "" || c.deviceName == "未命名蓝牙设备" {
		c.deviceName = c.nameForAddress(address)
	}
	if c.deviceName == "" {
		c.deviceName = "未命名蓝牙设备"
	}
	c.state.Name = c.deviceName
	c.state.Connected = true
	c.status = c.deviceName + " 蓝牙已连接"
	c.mu.Unlock()
	return nil
}

func (c *Controller) discoverInput(device bluetooth.Device, sequence uint64) error {
	serviceUUID, err := parseUUID(switch2ServiceUUID)
	if err != nil {
		return err
	}
	services, err := device.DiscoverServices([]bluetooth.UUID{serviceUUID})
	if err != nil {
		return fmt.Errorf("未找到手柄蓝牙服务：%w", err)
	}
	var subscriptionError error
	for _, format := range []struct {
		uuid  string
		parse func([]byte) (State, error)
	}{{switch2ProCharacteristicUUID, ParseReport09}, {switch2FallbackCharacteristicUUID, ParseReport05}} {
		characteristicUUID, parseErr := parseUUID(format.uuid)
		if parseErr != nil {
			continue
		}
		for _, service := range services {
			characteristics, discoverErr := service.DiscoverCharacteristics([]bluetooth.UUID{characteristicUUID})
			if discoverErr != nil || len(characteristics) == 0 {
				continue
			}
			characteristic := characteristics[0]
			if err := characteristic.EnableNotifications(func(report []byte) {
				state, err := format.parse(report)
				if err == nil {
					c.receiveReport(sequence, state)
				}
			}); err != nil {
				subscriptionError = err
				continue
			}
			return nil
		}
	}
	if subscriptionError != nil {
		return fmt.Errorf("订阅手柄输入失败：%w", subscriptionError)
	}
	return errors.New("未找到手柄输入特征")
}

func (c *Controller) receiveReport(sequence uint64, state State) {
	c.mu.Lock()
	if c.linkSequence != sequence || c.address == "" || c.connected == nil && !strings.Contains(c.status, "正在连接") {
		c.mu.Unlock()
		return
	}
	state.Name = c.deviceName
	state.Connected = true
	state.Valid = true
	c.state = state
	callback := c.onReport
	c.mu.Unlock()
	if callback != nil {
		callback(cloneState(state))
	}
}

func (c *Controller) connectionChanged(device bluetooth.Device, state bluetooth.ConnectionState) {
	address := strings.ToUpper(device.Address.MAC.String())
	c.mu.Lock()
	if c.address != address {
		c.mu.Unlock()
		return
	}
	if !state.Connected {
		c.clearReportLocked()
		c.status = "蓝牙连接已断开"
	} else {
		c.state.Connected = true
		if c.deviceName != "" {
			c.state.Name = c.deviceName
		}
	}
	c.mu.Unlock()
}

func (c *Controller) Disconnect() error {
	if err := c.StopScan(); err != nil {
		return err
	}
	c.connectMu.Lock()
	defer c.connectMu.Unlock()
	c.mu.Lock()
	device := c.connected
	c.connected = nil
	c.linkSequence++
	c.address = ""
	c.clearReportLocked()
	c.status = "蓝牙已断开"
	c.mu.Unlock()
	if device == nil {
		return nil
	}
	release, err := openApartment()
	if err != nil {
		return err
	}
	defer release()
	return device.Disconnect()
}

func (c *Controller) Snapshot() (string, []model.BLEDevice) {
	snapshot := c.StatusSnapshot()
	return snapshot.Status, snapshot.Devices
}

func (c *Controller) StatusSnapshot() StatusSnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	devices := make([]model.BLEDevice, 0, len(c.devices))
	for _, device := range c.devices {
		devices = append(devices, device)
	}
	state := c.latestStateLocked(time.Now())
	return StatusSnapshot{Status: c.status, Devices: devices, Scanning: c.scanning, Connected: state.Connected, State: state}
}

func (c *Controller) LatestState() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.latestStateLocked(time.Now())
}

func (c *Controller) latestStateLocked(now time.Time) State {
	state := cloneState(c.state)
	if !state.Connected || state.LastReport.IsZero() || now.Sub(state.LastReport) > maximumReportAge {
		state.Valid = false
		state.Buttons = 0
		state.ButtonMap = clearButtons(state.ButtonMap)
		state.Axes = [4]float64{}
		state.Triggers = [2]float64{}
		state.LeftX, state.LeftY, state.RightX, state.RightY = 0, 0, 0, 0
	}
	return state
}

func (c *Controller) clearReportLocked() {
	lastReport := c.state.LastReport
	name := c.deviceName
	c.state = State{Name: name, LastReport: lastReport}
}

func (c *Controller) nameForAddress(address string) string {
	for candidate, device := range c.devices {
		if strings.EqualFold(candidate, address) {
			return device.Name
		}
	}
	return ""
}

func (c *Controller) connectionFailed(message string, err error) {
	c.mu.Lock()
	c.connected = nil
	c.address = ""
	c.clearReportLocked()
	c.status = message + "：" + err.Error()
	c.mu.Unlock()
}

func (c *Controller) setStatus(status string) {
	c.mu.Lock()
	c.status = status
	c.mu.Unlock()
}

func clearButtons(buttons map[string]bool) map[string]bool {
	if len(buttons) == 0 {
		return nil
	}
	cleared := make(map[string]bool, len(buttons))
	for name := range buttons {
		cleared[name] = false
	}
	return cleared
}

func cloneState(state State) State {
	if state.ButtonMap != nil {
		buttons := make(map[string]bool, len(state.ButtonMap))
		for name, pressed := range state.ButtonMap {
			buttons[name] = pressed
		}
		state.ButtonMap = buttons
	}
	return state
}

func parseUUID(value string) (bluetooth.UUID, error) {
	packed := strings.ReplaceAll(value, "-", "")
	decoded, err := hex.DecodeString(packed)
	if err != nil || len(decoded) != 16 {
		return bluetooth.UUID{}, fmt.Errorf("invalid UUID %q", value)
	}
	var raw [16]byte
	copy(raw[:], decoded)
	return bluetooth.NewUUID(raw), nil
}
