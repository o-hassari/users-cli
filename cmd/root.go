package cmd

import (
	"fmt"
	"github.com/urfave/cli/v2"
	"log"
	"os"
)

var rootCmd = &cli.App{
	Name:  "users-api",
	Usage: "Simple CLI making actions using http to an api server.",
	Action: func(*cli.Context) error {
		fmt.Println("Main")
		return nil
	},
}

func Run() {
	if err := rootCmd.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
