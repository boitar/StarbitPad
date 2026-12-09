//go:build windows

package switchusb

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"example.com/petit-planet-suite/internal/model"
	"golang.org/x/sys/windows"
)

const (
	scanInterval       = 300 * time.Millisecond
	readInterval       = 4 * time.Millisecond
	readTimeout        = readInterval
	bulkReadTimeout    = 100
	bulkWriteTimeout   = 1000
	setupPresent       = 0x00000002
	setupDeviceIntf    = 0x00000010
	winUSBTransferTime = 3
	devpropTypeGUID    = 0x0000000d

	deviceGenericRead = 0x80000000
	fileShareWrite    = 0x00000002
	maxUSBInterface   = 256
)

var containerIDProperty = windows.DEVPROPKEY{
	FmtID: windows.DEVPROPGUID{Data1: 0x8c7ed206, Data2: 0x3f8a, Data3: 0x4827, Data4: [8]byte{0xb3, 0xab, 0xae, 0x9e, 0x1f, 0xae, 0xfc, 0x6c}},
	PID:   2,
}

var (
	hidInterfaceClass    = windows.GUID{Data1: 0x4d1e55b2, Data2: 0xf16f, Data3: 0x11cf, Data4: [8]byte{0x88, 0xcb, 0x00, 0x11, 0x11, 0x00, 0x00, 0x30}}
	winUSBInterfaceClass = windows.GUID{Data1: 0xdee824ef, Data2: 0x729b, Data3: 0x4a0e, Data4: [8]byte{0x9c, 0x14, 0xb7, 0x11, 0x7d, 0x33, 0xa8, 0x17}}
	setupAPI             = windows.NewLazySystemDLL("setupapi.dll")
	hidAPI               = windows.NewLazySystemDLL("hid.dll")
	winUSB               = windows.NewLazySystemDLL("winusb.dll")

	setupGetClassDevs         = setupAPI.NewProc("SetupDiGetClassDevsW")
	setupEnumDeviceInterfaces = setupAPI.NewProc("SetupDiEnumDeviceInterfaces")
	setupGetInterfaceDetail   = setupAPI.NewProc("SetupDiGetDeviceInterfaceDetailW")
	setupDestroyInfoList      = setupAPI.NewProc("SetupDiDestroyDeviceInfoList")
	setupGetDeviceInstanceID  = setupAPI.NewProc("SetupDiGetDeviceInstanceIdW")
	setupGetDeviceProperty    = setupAPI.NewProc("SetupDiGetDeviceRegistryPropertyW")
	setupGetDevicePropertyW   = setupAPI.NewProc("SetupDiGetDevicePropertyW")
	hidGetProductString       = hidAPI.NewProc("HidD_GetProductString")
	winUSBInitialize          = winUSB.NewProc("WinUsb_Initialize")
	winUSBFree                = winUSB.NewProc("WinUsb_Free")
	winUSBGetInterface        = winUSB.NewProc("WinUsb_QueryInterfaceSettings")
	winUSBGetPipe             = winUSB.NewProc("WinUsb_QueryPipe")
	winUSBSetPipePolicy       = winUSB.NewProc("WinUsb_SetPipePolicy")
	winUSBAbortPipe           = winUSB.NewProc("WinUsb_AbortPipe")
	winUSBRead                = winUSB.NewProc("WinUsb_ReadPipe")
	winUSBWrite               = winUSB.NewProc("WinUsb_WritePipe")
)

type interfaceData struct {
	Size      uint32
	ClassGUID windows.GUID
	Flags     uint32
	Reserved  uintptr
}

type deviceInfoData struct {
	Size      uint32
	ClassGUID windows.GUID
	Device    uint32
	Reserved  uintptr
}

type usbInterfaceDescriptor struct {
	Length            byte
	DescriptorType    byte
	InterfaceNumber   byte
	AlternateSetting  byte
	NumberOfEndpoints byte
	InterfaceClass    byte
	InterfaceSubclass byte
	InterfaceProtocol byte
	Interface         byte
}

type usbPipeInfo struct {
	PipeType          uint32
	PipeID            byte
	MaximumPacketSize uint16
	Interval          byte
}

type endpoint struct {
	path    string
	name    string
	product uint16
}

type devicePair struct {
	hid  endpoint
	bulk string
}

type connectedDevice struct {
	info      endpoint
	hid       windows.Handle
	usbFile   windows.Handle
	usb       uintptr
	input     byte
	output    byte
	readEvent windows.Handle
}

func New() *Backend {
	ctx, cancel := context.WithCancel(context.Background())
	backend := newBackend(cancel)
	go backend.run(ctx)
	return backend
}

func (b *Backend) run(ctx context.Context) {
	defer close(b.done)
	devices := make(map[string]*connectedDevice)
	failedAt := make(map[string]time.Time)
	scanTicker := time.NewTicker(scanInterval)
	readTicker := time.NewTicker(readInterval)
	defer scanTicker.Stop()
	defer readTicker.Stop()
	defer func() {
		for id, device := range devices {
			device.close()
			b.removeDevice(id)
		}
	}()

	scanDevices(b, devices, failedAt)
	for {
		select {
		case <-ctx.Done():
			return
		case <-scanTicker.C:
			scanDevices(b, devices, failedAt)
		case <-readTicker.C:
			readDevices(b, devices, failedAt)
		}
	}
}

func scanDevices(b *Backend, devices map[string]*connectedDevice, failedAt map[string]time.Time) {
	pairs, err := enumeratePairs()
	if err != nil {
		b.setError(err)
		return
	}
	b.clearError()
	for id, device := range devices {
		if _, ok := pairs[id]; ok {
			continue
		}
		device.close()
		delete(devices, id)
		delete(failedAt, id)
		b.removeDevice(id)
	}
	for id, pair := range pairs {
		if _, ok := devices[id]; ok {
			continue
		}
		if lastFailure := failedAt[id]; time.Since(lastFailure) < time.Second {
			continue
		}
		device, openErr := openDevice(pair)
		if openErr != nil {
			failedAt[id] = time.Now()
			b.setError(fmt.Errorf("初始化 USB 接口失败（%04x）：%w", pair.hid.product, openErr))
			continue
		}
		delete(failedAt, id)
		devices[id] = device
		b.publishDevice(model.Device{ID: id, Name: device.info.name, Ecosystem: "switch2"})
	}
}

func readDevices(b *Backend, devices map[string]*connectedDevice, failedAt map[string]time.Time) {
	for id, device := range devices {
		report, timedOut, readErr := device.readReport()
		if readErr != nil {
			device.close()
			delete(devices, id)
			failedAt[id] = time.Now()
			b.removeDevice(id)
			b.setError(fmt.Errorf("读取 HID 报文失败：%w", readErr))
			continue
		}
		if timedOut {
			continue
		}
		state, decodeErr := decodeReport(id, device.info.name, device.info.product, report)
		if decodeErr != nil {
			b.setError(decodeErr)
			continue
		}
		b.publishState(state)
	}
}

func enumeratePairs() (map[string]devicePair, error) {
	hidEndpoints, err := enumerateInterfaces(&hidInterfaceClass)
	if err != nil {
		return nil, fmt.Errorf("枚举 HID 接口失败：%w", err)
	}
	bulkEndpoints, err := enumerateInterfaces(&winUSBInterfaceClass)
	if err != nil {
		return nil, fmt.Errorf("枚举 WinUSB 接口失败：%w", err)
	}
	bulkByContainer := make(map[windows.GUID]string, len(bulkEndpoints))
	for _, item := range bulkEndpoints {
		product, ok := productFromInstance(item.instance)
		if !ok || !supportsProduct(product) || interfaceNumber(item.instance) != 1 || !item.hasContainerID {
			continue
		}
		bulkByContainer[item.containerID] = item.path
	}
	pairs := make(map[string]devicePair)
	for _, item := range hidEndpoints {
		product, ok := productFromInstance(item.instance)
		if !ok || !supportsProduct(product) || interfaceNumber(item.instance) != 0 || !item.hasContainerID {
			continue
		}
		bulkPath, ok := bulkByContainer[item.containerID]
		if !ok {
			continue
		}
		name := item.name
		if name == "" {
			name = fmt.Sprintf("USB Gamepad %04x", product)
		}
		id := deviceID(item.path)
		pairs[id] = devicePair{
			hid:  endpoint{path: item.path, name: name, product: product},
			bulk: bulkPath,
		}
	}
	return pairs, nil
}

// Probe enumerates matching HID and WinUSB interfaces without opening either one.
func Probe() ([]model.Device, error) {
	pairs, err := enumeratePairs()
	if err != nil {
		return nil, err
	}
	devices := make([]model.Device, 0, len(pairs))
	for id, pair := range pairs {
		devices = append(devices, model.Device{ID: id, Name: pair.hid.name, Ecosystem: "switch2"})
	}
	sort.Slice(devices, func(i, j int) bool { return devices[i].ID < devices[j].ID })
	return devices, nil
}

type enumeratedInterface struct {
	path           string
	instance       string
	name           string
	containerID    windows.GUID
	hasContainerID bool
}

func enumerateInterfaces(class *windows.GUID) ([]enumeratedInterface, error) {
	set, _, callErr := setupGetClassDevs.Call(
		uintptr(unsafe.Pointer(class)), 0, 0, setupPresent|setupDeviceIntf,
	)
	if windows.DevInfo(set) == windows.DevInfo(windows.InvalidHandle) {
		return nil, fmt.Errorf("SetupDiGetClassDevsW: %w", nonzeroError(callErr))
	}
	defer setupDestroyInfoList.Call(set)

	var result []enumeratedInterface
	for index := uint32(0); index < maxUSBInterface; index++ {
		data := interfaceData{Size: uint32(unsafe.Sizeof(interfaceData{}))}
		enumResult, _, enumErr := setupEnumDeviceInterfaces.Call(
			set, 0, uintptr(unsafe.Pointer(class)), uintptr(index), uintptr(unsafe.Pointer(&data)),
		)
		if enumResult == 0 {
			if enumErr == windows.ERROR_NO_MORE_ITEMS {
				break
			}
			return result, fmt.Errorf("SetupDiEnumDeviceInterfaces: %w", nonzeroError(enumErr))
		}

		var required uint32
		var info deviceInfoData
		info.Size = uint32(unsafe.Sizeof(info))
		setupGetInterfaceDetail.Call(set, uintptr(unsafe.Pointer(&data)), 0, 0, uintptr(unsafe.Pointer(&required)), uintptr(unsafe.Pointer(&info)))
		if required < uint32(unsafe.Sizeof(uint32(0)))+2 || required > 64*1024 {
			continue
		}
		buffer := make([]byte, required)
		if unsafe.Sizeof(uintptr(0)) == 8 {
			binary.LittleEndian.PutUint32(buffer, 8)
		} else {
			binary.LittleEndian.PutUint32(buffer, 6)
		}
		info = deviceInfoData{Size: uint32(unsafe.Sizeof(info))}
		ok, _, detailErr := setupGetInterfaceDetail.Call(
			set, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)), uintptr(unsafe.Pointer(&required)), uintptr(unsafe.Pointer(&info)),
		)
		if ok == 0 {
			if detailErr == windows.ERROR_NO_MORE_ITEMS {
				continue
			}
			return result, fmt.Errorf("SetupDiGetDeviceInterfaceDetailW: %w", nonzeroError(detailErr))
		}
		pathOffset := 4
		if len(buffer) < pathOffset+2 {
			continue
		}
		path := windows.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(&buffer[pathOffset])), (len(buffer)-pathOffset)/2))
		instance, instanceErr := instanceID(set, &info)
		if instanceErr != nil {
			continue
		}
		name := deviceProperty(set, &info, 0x0000000c)
		if name == "" {
			name = deviceProperty(set, &info, 0x00000000)
		}
		containerID, hasContainerID := deviceContainerID(set, &info)
		result = append(result, enumeratedInterface{
			path: path, instance: instance, name: name,
			containerID: containerID, hasContainerID: hasContainerID,
		})
	}
	return result, nil
}

func instanceID(set uintptr, info *deviceInfoData) (string, error) {
	var required uint32
	setupGetDeviceInstanceID.Call(set, uintptr(unsafe.Pointer(info)), 0, 0, uintptr(unsafe.Pointer(&required)))
	if required == 0 || required > 4096 {
		return "", errors.New("设备实例 ID 长度无效")
	}
	buffer := make([]uint16, required)
	ok, _, callErr := setupGetDeviceInstanceID.Call(set, uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)), uintptr(unsafe.Pointer(&required)))
	if ok == 0 {
		return "", nonzeroError(callErr)
	}
	return windows.UTF16ToString(buffer), nil
}

func deviceProperty(set uintptr, info *deviceInfoData, property uint32) string {
	buffer := make([]uint16, 256)
	var required uint32
	var propertyType uint32
	ok, _, _ := setupGetDeviceProperty.Call(
		set, uintptr(unsafe.Pointer(info)), uintptr(property), uintptr(unsafe.Pointer(&propertyType)),
		uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)*2), uintptr(unsafe.Pointer(&required)),
	)
	if ok == 0 {
		return ""
	}
	return windows.UTF16ToString(buffer)
}

func deviceContainerID(set uintptr, info *deviceInfoData) (windows.GUID, bool) {
	var containerID windows.GUID
	var propertyType uint32
	var required uint32
	ok, _, _ := setupGetDevicePropertyW.Call(
		set, uintptr(unsafe.Pointer(info)), uintptr(unsafe.Pointer(&containerIDProperty)),
		uintptr(unsafe.Pointer(&propertyType)), uintptr(unsafe.Pointer(&containerID)),
		unsafe.Sizeof(containerID), uintptr(unsafe.Pointer(&required)), 0,
	)
	return containerID, ok != 0 && propertyType == devpropTypeGUID
}

func productFromInstance(instance string) (uint16, bool) {
	upper := strings.ToUpper(instance)
	if !strings.Contains(upper, fmt.Sprintf("VID_%04X", vendorID)) {
		return 0, false
	}
	marker := strings.Index(upper, "PID_")
	if marker < 0 || marker+8 > len(upper) {
		return 0, false
	}
	var product uint16
	for _, char := range upper[marker+4 : marker+8] {
		product <<= 4
		switch {
		case char >= '0' && char <= '9':
			product |= uint16(char - '0')
		case char >= 'A' && char <= 'F':
			product |= uint16(char-'A') + 10
		default:
			return 0, false
		}
	}
	return product, true
}

func interfaceNumber(instance string) int {
	upper := strings.ToUpper(instance)
	marker := strings.Index(upper, "&MI_")
	if marker < 0 || marker+7 > len(upper) {
		return -1
	}
	var number int
	for _, char := range upper[marker+4 : marker+6] {
		number <<= 4
		switch {
		case char >= '0' && char <= '9':
			number |= int(char - '0')
		case char >= 'A' && char <= 'F':
			number |= int(char-'A') + 10
		default:
			return -1
		}
	}
	return number
}

func openDevice(pair devicePair) (*connectedDevice, error) {
	hidPath, err := windows.UTF16PtrFromString(pair.hid.path)
	if err != nil {
		return nil, err
	}
	hidHandle, err := windows.CreateFile(
		hidPath, deviceGenericRead, windows.FILE_SHARE_READ|fileShareWrite,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0,
	)
	if err != nil {
		return nil, err
	}
	device := &connectedDevice{info: pair.hid, hid: hidHandle, usbFile: windows.InvalidHandle}
	if err := device.getProductString(); err != nil && device.info.name == "" {
		device.info.name = fmt.Sprintf("USB Gamepad %04x", pair.hid.product)
	}
	if err := device.openWinUSB(pair.bulk); err != nil {
		device.close()
		return nil, err
	}
	if err := device.initialize(); err != nil {
		device.close()
		return nil, err
	}
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		device.close()
		return nil, err
	}
	device.readEvent = event
	return device, nil
}

func (d *connectedDevice) getProductString() error {
	buffer := make([]uint16, 256)
	result, _, callErr := hidGetProductString.Call(uintptr(d.hid), uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)*2))
	if result == 0 {
		return nonzeroError(callErr)
	}
	if name := strings.TrimSpace(windows.UTF16ToString(buffer)); name != "" {
		d.info.name = name
	}
	return nil
}

func (d *connectedDevice) openWinUSB(path string) error {
	pathPointer, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	file, err := windows.CreateFile(
		pathPointer, windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|fileShareWrite, nil, windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OVERLAPPED, 0,
	)
	if err != nil {
		return err
	}
	d.usbFile = file
	var handle uintptr
	ok, _, callErr := winUSBInitialize.Call(uintptr(file), uintptr(unsafe.Pointer(&handle)))
	if ok == 0 {
		return fmt.Errorf("WinUsb_Initialize: %w", nonzeroError(callErr))
	}
	d.usb = handle
	var descriptor usbInterfaceDescriptor
	ok, _, callErr = winUSBGetInterface.Call(handle, 0, uintptr(unsafe.Pointer(&descriptor)))
	if ok == 0 {
		return fmt.Errorf("WinUsb_QueryInterfaceSettings: %w", nonzeroError(callErr))
	}
	for index := byte(0); index < descriptor.NumberOfEndpoints; index++ {
		var pipe usbPipeInfo
		ok, _, callErr = winUSBGetPipe.Call(handle, 0, uintptr(index), uintptr(unsafe.Pointer(&pipe)))
		if ok == 0 {
			return fmt.Errorf("WinUsb_QueryPipe: %w", nonzeroError(callErr))
		}
		if pipe.PipeType != 2 {
			continue
		}
		if pipe.PipeID&0x80 != 0 {
			d.input = pipe.PipeID
		} else {
			d.output = pipe.PipeID
		}
	}
	if d.input == 0 || d.output == 0 {
		return errors.New("WinUSB interface 1 缺少 bulk IN/OUT endpoint")
	}
	for _, setting := range []struct {
		pipe    byte
		timeout int32
	}{{d.input, bulkReadTimeout}, {d.output, bulkWriteTimeout}} {
		timeout := setting.timeout
		ok, _, callErr = winUSBSetPipePolicy.Call(
			handle, uintptr(setting.pipe), winUSBTransferTime, unsafe.Sizeof(timeout), uintptr(unsafe.Pointer(&timeout)),
		)
		if ok == 0 {
			return fmt.Errorf("WinUsb_SetPipePolicy: %w", nonzeroError(callErr))
		}
	}
	return nil
}

func (d *connectedDevice) initialize() error {
	sequence := [][]byte{
		{0x07, 0x91, 0, 1, 0, 0, 0, 0},
		{0x0c, 0x91, 0, 2, 0, 4, 0, 0, 0x27, 0, 0, 0},
		{0x11, 0x91, 0, 1, 0, 0, 0, 0},
		{0x0a, 0x91, 0, 8, 0, 0x14, 0, 0, 1, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x35, 0, 0x46, 0, 0, 0, 0, 0, 0, 0, 0},
		{0x0c, 0x91, 0, 4, 0, 4, 0, 0, 0x27, 0, 0, 0},
		{0x01, 0x91, 0, 0x0c, 0, 0, 0, 0},
		{0x01, 0x91, 0, 1, 0, 0, 0, 0},
		{0x08, 0x91, 0, 2, 0, 4, 0, 0, 1, 0, 0, 0},
		{0x03, 0x91, 0, 0x0a, 0, 4, 0, 0, 5, 0, 0, 0},
		{0x03, 0x91, 0, 0x0d, 0, 8, 0, 0, 1, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
	}
	for index, command := range sequence {
		if _, err := d.writeBulk(command); err != nil {
			return fmt.Errorf("发送 USB 初始化命令 %d：%w", index+1, err)
		}
		if _, err := d.readBulk(make([]byte, 64)); err != nil && !isTimeout(err) {
			return fmt.Errorf("读取 USB 初始化应答 %d：%w", index+1, err)
		}
	}
	ledReport := []byte{0x09, 0x91, 0, 7, 0, 8, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if _, err := d.writeBulk(ledReport); err != nil {
		return fmt.Errorf("发送 USB 0x09 报文：%w", err)
	}
	if _, err := d.readBulk(make([]byte, 8)); err != nil && !isTimeout(err) {
		return fmt.Errorf("读取 USB 0x09 应答：%w", err)
	}
	return nil
}

func (d *connectedDevice) writeBulk(data []byte) (uint32, error) {
	var written uint32
	ok, _, callErr := winUSBWrite.Call(
		d.usb, uintptr(d.output), uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&written)), 0,
	)
	runtime.KeepAlive(data)
	if ok == 0 {
		return written, nonzeroError(callErr)
	}
	if int(written) != len(data) {
		return written, fmt.Errorf("bulk OUT 仅发送 %d/%d 字节", written, len(data))
	}
	return written, nil
}

func (d *connectedDevice) readBulk(data []byte) (uint32, error) {
	var read uint32
	ok, _, callErr := winUSBRead.Call(
		d.usb, uintptr(d.input), uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&read)), 0,
	)
	runtime.KeepAlive(data)
	if ok == 0 {
		return read, nonzeroError(callErr)
	}
	return read, nil
}

func (d *connectedDevice) readReport() ([]byte, bool, error) {
	if d.readEvent == 0 {
		return nil, false, errors.New("HID 读取事件未初始化")
	}
	if err := windows.ResetEvent(d.readEvent); err != nil {
		return nil, false, err
	}
	buffer := make([]byte, inputReportBytes)
	overlapped := windows.Overlapped{HEvent: d.readEvent}
	var read uint32
	err := windows.ReadFile(d.hid, buffer, &read, &overlapped)
	if err == nil {
		return buffer[:read], false, nil
	}
	if !errors.Is(err, windows.ERROR_IO_PENDING) {
		return nil, false, err
	}
	wait, waitErr := windows.WaitForSingleObject(d.readEvent, uint32(readTimeout/time.Millisecond))
	if waitErr != nil || wait != uint32(windows.WAIT_OBJECT_0) {
		_ = windows.CancelIoEx(d.hid, &overlapped)
		completionErr := windows.GetOverlappedResult(d.hid, &overlapped, &read, true)
		if waitErr != nil {
			return nil, false, waitErr
		}
		if completionErr == nil {
			return buffer[:read], false, nil
		}
		if wait == uint32(windows.WAIT_TIMEOUT) && errors.Is(completionErr, windows.ERROR_OPERATION_ABORTED) {
			return nil, true, nil
		}
		return nil, false, fmt.Errorf("等待 HID 报文失败：状态 %#x", wait)
	}
	if err := windows.GetOverlappedResult(d.hid, &overlapped, &read, false); err != nil {
		return nil, false, err
	}
	return buffer[:read], false, nil
}

func (d *connectedDevice) close() {
	if d.readEvent != 0 {
		_ = windows.CloseHandle(d.readEvent)
		d.readEvent = 0
	}
	if d.usb != 0 {
		winUSBFree.Call(d.usb)
		d.usb = 0
	}
	if d.usbFile != 0 && d.usbFile != windows.InvalidHandle {
		_ = windows.CloseHandle(d.usbFile)
		d.usbFile = 0
	}
	if d.hid != 0 && d.hid != windows.InvalidHandle {
		_ = windows.CancelIoEx(d.hid, nil)
		_ = windows.CloseHandle(d.hid)
		d.hid = 0
	}
}

func nonzeroError(err error) error {
	if err == nil || err == syscall.Errno(0) {
		return syscall.EINVAL
	}
	return err
}

func isTimeout(err error) bool {
	return errors.Is(err, windows.ERROR_SEM_TIMEOUT) || errors.Is(err, windows.ERROR_TIMEOUT)
}
