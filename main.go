package main

import (
	"log"
	"users-cli/cmd"
	"users-cli/pkg/config"
)

func main() {
	err := config.NewRemoteConfig(".env")
	if err != nil {
		log.Fatalf("%v", err)
	}

	config.SecretsConfig = config.NewSecretsConfig(".")

	cmd.Run()
}
