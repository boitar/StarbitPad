package uinav

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

//go:embed default_nav.json
var defaultJSON []byte

type Profile struct {
	ID               string    `json:"id"`
	Calibrated       bool      `json:"calibrated"`
	Manual           bool      `json:"manual,omitempty"`
	Fingerprint      []Sample  `json:"fingerprint,omitempty"`
	RequireActiveTab bool      `json:"requireActiveTab,omitempty"`
	WrapTabs         bool      `json:"wrapTabs,omitempty"`
	Tabs             []Target  `json:"tabs,omitempty"`
	Nodes            []Target  `json:"nodes,omitempty"`
	NodesTab         string    `json:"nodesTab,omitempty"`
	NodeAxis         Direction `json:"nodeAxis,omitempty"`
	LinearNodes      bool      `json:"linearNodes,omitempty"`
	ClickOnMove      bool      `json:"clickOnMove,omitempty"`
	ScrollTarget     *Anchor    `json:"scrollTarget,omitempty"`
	ScrollRedirectX  float64    `json:"scrollRedirectX,omitempty"`
	ScrollWithRight  bool       `json:"scrollWithRight,omitempty"`
	Popup            *PopupSpec `json:"popup,omitempty"`
}

type PopupSpec struct {
	Fingerprint []Sample      `json:"fingerprint"`
	Actions     []PopupAction `json:"actions"`
}

type PopupAction struct {
	ID      string   `json:"id"`
	Slot    int      `json:"slot"`
	Samples []Sample `json:"samples"`
	Click   Anchor   `json:"click"`
	Badge   Anchor   `json:"badge"`
}

type Target struct {
	ID        string               `json:"id"`
	Point     Anchor               `json:"point"`
	Highlight *Sample              `json:"highlight,omitempty"`
	Inactive  *ColorRule           `json:"inactive,omitempty"`
	Neighbors map[Direction]string `json:"neighbors,omitempty"`
}

type Profiles struct {
	Pages []Profile `json:"profiles"`
}

func LoadProfiles(executable string) (Profiles, error) {
	profiles, err := parseProfiles(bytes.NewReader(defaultJSON))
	if err != nil {
		return Profiles{}, fmt.Errorf("embedded navigation profiles: %w", err)
	}
	path := filepath.Join(filepath.Dir(executable), "ui-nav.json")
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return profiles, nil
	}
	if err != nil {
		return profiles, err
	}
	defer file.Close()
	const maxConfigBytes = 1 << 20
	data, err := io.ReadAll(io.LimitReader(file, maxConfigBytes+1))
	if err != nil {
		return profiles, fmt.Errorf("%s: %w", path, err)
	}
	if len(data) > maxConfigBytes {
		return profiles, fmt.Errorf("%s exceeds %d bytes", path, maxConfigBytes)
	}
	override, err := parseProfiles(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
	if err != nil {
		return profiles, fmt.Errorf("%s: %w", path, err)
	}
	merged := Profiles{Pages: slices.Clone(profiles.Pages)}
	for _, page := range override.Pages {
		index := slices.IndexFunc(merged.Pages, func(existing Profile) bool { return existing.ID == page.ID })
		if index < 0 {
			merged.Pages = append(merged.Pages, page)
		} else {
			merged.Pages[index] = page
		}
	}
	if err := merged.validate(); err != nil {
		return profiles, fmt.Errorf("%s: %w", path, err)
	}
	return merged, nil
}

func parseProfiles(reader io.Reader) (Profiles, error) {
	var profiles Profiles
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&profiles); err != nil {
		return Profiles{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return Profiles{}, fmt.Errorf("expected one JSON object")
	}
	if profiles.Pages == nil {
		return Profiles{}, fmt.Errorf("expected a profiles array")
	}
	if err := profiles.validate(); err != nil {
		return Profiles{}, err
	}
	return profiles, nil
}

func (profiles Profiles) validate() error {
	seen := make(map[string]bool)
	manual := 0
	for _, page := range profiles.Pages {
		if page.ID == "" || seen[page.ID] {
			return fmt.Errorf("invalid or duplicate profile ID %q", page.ID)
		}
		seen[page.ID] = true
		if !page.Calibrated {
			continue
		}
		if page.Manual {
			manual++
			if len(page.Nodes) == 0 || len(page.Fingerprint) != 0 || len(page.Tabs) != 0 || page.NodesTab != "" || page.ClickOnMove || page.RequireActiveTab || page.Popup != nil {
				return fmt.Errorf("%s: manual profiles require nodes and explicit clicks", page.ID)
			}
		} else if len(page.Fingerprint) == 0 {
			return fmt.Errorf("%s: calibrated profiles require a fingerprint", page.ID)
		}
		if page.RequireActiveTab && len(page.Tabs) < 2 {
			return fmt.Errorf("%s: active tab required without multiple tabs", page.ID)
		}
		if page.NodeAxis != "" && page.NodeAxis != Up && page.NodeAxis != Left {
			return fmt.Errorf("%s: nodeAxis must be up or left", page.ID)
		}
		if page.ScrollRedirectX < 0 || (page.ScrollRedirectX > 0 && page.ScrollTarget == nil) ||
			(page.ScrollTarget != nil && !page.ScrollTarget.valid()) {
			return fmt.Errorf("%s: invalid scroll target", page.ID)
		}
		for _, sample := range page.Fingerprint {
			if !sample.valid() {
				return fmt.Errorf("%s: invalid fingerprint sample", page.ID)
			}
		}
		if err := validateTargets(page.Nodes, false); err != nil {
			return fmt.Errorf("%s nodes: %w", page.ID, err)
		}
		if err := validateTargets(page.Tabs, true); err != nil {
			return fmt.Errorf("%s tabs: %w", page.ID, err)
		}
		if page.NodesTab != "" {
			if len(page.Nodes) == 0 || !slices.ContainsFunc(page.Tabs, func(tab Target) bool { return tab.ID == page.NodesTab }) {
				return fmt.Errorf("%s: nodesTab %q must match a tab ID", page.ID, page.NodesTab)
			}
		}
		if page.Popup != nil {
			if err := validatePopup(page.Popup); err != nil {
				return fmt.Errorf("%s popup: %w", page.ID, err)
			}
		}
	}
	if manual > 1 {
		return fmt.Errorf("expected at most one manual profile")
	}
	return nil
}

func validateTargets(targets []Target, tabs bool) error {
	seen := make(map[string]bool)
	for _, target := range targets {
		if target.ID == "" || seen[target.ID] || !target.Point.valid() {
			return fmt.Errorf("invalid or duplicate target %q", target.ID)
		}
		seen[target.ID] = true
		if (tabs && target.Highlight == nil) || (target.Highlight != nil && !target.Highlight.valid()) ||
			(target.Inactive != nil && (target.Highlight == nil || !target.Inactive.valid())) {
			return fmt.Errorf("invalid highlight on %q", target.ID)
		}
	}
	for _, target := range targets {
		for direction, next := range target.Neighbors {
			if !direction.valid() || !seen[next] || target.ID == next {
				return fmt.Errorf("invalid neighbor %q on %q", next, target.ID)
			}
		}
	}
	return nil
}

func validatePopup(popup *PopupSpec) error {
	if len(popup.Fingerprint) == 0 {
		return fmt.Errorf("popup requires fingerprint samples")
	}
	for _, sample := range popup.Fingerprint {
		if !sample.valid() {
			return fmt.Errorf("invalid popup fingerprint sample")
		}
	}
	if len(popup.Actions) == 0 || len(popup.Actions) > 3 {
		return fmt.Errorf("popup requires 1..3 actions")
	}
	seenID := make(map[string]bool)
	seenSlot := make(map[int]bool)
	for _, action := range popup.Actions {
		if action.ID == "" || seenID[action.ID] {
			return fmt.Errorf("invalid or duplicate popup action %q", action.ID)
		}
		seenID[action.ID] = true
		if action.Slot < 0 || action.Slot > 2 || seenSlot[action.Slot] {
			return fmt.Errorf("invalid or duplicate popup action slot %d", action.Slot)
		}
		seenSlot[action.Slot] = true
		if len(action.Samples) == 0 || !action.Click.valid() || !action.Badge.valid() {
			return fmt.Errorf("popup action %q requires samples, click, and badge anchors", action.ID)
		}
		for _, sample := range action.Samples {
			if !sample.valid() {
				return fmt.Errorf("invalid sample on popup action %q", action.ID)
			}
		}
	}
	return nil
}
