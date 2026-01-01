package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Email       string `yaml:"email"`
	Password    string `yaml:"password"`
	LoginPage   string `yaml:"login_page"`
	MessagePage string `yaml:"message_page"`
}


func LoadConfig() Config {
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		panic(err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		panic(err)
	}

	return cfg
}
