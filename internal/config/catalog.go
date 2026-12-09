package config

import (
	_ "embed"
	"encoding/json"
	"math"

	"example.com/petit-planet-suite/internal/model"
)

//go:embed catalog.json
var catalogJSON []byte

type CameraMode struct {
	Name  string  `json:"name"`
	Curve float64 `json:"curve"`
}

type PresetInfo struct {
	Name      string `json:"name"`
	SwapFaces bool   `json:"swapFaces"`
	Ecosystem string `json:"ecosystem"`
}

type controllerCatalog struct {
	Buttons        []string                           `json:"buttons"`
	Sticks         map[string]model.Action            `json:"sticks"`
	ButtonLabels   map[string]map[string]string       `json:"buttonLabels"`
	LayerLabels    map[string]map[string]string       `json:"layerLabels"`
	ButtonSuffixes map[string]map[string]string       `json:"buttonSuffixes"`
	Semantics      map[string]string                  `json:"semantics"`
	Layers         map[string]map[string]model.Action `json:"layers"`
	Presets        map[string]PresetInfo              `json:"presets"`
	CameraModes    map[string]CameraMode              `json:"cameraModes"`
	CameraSpeeds   []float64                          `json:"cameraSpeeds"`
	CursorSpeeds   []float64                          `json:"cursorSpeeds"`
}

var Catalog = func() controllerCatalog {
	var result controllerCatalog
	if err := json.Unmarshal(catalogJSON, &result); err != nil {
		panic(err)
	}
	return result
}()

func Preset(id string) model.Settings {
	settings := Defaults()
	preset := Catalog.Presets[id]
	if preset.Name == "" {
		return settings
	}
	settings.Profile = preset.Name
	settings.SelectedEcosystem = preset.Ecosystem
	if preset.SwapFaces {
		for _, layer := range settings.Layers {
			for _, pair := range [][2]string{{"south", "east"}, {"west", "north"}} {
				first, firstOK := layer[pair[0]]
				second, secondOK := layer[pair[1]]
				delete(layer, pair[0])
				delete(layer, pair[1])
				if secondOK {
					layer[pair[0]] = second
				}
				if firstOK {
					layer[pair[1]] = first
				}
			}
		}
	}
	return settings
}

func Binding(settings model.Settings, layer, button string) model.Action {
	if stick, ok := Catalog.Sticks[button]; ok {
		return stick
	}
	if action, ok := settings.Layers[layer][button]; ok {
		return action
	}
	if button == "rb" && layer == "rb" {
		if action := settings.Layers["base"][button]; action.Mode != "tap" && action.Key != "" {
			return action
		}
	}
	return model.Action{Mode: "hold"}
}

func BindingLabel(action model.Action, layer, button string) string {
	if action.Key == "" {
		return "未设置"
	}
	label := Catalog.ButtonLabels[button][action.Key]
	if label == "" {
		label = Catalog.LayerLabels[layer][action.Key]
	}
	if label == "" {
		label = Catalog.Semantics[action.Key]
	}
	if label == "" {
		label = action.Key
	}
	return label + Catalog.ButtonSuffixes[layer][button]
}

func nearestLevel(value float64, speeds []float64) int {
	best := 0
	for index := range speeds {
		if math.Abs(speeds[index]-value) < math.Abs(speeds[best]-value) {
			best = index
		}
	}
	return best + 1
}

func nearestCameraMode(curve float64) string {
	bestID := "classic"
	bestDistance := math.Abs(Catalog.CameraModes[bestID].Curve - curve)
	for id, mode := range Catalog.CameraModes {
		distance := math.Abs(mode.Curve - curve)
		if distance < bestDistance || (distance == bestDistance && bestID != "classic" && id < bestID) {
			bestID, bestDistance = id, distance
		}
	}
	return bestID
}

func deriveControls(settings *model.Settings) {
	settings.CameraSensitivity = Catalog.CameraSpeeds[settings.CameraLevel-1]
	settings.CursorSpeed = Catalog.CursorSpeeds[settings.CursorLevel-1]
	settings.ResponseCurve = Catalog.CameraModes[settings.CameraMode].Curve
}

func SyncControls(settings model.Settings) (model.Settings, error) {
	if err := Validate(settings); err != nil {
		return model.Settings{}, err
	}
	deriveControls(&settings)
	return Normalize(settings), nil
}
