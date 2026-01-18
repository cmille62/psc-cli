package utils

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/cmille62/psc-cli/config"
	"github.com/spf13/viper"
)

func PromptInput(reader *bufio.Reader, label string, defaultValue string) (string, error) {
	if defaultValue != "" {
		fmt.Printf("%s [%s]: ", label, defaultValue)
	} else {
		fmt.Printf("%s: ", label)
	}

	text, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	text = strings.TrimSpace(text)
	if text == "" && defaultValue != "" {
		return defaultValue, nil
	}

	return text, nil
}

func LoadConfig(reader *bufio.Reader, key string, defaultValue string) (string, error) {
	viper.SetDefault(key, defaultValue)

	viper.SetConfigName("config")
	viper.AddConfigPath(".")

	err := viper.ReadInConfig()
	if err != nil {
		//
	}

	variable := viper.GetString(key)

	if strings.TrimSpace(variable) == "" {
		variable, err = PromptInput(reader, fmt.Sprintf("Enter %s %s", config.CLIName, key), defaultValue)
		if err != nil {
			return "", fmt.Errorf("error reading %s: %v", "", err)
		}
	}

	return variable, nil
}

func LoadConfigValue(reader *bufio.Reader, key string, defaultValue string) (string, error) {
	viper.SetDefault(key, defaultValue)

	viper.SetConfigName("config")
	viper.AddConfigPath(".")

	err := viper.ReadInConfig()
	if err != nil {
		//
	}

	variable := viper.GetString(key)

	return variable, nil
}
