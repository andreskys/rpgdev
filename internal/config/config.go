package config

import (
    "encoding/json"
    "os"
    "path/filepath"
)

type Config struct {
    OllamaURL   string `json:"ollama_url"`
    Model       string `json:"model"`
    TestCommand string `json:"test_command"`
    SourceDir   string `json:"source_dir"`
    GitEnabled  bool   `json:"git_enabled"`
}

var defaultConfig = Config{
    OllamaURL:   "http://localhost:11434",
    Model:       "qwen2.5-coder",
    TestCommand: "npm test",
    SourceDir:   "./src",
    GitEnabled:  true,
}

func GetConfigPath() string {
    return filepath.Join(".", "config.json")
}

func LoadOrCreate() (*Config, error) {
    path := GetConfigPath()

    data, err := os.ReadFile(path)
    if err != nil {
        if os.IsNotExist(err) {
            cfg := defaultConfig
            if err := cfg.Save(); err != nil {
                return nil, err
            }
            return &cfg, nil
        }
        return nil, err
    }

    var cfg Config
    if err := json.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }

    return &cfg, nil
}

func (c *Config) Save() error {
    path := GetConfigPath()
    data, err := json.MarshalIndent(c, "", "  ")
    if err != nil {
        return err
    }
    return os.WriteFile(path, data, 0644)
}