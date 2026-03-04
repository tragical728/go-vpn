package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type ServerConfig struct {
	Listen  string `yaml:"listen"`
	Key     string `yaml:"key"`
	TunName string `yaml:"tun"`
}

type ClientConfig struct {
	Server  string `yaml:"server"`
	Key     string `yaml:"key"`
	TunName string `yaml:"tun"`
}

func LoadServer(path string) (*ServerConfig, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg ServerConfig

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func LoadClient(path string) (*ClientConfig, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg ClientConfig

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
