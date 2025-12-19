package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
)

const (
	FILE_PATH        = ".mycli"
	CONFIG_FILE_NAME = "config"
	CONFIG_FILE_TYPE = "yaml"
)

type Config struct {
	Primary struct {
		ApiKey string `mapstructure:"api-key"`
	} `mapstructure:"primary"`
}

func LoadConfig() (*Config, error) {
	if err := CreateConfig(); err != nil {
		return nil, err
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configDir := filepath.Join(homeDir, FILE_PATH)

	viper.AddConfigPath(configDir)
	viper.SetConfigName(CONFIG_FILE_NAME)
	viper.SetConfigType(CONFIG_FILE_TYPE)

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

func CreateConfig() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	configDir := filepath.Join(homeDir, FILE_PATH)

	fileNameType := CONFIG_FILE_NAME + "." + CONFIG_FILE_TYPE
	configPath := filepath.Join(configDir, fileNameType)

	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		err = os.MkdirAll(configDir, 0o755)
		if err != nil {
			return err
		}
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		defaultConfig := Config{}
		defaultConfig.Primary.ApiKey = ""

		f, err := os.Create(configPath)
		if err != nil {
			return err
		}
		defer f.Close()

		enc := yaml.NewEncoder(f)
		defer enc.Close()

		err = enc.Encode(defaultConfig)
		if err != nil {
			return err
		}
	}
	return nil
}

func SetApiKey(flagString string, value any) error {
	if err := CreateConfig(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	configDir := filepath.Join(homeDir, FILE_PATH, "config.yaml")

	viper.Set(flagString, value)
	if err := viper.WriteConfigAs(configDir); err != nil {
		return err
	}

	return nil
}
