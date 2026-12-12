package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAndValidateConfigWithoutExternalResourceFiles(t *testing.T) {
	contents := `{
		"dir":"./resources",
		"resources":{"char":{"type":"chinese","text":[]}},
		"builder":{"click_config_maps":{"click-default-ch":{"version":"0.0.1","language":"chinese"}}}
	}`
	path := filepath.Join(t.TempDir(), "gocaptcha.json")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cfg.Builder.ClickConfigMaps["click-default-ch"]; !ok {
		t.Fatal("click-default-ch configuration was not loaded")
	}
	if err := Validate(cfg); err != nil {
		t.Fatalf("configuration without external files must validate: %v", err)
	}
}
