package uinav

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type probeWindow struct {
	PID         uint32
	Client      Client
	ClientValid bool
	DPI         uint32
	Visible     bool
	Minimized   bool
	Foreground  bool
}

type probeSample struct {
	ElapsedMS   int64
	Foreground  bool
	Points      []Point
	GameOwned   []bool
	Desktop     []RGB
	WindowDC    []RGB
	DesktopErr  string `json:",omitempty"`
	WindowDCErr string `json:",omitempty"`
}

type pixelStats struct {
	Pixels   int
	AllBlack *bool
	Variance [3]float64
}

func probe(writer io.Writer) error {
	release, ok := physicalPixels()
	if !ok {
		return errors.New("could not select physical DPI coordinates")
	}
	defer release()
	hwnd, foundProcess, err := findGameWindow()
	if err != nil {
		return err
	}
	report := struct {
		ProcessFound bool
		Status       string
		Window       *probeWindow
		HDR          []displayHDR
		HDRError     string `json:",omitempty"`
		DurationMS   int64
		Samples      []probeSample
		Desktop      pixelStats
		GameOwned    pixelStats
		WindowDC     pixelStats
	}{ProcessFound: foundProcess}
	report.HDR, err = queryHDR(hwnd)
	if err != nil {
		report.HDRError = err.Error()
	}
	start := time.Now()
	var desktop, owned, window []RGB
	if hwnd != 0 {
		initial := readProbeWindow(hwnd)
		report.Window, report.Status = &initial, "sampled"
		if !initial.ClientValid || initial.Minimized || !initial.Visible {
			report.Status = "window unavailable for visible desktop sampling"
		}
		for sample := 0; sample < 10; sample++ {
			time.Sleep(time.Until(start.Add(time.Duration(sample) * 100 * time.Millisecond)))
			state := readProbeWindow(hwnd)
			if !state.ClientValid || state.Minimized || !state.Visible || state.PID != initial.PID {
				continue
			}
			frame := readProbeSample(hwnd, state, time.Since(start))
			report.Samples = append(report.Samples, frame)
			desktop = append(desktop, frame.Desktop...)
			window = append(window, frame.WindowDC...)
			for index, color := range frame.Desktop {
				if frame.GameOwned[index] {
					owned = append(owned, color)
				}
			}
		}
	} else {
		report.Status = "PetitPlanet.exe window not found"
	}
	time.Sleep(time.Until(start.Add(time.Second)))
	report.DurationMS = time.Since(start).Milliseconds()
	report.Desktop, report.GameOwned, report.WindowDC = summarize(desktop), summarize(owned), summarize(window)
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}

func readProbeWindow(hwnd uintptr) probeWindow {
	client, ok := windowClient(hwnd)
	dpi, _, _ := getDPI.Call(hwnd)
	visible, _, _ := isVisible.Call(hwnd)
	minimized, _, _ := isIconic.Call(hwnd)
	return probeWindow{windowPID(hwnd), client, ok, uint32(dpi), visible != 0, minimized != 0, foregroundWindow() == hwnd}
}

func readProbeSample(hwnd uintptr, state probeWindow, elapsed time.Duration) probeSample {
	client := state.Client
	insetX, insetY := client.Width/10, client.Height/10
	xs := []int{insetX, client.Width / 2, client.Width - 1 - insetX}
	ys := []int{insetY, client.Height / 2, client.Height - 1 - insetY}
	frame := probeSample{ElapsedMS: elapsed.Milliseconds(), Foreground: state.Foreground}
	var local []Point
	for _, y := range ys {
		for _, x := range xs {
			point := Point{client.Origin.X + x, client.Origin.Y + y}
			frame.Points = append(frame.Points, point)
			frame.GameOwned = append(frame.GameOwned, windowAt(point) == hwnd)
			local = append(local, Point{x, y})
		}
	}
	var err error
	frame.Desktop, err = samplePixels(0, frame.Points, sourceCopy|captureLayers)
	if err != nil {
		frame.DesktopErr = err.Error()
	}
	for index, point := range frame.Points {
		frame.GameOwned[index] = frame.GameOwned[index] && windowAt(point) == hwnd
	}
	frame.WindowDC, err = samplePixels(hwnd, local, sourceCopy)
	if err != nil {
		frame.WindowDCErr = err.Error()
	}
	return frame
}

func summarize(pixels []RGB) pixelStats {
	stats := pixelStats{Pixels: len(pixels)}
	if stats.Pixels == 0 {
		return stats
	}
	allBlack := true
	var sum, squares [3]float64
	for _, pixel := range pixels {
		allBlack = allBlack && pixel == (RGB{})
		for channel, value := range pixel {
			number := float64(value)
			sum[channel] += number
			squares[channel] += number * number
		}
	}
	stats.AllBlack = &allBlack
	for channel := range sum {
		count := float64(stats.Pixels)
		mean := sum[channel] / count
		stats.Variance[channel] = max(0, squares[channel]/count-mean*mean)
	}
	return stats
}

func gameProcessIDs() (map[uint32]bool, error) {
	snapshot, err := syscall.CreateToolhelp32Snapshot(2, 0)
	if err != nil {
		return nil, fmt.Errorf("enumerate processes: %w", err)
	}
	defer syscall.CloseHandle(snapshot)
	process := syscall.ProcessEntry32{}
	process.Size = uint32(unsafe.Sizeof(process))
	pids := make(map[uint32]bool)
	for err := syscall.Process32First(snapshot, &process); ; err = syscall.Process32Next(snapshot, &process) {
		if errors.Is(err, syscall.ERROR_NO_MORE_FILES) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read process list: %w", err)
		}
		if strings.EqualFold(syscall.UTF16ToString(process.ExeFile[:]), "PetitPlanet.exe") {
			pids[process.ProcessID] = true
		}
	}
	return pids, nil
}

func findGameWindow() (uintptr, bool, error) {
	pids, err := gameProcessIDs()
	if err != nil {
		return 0, false, err
	}
	if len(pids) == 0 {
		return 0, false, nil
	}
	foreground := foregroundWindow()
	var chosen uintptr
	best := -1
	getWindow := user32.NewProc("GetWindow")
	first, _, _ := user32.NewProc("GetTopWindow").Call(0)
	seen := make(map[uintptr]bool)
	for hwnd := first; hwnd != 0 && !seen[hwnd]; {
		seen[hwnd] = true
		if pids[windowPID(hwnd)] {
			state := readProbeWindow(hwnd)
			score := 0
			if state.ClientValid {
				score += 1
			}
			if state.Visible {
				score += 2
			}
			if state.Foreground {
				score += 4
			}
			if score > best {
				chosen, best = hwnd, score
			}
			if hwnd == foreground {
				break
			}
		}
		hwnd, _, _ = getWindow.Call(hwnd, 2)
	}
	return chosen, true, nil
}
