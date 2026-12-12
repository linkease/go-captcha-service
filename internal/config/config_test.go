package config

import (
	"os"
	"path/filepath"
	"testing"
)

func validMemoryConfig() Config {
	return Config{
		HTTPPort:       "8080",
		GRPCPort:       "50051",
		CacheType:      "memory",
		CacheTTL:       60,
		RateLimitQPS:   1000,
		RateLimitBurst: 1000,
		APIKeys:        []string{"key1"},
	}
}

func TestLoad(t *testing.T) {
	configContent := `{
		"http_host":"0.0.0.0","http_port":"8080",
		"grpc_host":"0.0.0.0","grpc_port":"50051",
		"cache_type":"memory","cache_ttl":60,
		"rate_limit_qps":1000,"rate_limit_burst":1000,
		"api_keys":["key1","key2"]
	}`
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(configContent), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPHost != "0.0.0.0" || cfg.CacheType != "memory" || len(cfg.APIKeys) != 2 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestValidateMemoryConfigWithoutExternalServices(t *testing.T) {
	cfg := validMemoryConfig()
	if err := Validate(cfg); err != nil {
		t.Fatalf("memory config must not require etcd or another external service: %v", err)
	}

	cfg.APIKeys = nil
	if err := Validate(cfg); err != nil {
		t.Fatalf("public-only configuration may omit API keys: %v", err)
	}

	cfg.APIKeys = []string{""}
	if err := Validate(cfg); err == nil {
		t.Fatal("empty API key must be rejected")
	}
}

func TestDynamicConfigHotUpdate(t *testing.T) {
	dc := &DynamicConfig{Config: validMemoryConfig(), hotCbsHooks: make(map[string]HandleHotCallbackFunc)}
	updated := validMemoryConfig()
	updated.APIKeys = []string{"key2", "key3"}
	updated.RateLimitQPS = 2000
	updated.RateLimitBurst = 2000

	if err := dc.HotUpdate(updated); err != nil {
		t.Fatal(err)
	}
	cfg := dc.Get()
	if cfg.RateLimitQPS != 2000 || len(cfg.APIKeys) != 2 || cfg.APIKeys[0] != "key2" {
		t.Fatalf("hot update not applied: %+v", cfg)
	}
}
