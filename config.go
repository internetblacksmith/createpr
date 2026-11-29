package main

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the configuration for createpr
type Config struct {
	DefaultBase   string `yaml:"default_base"`
	DefaultRemote string `yaml:"default_remote"`
	ExpandDiff    bool   `yaml:"expand_diff"`
	Browser       string `yaml:"browser"`
	Service       string `yaml:"service"` // github, gitlab, bitbucket
}

// LoadConfig loads configuration from .createpr.yml or .createpr.yaml
func LoadConfig() (*Config, error) {
	config := &Config{
		DefaultRemote: "origin", // Default for backward compatibility
	}
	
	// Look for config file in current directory
	configFiles := []string{".createpr.yml", ".createpr.yaml"}
	
	for _, filename := range configFiles {
		if _, err := os.Stat(filename); err == nil {
			data, err := os.ReadFile(filename)
			if err != nil {
				return config, err
			}
			
			if err := yaml.Unmarshal(data, config); err != nil {
				return config, err
			}
			
			return config, nil
		}
	}
	
	// Also check home directory
	homeDir, err := os.UserHomeDir()
	if err == nil {
		for _, filename := range configFiles {
			configPath := filepath.Join(homeDir, filename)
			if _, err := os.Stat(configPath); err == nil {
				data, err := os.ReadFile(configPath)
				if err != nil {
					return config, err
				}
				
				if err := yaml.Unmarshal(data, config); err != nil {
					return config, err
				}
				
				return config, nil
			}
		}
	}
	
	// Return default config if no config file found
	return config, nil
}