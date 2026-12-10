package uinav

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExternalProfilesOverrideAndFallback(t *testing.T) {
	directory := t.TempDir()
	executable := filepath.Join(directory, "mapper.exe")
	override := filepath.Join(directory, "ui-nav.json")
	profiles, err := LoadProfiles(executable)
	if err != nil || len(profiles.Pages) != 8 || !profiles.Pages[0].Calibrated {
		t.Fatalf("missing override should load eight defaults: %+v, err=%v", profiles, err)
	}
	data := `{"profiles":[{"id":"settings","calibrated":false},{"id":"custom","calibrated":false}]}`
	if err := os.WriteFile(override, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	profiles, err = LoadProfiles(executable)
	if err != nil || len(profiles.Pages) != 9 || profiles.Pages[0].Calibrated || profiles.Pages[8].ID != "custom" {
		t.Fatalf("override did not replace by ID and preserve other profiles: %+v, err=%v", profiles, err)
	}
	badOverrides := []string{
		`{"profiles": [`,
		`{"profiles":[{"id":"phone","calibrated":true}]}`,
		`{"profiles": []} []`,
		`{"profiles":[{"id":"settings","calibrated":false,"badKey":true}]}`,
		`{"profiles":[{"id":"settings","calibrated":true,"fingerprint":[{"point":{"at":"center"},"color":{"rgb":[1,2]}}]}]}`,
		`{"profiles":[{"id":"second-manual","calibrated":true,"manual":true,"nodes":[{"id":"one","point":{"at":"center"}}]}]}`,
		`{"profiles":[{"id":"footprints","calibrated":true,"fingerprint":[{"point":{"at":"center"},"color":{"rgb":[1,2,3]}}],"tabs":[{"id":"a","point":{"at":"center"},"highlight":{"point":{"at":"center"},"color":{"rgb":[1,2,3]}}}],"nodes":[{"id":"n","point":{"at":"center"}}],"nodesTab":"missing"}]}`,
	}
	for _, data := range badOverrides {
		if err := os.WriteFile(override, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		profiles, err = LoadProfiles(executable)
		if err == nil || len(profiles.Pages) != 8 || !profiles.Pages[0].Calibrated {
			t.Fatalf("invalid override should atomically fall back: %s, err=%v", data, err)
		}
	}
}
