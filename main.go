package main

import (
	"github.com/joho/godotenv"
	"log"
	"os"
	"users-cli/cmd"
	"users-cli/pkg/config"
)

func main() {
	//err := config.NewRemoteConfig(".env")
	//if err != nil {
	//	log.Fatalf("%v", err)
	//}
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading %s file, err =%v", ".env", err)
	}

	if os.Getenv("API_SERVER_ADDRESS") == "" || os.Getenv("API_SERVER_PORT") == "" {
		log.Fatalf("missing definition of API_SERVER_ADDRESS or API_SERVER_PORT env variables, or not defined in %s file", ".env")
	}

	remote := new(config.RemoteServer)
	remote.Address = os.Getenv("API_SERVER_ADDRESS")
	remote.Port = os.Getenv("API_SERVER_PORT")

	config.RemoteConfig = remote

	config.SecretsConfig = config.NewSecretsConfig(".")

	cmd.Run()
}
