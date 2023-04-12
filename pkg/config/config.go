package config

import (
	"fmt"
	"github.com/spf13/viper"
)

const (
	server = "localhost"
	port   = "3000"
)

var RemoteConfig *RemoteServer

type RemoteServer struct {
	Address string `mapstructure:"API_SERVER_ADDRESS"`
	Port    string `mapstructure:"API_SERVER_PORT"`
}

// NewRemoteConfig use viper to extract config from env-file and return a viper struct reference
func NewRemoteConfig(env string) error {
	v := viper.New()
	v.SetConfigType("dotenv") // REQUIRED if the config file does not have the extension in the name
	v.SetConfigName(env)      // name of config file (without extension)

	v.AddConfigPath(".") // optionally look for config in the working directory
	viper.AutomaticEnv()
	if err := v.ReadInConfig(); err != nil { // Find and read the config file
		return fmt.Errorf("fatal error config file: %v", err)
	}
	if err := v.Unmarshal(&RemoteConfig); err != nil {
		return err
	}
	return nil
}
