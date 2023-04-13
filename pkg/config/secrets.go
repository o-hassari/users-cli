package config

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/viper"
	"log"
	"os"
	"path"
	"users-cli/pkg/http"
)

const configFile = "secrets"

var SecretsConfig *viper.Viper

type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// NewSecretsConfig use viper to extract config from env-file and return a viper struct reference
func NewSecretsConfig(absPath string) *viper.Viper {
	err := checkConfFileExist(absPath)
	if os.IsNotExist(err) {
		err := createConfig(absPath)
		if err != nil {
			log.Fatal(err)
		}
	}

	v := viper.New()
	v.SetConfigType("json")     // REQUIRED if the config file does not have the extension in the name
	v.SetConfigName(configFile) // name of config file (without extension)

	v.AddConfigPath(absPath) // optionally look for config in the working directory

	if err := v.ReadInConfig(); err != nil { // Find and read the config file
		log.Fatalf("fatal error config file: %v", err)
	}
	return v
}

func checkConfFileExist(absPath string) error {
	_, err := os.Stat(path.Join(absPath, configFile+".json"))
	return err
}

func createConfig(absPath string) error {
	absPathFileName := path.Join(absPath, configFile+".json")
	var suffixMsg = "error while creating configuration file"
	config := Tokens{
		AccessToken:  "",
		RefreshToken: "",
	}

	buff, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("%v, err=%v", suffixMsg, err)
	}

	err = os.WriteFile(absPathFileName, buff, 0666)
	if err != nil {
		return fmt.Errorf("%v, err=%v", suffixMsg, err)
	}
	return err

}

func UpdateConfig(tokens http.TokensResponse) error {
	if tokens.AccessToken != "" {
		SecretsConfig.Set("access_token", tokens.AccessToken)
	} else {
		SecretsConfig.Set("access_token", SecretsConfig.Get("access_token").(string))
	}

	if tokens.RefreshToken != "" {
		SecretsConfig.Set("refresh_token", tokens.RefreshToken)
	} else {
		SecretsConfig.Set("refresh_token", SecretsConfig.Get("refresh_token").(string))
	}

	err := SecretsConfig.WriteConfig()
	if err != nil {
		return fmt.Errorf("error while updating configuration file, err=%v", err)
	}
	return err
}

func DeleteSecrets(secrets map[string]bool) error {
	if secrets["access_token"] == true {
		SecretsConfig.Set("access_token", "")
	} else {
		SecretsConfig.Set("access_token", SecretsConfig.Get("access_token").(string))
	}

	if secrets["refresh_token"] == true {
		SecretsConfig.Set("refresh_token", "")
	} else {
		SecretsConfig.Set("refresh_token", SecretsConfig.Get("refresh_token").(string))
	}

	if err := SecretsConfig.WriteConfig(); err != nil {
		return fmt.Errorf("error while updating configuration file, err=%v", err)
	}

	return nil
}
