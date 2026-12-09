package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"example.com/petit-planet-suite/internal/model"
)

//go:embed quick-menu.json
var quickMenuJSON []byte

type MenuAction struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

var MenuCatalog = func() struct {
	Actions  []MenuAction      `json:"actions"`
	Defaults []string          `json:"defaults"`
	Radial   map[string]string `json:"radial"`
	Pad      map[string]string `json:"pad"`
} {
	var result struct {
		Actions  []MenuAction      `json:"actions"`
		Defaults []string          `json:"defaults"`
		Radial   map[string]string `json:"radial"`
		Pad      map[string]string `json:"pad"`
	}
	if err := json.Unmarshal(quickMenuJSON, &result); err != nil {
		panic(err)
	}
	return result
}()

var DefaultHomePoint = model.ScreenPoint{RX: 0.7345, RY: 0.0556, Calibrated: true}

func MenuSlot(id string, point model.ScreenPoint) model.MenuSector {
	for _, action := range MenuCatalog.Actions {
		if action.ID == id {
			sector := model.MenuSector{ID: id, Kind: action.Kind, Key: action.Key}
			if sector.Kind == "screen_click" {
				sector.ScreenPoint = point
			}
			return sector
		}
	}
	return model.MenuSector{ID: id}
}

func DefaultQuickMenu() model.QuickMenu {
	menu := model.QuickMenu{Enabled: true, Style: "radial", HoldMs: 160}
	menu.Home = DefaultHomePoint
	for _, id := range MenuCatalog.Defaults {
		point := model.ScreenPoint{}
		if id == "home" {
			point = menu.Home
		}
		menu.Sectors = append(menu.Sectors, MenuSlot(id, point))
	}
	return menu
}

func SetHomePoint(menu model.QuickMenu, point model.ScreenPoint) model.QuickMenu {
	menu.Sectors = slices.Clone(menu.Sectors)
	menu.Home = point
	for index := range menu.Sectors {
		if menu.Sectors[index].ID == "home" {
			menu.Sectors[index].ScreenPoint = point
		}
	}
	return menu
}

func NormalizeQuickMenu(menu model.QuickMenu) model.QuickMenu {
	if menu.Style == "" {
		menu.Style = "radial"
	}
	if menu.HoldMs == 0 {
		menu.HoldMs = 160
	}
	menu.Sectors = slices.Clone(menu.Sectors)
	for len(menu.Sectors) < 8 {
		menu.Sectors = append(menu.Sectors, MenuSlot(MenuCatalog.Defaults[len(menu.Sectors)], menu.Home))
	}
	for _, sector := range menu.Sectors {
		if sector.ID == "home" && sector.Calibrated {
			menu.Home = sector.ScreenPoint
			break
		}
	}
	for index := range menu.Sectors {
		if menu.Sectors[index].ID == "home" {
			menu.Sectors[index].ScreenPoint = menu.Home
		}
	}
	return menu
}

func ValidateQuickMenu(menu model.QuickMenu) error {
	if menu.Style != "radial" && menu.Style != "pad" {
		return fmt.Errorf("%w: unsupported quickMenu.style", ErrInvalidSetting)
	}
	if menu.HoldMs < 50 || menu.HoldMs > 2000 || len(menu.Sectors) != 8 {
		return fmt.Errorf("%w: invalid quickMenu timing or sectors", ErrInvalidSetting)
	}
	points := []model.ScreenPoint{menu.Home}
	for _, sector := range menu.Sectors {
		want := MenuSlot(sector.ID, sector.ScreenPoint)
		if want.Kind == "" || sector.Kind != want.Kind || sector.Key != want.Key {
			return fmt.Errorf("%w: invalid quickMenu action", ErrInvalidSetting)
		}
		points = append(points, sector.ScreenPoint)
	}
	for _, point := range points {
		if math.IsNaN(point.RX) || math.IsNaN(point.RY) || math.IsInf(point.RX, 0) || math.IsInf(point.RY, 0) || point.RX < 0 || point.RX > 1 || point.RY < 0 || point.RY > 1 {
			return fmt.Errorf("%w: invalid home coordinates", ErrInvalidSetting)
		}
	}
	return nil
}
