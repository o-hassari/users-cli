package cmd

import (
	"github.com/urfave/cli/v2"
	"log"
	"os"
)

var rootCmd = &cli.App{
	Name:                 "users-api",
	Usage:                "Simple CLI making actions using http to an api server.",
	EnableBashCompletion: true,
}

func Run() {
	if err := rootCmd.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
