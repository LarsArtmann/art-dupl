package artdupl

import (
	"encoding/json"
	"testing"
)

// TestConvertOptionsToConfig_CarriesTypeLoadWorkers pins that the SDK option
// reaches the detector's configuration.
func TestConvertOptionsToConfig_CarriesTypeLoadWorkers(t *testing.T) {
	t.Parallel()

	opts := DefaultOptions()
	opts.TypeLoadWorkers = 4

	if got := convertOptionsToConfig(opts).TypeLoadWorkers; got != 4 {
		t.Errorf("detectorConfig.TypeLoadWorkers = %d, want 4", got)
	}
}

// TestDefaultOptions_LoadsModulesOneAtATime pins the SDK default: an Options
// value that never set the field loads modules one at a time.
func TestDefaultOptions_LoadsModulesOneAtATime(t *testing.T) {
	t.Parallel()

	if got := DefaultOptions().TypeLoadWorkers; got != 0 {
		t.Errorf("DefaultOptions().TypeLoadWorkers = %d, want 0 (one module at a time)", got)
	}
}

// TestOptions_TypeLoadWorkersSurvivesJSON pins the option's wire name: a
// serialized Options value carries the worker count as type_load_workers.
func TestOptions_TypeLoadWorkersSurvivesJSON(t *testing.T) {
	t.Parallel()

	opts := DefaultOptions()
	opts.TypeLoadWorkers = 3

	encoded, err := json.Marshal(opts)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded Options

	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.TypeLoadWorkers != 3 {
		t.Errorf("TypeLoadWorkers after a JSON round trip = %d, want 3", decoded.TypeLoadWorkers)
	}
}
