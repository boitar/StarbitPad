package model

type Action struct {
	Key   string `json:"key"`
	Mode  string `json:"mode"`
	Label string `json:"label,omitempty"`
}

type ScreenPoint struct {
	RX         float64 `json:"rx"`
	RY         float64 `json:"ry"`
	Calibrated bool    `json:"calibrated"`
}

type MenuSector struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Key  string `json:"key,omitempty"`
	ScreenPoint
}

type QuickMenu struct {
	Enabled bool         `json:"enabled"`
	Style   string       `json:"style"`
	HoldMs  int          `json:"holdMs"`
	Opacity float64      `json:"opacity"`
	Sectors []MenuSector `json:"sectors"`
	Home    ScreenPoint  `json:"home"`
}

type QuickMenuState struct {
	Visible  bool `json:"visible"`
	Selected int  `json:"selected"`
}

type Settings struct {
	SchemaVersion     int                          `json:"schemaVersion"`
	Profile           string                       `json:"profile"`
	SelectedDevice    string                       `json:"selectedDevice"`
	SelectedEcosystem string                       `json:"selectedEcosystem"`
	Layers            map[string]map[string]Action `json:"layers"`
	CameraSensitivity float64                      `json:"cameraSensitivity"`
	VerticalScale     float64                      `json:"verticalScale"`
	ResponseCurve     float64                      `json:"responseCurve"`
	CursorSpeed       float64                      `json:"cursorSpeed"`
	CameraMode        string                       `json:"cameraMode"`
	CameraLevel       int                          `json:"cameraLevel"`
	CursorLevel       int                          `json:"cursorLevel"`
	AutoCursor        bool                         `json:"autoCursorDetect"`
	ClickReleaseAlt   bool                         `json:"autoReleaseAltOnClick"`
	LeftDeadzone      float64                      `json:"leftDeadzone"`
	RightDeadzone     float64                      `json:"rightDeadzone"`
	TriggerThreshold  float64                      `json:"triggerThreshold"`
	InvertY           bool                         `json:"invertY"`
	Vibration         bool                         `json:"vibration"`
	GlobalTest        bool                         `json:"globalTest"`
	MappingEnabled    bool                         `json:"mappingEnabled"`
	SoundEnabled      bool                         `json:"soundEnabled"`
	ToggleOverlayKey  string                       `json:"toggleOverlayKey"`
	OverlayEnabled    bool                         `json:"overlayEnabled"`
	OverlayPosition   string                       `json:"overlayPosition"`
	OverlayOpacity    float64                      `json:"overlayOpacity"`
	OverlayCompact    bool                         `json:"overlayCompact"`
	QuickMenu         QuickMenu                    `json:"quickMenu"`
}

type GamepadState struct {
	CursorVisible bool            `json:"cursorVisible"`
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Ecosystem     string          `json:"ecosystem"`
	Axes          [4]float64      `json:"axes"`
	Triggers      [2]float64      `json:"triggers"`
	Buttons       map[string]bool `json:"buttons"`
}

type Device struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Ecosystem string `json:"ecosystem"`
}

type Snapshot struct {
	Settings             Settings       `json:"settings"`
	Devices              []Device       `json:"devices"`
	Gamepad              GamepadState   `json:"gamepad"`
	Connected            bool           `json:"connected"`
	OverlayEnabled       bool           `json:"overlayEnabled"`
	Paused               bool           `json:"paused"`
	ActiveLayer          string         `json:"activeLayer"`
	CursorMode           bool           `json:"cursorMode"`
	ToolRing             bool           `json:"toolRing"`
	QuickMenu            QuickMenuState `json:"quickMenu"`
	Notice               string         `json:"notice"`
	CalibrationRemaining int            `json:"calibrationRemaining"`
	SDLAvailable         bool           `json:"sdlAvailable"`
	SDLVersion           string         `json:"sdlVersion"`
	BLEStatus            string         `json:"bleStatus"`
	BLEDevices           []BLEDevice    `json:"bleDevices"`
	LastError            string         `json:"lastError"`
}

type BLEDevice struct {
	Address string `json:"address"`
	Name    string `json:"name"`
	RSSI    int    `json:"rssi"`
}
