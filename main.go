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
	//var conf pkg.Configuration
	//not working
	//if err := pkg.Config.Unmarshal(&conf); err != nil {
	//	log.Println(err)
	//}
	//fmt.Println(config.Config.Get("server.address"), config.Config.Get("server.port"), config.Config.Get("tokens.access_token"), config.Config.Get("tokens.refresh_token"))
	//fmt.Println("Config file used: ", config.RemoteConfig)
	//fmt.Println("Config file used: ", config.SecretsConfig.ConfigFileUsed())

	cmd.Run()

}

/*
//ex sub cmd
	app := &cli.App{
		Commands: []*cli.Command{
			{
				Name:    "add",
				Aliases: []string{"a"},
				Usage:   "add a task to the list",
				Action: func(cCtx *cli.Context) error {
					fmt.Println("added task: ", cCtx.Args().First())
					return nil
				},
			},
			{
				Name:    "complete",
				Aliases: []string{"c"},
				Usage:   "complete a task on the list",
				Action: func(cCtx *cli.Context) error {
					fmt.Println("completed task: ", cCtx.Args().First())
					return nil
				},
			},
			{
				Name:    "template",
				Aliases: []string{"t"},
				Usage:   "options for task templates",
				Subcommands: []*cli.Command{
					{
						Name:  "add",
						Usage: "add a new template",
						Action: func(cCtx *cli.Context) error {
							fmt.Println("new task template: ", cCtx.Args().First())
							return nil
						},
					},
					{
						Name:  "remove",
						Usage: "remove an existing template",
						Action: func(cCtx *cli.Context) error {
							fmt.Println("removed task template: ", cCtx.Args().First())
							return nil
						},
					},
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
*/
