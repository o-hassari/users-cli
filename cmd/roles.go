package cmd

import (
	"fmt"
	"github.com/urfave/cli/v2"
	"users-cli/pkg/config"
	"users-cli/pkg/http"
)

var roles = &cli.Command{
	Name: "roles",

	Action: func(context *cli.Context) error {
		fmt.Println("Role")
		return nil
	},
}

var list = &cli.Command{
	Name:        "list",
	Usage:       "Make a get request to api using token and returns an array of roles",
	Description: "Get all Role.",
	Action: func(context *cli.Context) error {
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)

		roles, err := http.GetRoles(token, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err=%v", err)
		}
		fmt.Println(roles)
		return nil
	},
}

var get = &cli.Command{
	Name:        "get",
	Usage:       "Make a get request to api using token to get a role by id.",
	Description: "Get role by id.",
	Action: func(context *cli.Context) error {
		if context.String("role_id") == "" {
			return fmt.Errorf("%v must be set", roleIdFlag.Name)
		}
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)
		role, err := http.GetRoleById(token, roleId, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err=%v", err)
		}
		fmt.Println(role)
		return nil
	},
}
var roleId string

var roleIdFlag = &cli.StringFlag{
	Name:        "role_id",
	Usage:       "The id of role to fetch.",
	Destination: &roleId,
}

var create = &cli.Command{
	Name:        "create",
	Usage:       "Make a post request to api using token to create a role.",
	Description: "Create role.",
	Action: func(context *cli.Context) error {
		fmt.Println("Create")
		if context.String("name") == "" || context.String("description") == "" {
			return fmt.Errorf("%v and %v must be set", roleNameFlag.Name, roleDescriptionFlag.Name)
		}
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)
		role, err := http.CreateRole(roleName, roleDescription, token, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err=%v", err)
		}
		fmt.Println(role)
		return nil
	},
}

var roleName string
var roleDescription string

var roleNameFlag = &cli.StringFlag{
	Name:        "name",
	Usage:       "The name to set in created role.",
	Destination: &roleName,
}
var roleDescriptionFlag = &cli.StringFlag{
	Name:        "description",
	Usage:       "The description to set in created role.",
	Destination: &roleDescription,
}

var update = &cli.Command{
	Name: "update",

	Action: func(context *cli.Context) error {
		fmt.Println("Update")
		return nil
	},
}

var delete = &cli.Command{
	Name: "delete",

	Action: func(context *cli.Context) error {
		fmt.Println("Delete")
		return nil
	},
}

func init() {
	get.Flags = append(get.Flags, roleIdFlag)
	create.Flags = append(create.Flags, roleNameFlag, roleDescriptionFlag)

	roles.Subcommands = append(roles.Subcommands, list, get, create, update, delete)

	rootCmd.Commands = append(rootCmd.Commands, roles)
}
