package input

import (
	"context"
	"errors"
	"example.com/petit-planet-suite/internal/model"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"time"
)

var ErrUncalibrated = errors.New("请先在「悬浮窗」页校准「返回我家」按钮位置")

func isTargetExecutable(path string) bool {
	return strings.EqualFold(filepath.Base(path), "PetitPlanet.exe")
}

type ClientArea struct {
	Window              uintptr
	X, Y, Width, Height int
}

type ScreenIO interface {
	ForegroundClient() (ClientArea, error)
	CursorPosition() (int, int, error)
	CursorShown() (bool, error)
	AltHeld() bool
	MoveTo(int, int) error
	Action(string, bool) error
}

func RelativeTarget(area ClientArea, point model.ScreenPoint) (int, int, error) {
	if !point.Calibrated {
		return 0, 0, ErrUncalibrated
	}
	if area.Width <= 0 || area.Height <= 0 || math.IsNaN(point.RX) || math.IsNaN(point.RY) || math.IsInf(point.RX, 0) || math.IsInf(point.RY, 0) || point.RX < 0 || point.RX > 1 || point.RY < 0 || point.RY > 1 {
		return 0, 0, fmt.Errorf("无效的游戏客户区或标点")
	}
	x := min(area.Width-1, max(0, int(math.Round(point.RX*float64(area.Width)))))
	y := min(area.Height-1, max(0, int(math.Round(point.RY*float64(area.Height)))))
	return area.X + x, area.Y + y, nil
}

func Calibrate(area ClientArea, x, y int) (model.ScreenPoint, error) {
	if area.Width <= 0 || area.Height <= 0 || x < area.X || y < area.Y || x >= area.X+area.Width || y >= area.Y+area.Height {
		return model.ScreenPoint{}, fmt.Errorf("鼠标不在游戏客户区内，请重试")
	}
	return model.ScreenPoint{RX: float64(x-area.X) / float64(area.Width), RY: float64(y-area.Y) / float64(area.Height), Calibrated: true}, nil
}

func ExecuteScreenClick(point model.ScreenPoint, io ScreenIO, wait func(time.Duration)) (result error) {
	return ExecuteScreenClickContext(context.Background(), point, io, wait)
}

func ExecuteScreenClickContext(ctx context.Context, point model.ScreenPoint, io ScreenIO, wait func(time.Duration)) (result error) {
	if !point.Calibrated {
		return ErrUncalibrated
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	area, err := io.ForegroundClient()
	if err != nil {
		return err
	}
	x, y, err := RelativeTarget(area, point)
	if err != nil {
		return err
	}
	check := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		next, err := io.ForegroundClient()
		if err != nil {
			return err
		}
		if next != area {
			return fmt.Errorf("游戏窗口已切换或移动，操作已取消")
		}
		return nil
	}
	release := func(action string) {
		var err error
		for attempt := 0; attempt < 8; attempt++ {
			err = io.Action(action, false)
			if err == nil {
				break
			}
		}
		result = errors.Join(result, err)
	}
	visible, err := io.CursorShown()
	if err != nil {
		return err
	}
	if !visible && !io.AltHeld() {
		defer func() { wait(35 * time.Millisecond); release("LALT") }()
		if err = io.Action("LALT", true); err != nil {
			return err
		}
		wait(45 * time.Millisecond)
	}
	if err = check(); err != nil {
		return err
	}
	if err = io.MoveTo(x, y); err != nil {
		return err
	}
	wait(35 * time.Millisecond)
	if err = check(); err != nil {
		return err
	}
	defer release("MOUSE_LEFT")
	if err = io.Action("MOUSE_LEFT", true); err != nil {
		return err
	}
	wait(30 * time.Millisecond)
	return nil
}
