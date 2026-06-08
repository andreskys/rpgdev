package config

import (
    "encoding/json"
    "os"
    "testing"
)

func setupTempDir(t *testing.T) {
    t.Helper()
    tmp := t.TempDir()
    orig, err := os.Getwd()
    if err != nil {
        t.Fatalf("failed to get cwd: %v", err)
    }
    if err := os.Chdir(tmp); err != nil {
        t.Fatalf("failed to chdir: %v", err)
    }
    t.Cleanup(func() {
        _ = os.Chdir(orig)
    })
}

func TestLoadOrCreate_ConfigNotExists(t *testing.T) {
    setupTempDir(t)

    cfg, err := LoadOrCreate()
    if err != nil {
        t.Fatalf("LoadOrCreate failed: %v", err)
    }

    if cfg.OllamaURL != defaultConfig.OllamaURL {
        t.Errorf("Expected OllamaURL %s, got %s", defaultConfig.OllamaURL, cfg.OllamaURL)
    }
    if cfg.Model != "qwen2.5-coder" {
        t.Errorf("Expected model qwen2.5-coder, got %s", cfg.Model)
    }
    if cfg.TestCommand != "npm test" {
        t.Errorf("Expected test_command npm test, got %s", cfg.TestCommand)
    }
    if cfg.SourceDir != "./src" {
        t.Errorf("Expected SourceDir ./src, got %s", cfg.SourceDir)
    }
    if !cfg.GitEnabled {
        t.Errorf("Expected GitEnabled true, got false")
    }

    path := GetConfigPath()
    if _, err := os.Stat(path); os.IsNotExist(err) {
        t.Error("config.json should have been created")
    }
}

func TestLoadOrCreate_ValidConfig(t *testing.T) {
    setupTempDir(t)

    custom := Config{
        OllamaURL:   "http://custom:11434",
        Model:       "codellama",
        TestCommand: "go test ./...",
        SourceDir:   "./code",
        GitEnabled:  false,
    }
    data, err := json.MarshalIndent(custom, "", "  ")
    if err != nil {
        t.Fatalf("failed to marshal custom config: %v", err)
    }
    if err := os.WriteFile(GetConfigPath(), data, 0644); err != nil {
        t.Fatalf("failed to write config.json: %v", err)
    }

    cfg, err := LoadOrCreate()
    if err != nil {
        t.Fatalf("LoadOrCreate failed: %v", err)
    }

    if cfg.OllamaURL != custom.OllamaURL {
        t.Errorf("OllamaURL mismatch: want %s, got %s", custom.OllamaURL, cfg.OllamaURL)
    }
    if cfg.Model != custom.Model {
        t.Errorf("Model mismatch: want %s, got %s", custom.Model, cfg.Model)
    }
    if cfg.TestCommand != custom.TestCommand {
        t.Errorf("TestCommand mismatch: want %s, got %s", custom.TestCommand, cfg.TestCommand)
    }
    if cfg.SourceDir != custom.SourceDir {
        t.Errorf("SourceDir mismatch: want %s, got %s", custom.SourceDir, cfg.SourceDir)
    }
    if cfg.GitEnabled != custom.GitEnabled {
        t.Errorf("GitEnabled mismatch: want %v, got %v", custom.GitEnabled, cfg.GitEnabled)
    }
}