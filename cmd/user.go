package cmd

import (
	"fmt"
	"github.com/urfave/cli/v2"
	"users-cli/pkg/config"
	"users-cli/pkg/http"
)

// users is the main command to manipulate users resource on API server.
var users = &cli.Command{
	Name: "users",

	Action: func(context *cli.Context) error {
		fmt.Println("Users")
		return nil
	},
}

// listUsers is a subcommand of users. It lists all users.
var listUsers = &cli.Command{
	Name:        "list",
	Usage:       "Make a get request to api using token and returns an array of users",
	Description: "Get all Users.",
	Action: func(context *cli.Context) error {
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)

		users, err := http.GetRoles(token, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err: %v", err)
		}
		fmt.Println(users)
		return nil
	},
}

var userId string

var userIdFlag = &cli.StringFlag{
	Name:        "user_id",
	Usage:       "The id of user to fetch.",
	Destination: &userId,
	Required:    true,
}

// getUsers is a subcommand of users. It lists user with userId from userIdFlag.
var getUsers = &cli.Command{
	Name:        "get",
	Usage:       "Make a get request to api using token to get a user by id.",
	Description: "Get user by id.",
	Action: func(context *cli.Context) error {
		if context.String("user_id") == "" {
			return fmt.Errorf("%v must be set", userIdFlag.Name)
		}
		fmt.Println(userId)
		return nil
	},
}

var userName string
var userEmail string
var userPassword string
var userRoles cli.StringSlice

var userNameFlag = &cli.StringFlag{
	Name:        "name",
	Usage:       "The name to set for created user.",
	Destination: &userName,
}
var userEmailFlag = &cli.StringFlag{
	Name:        "email",
	Usage:       "The email to set for created user.",
	Destination: &userEmail,
}
var userPasswordFlag = &cli.StringFlag{
	Name:        "password",
	Usage:       "The password to set for created user.",
	Destination: &userPassword,
}

var userRolesFlag = &cli.StringSliceFlag{
	Name: "roles",
	Usage: "set a list of roles id to add for this user. By default defaultSliceFlagSeparator i ','." +
		"Examples:" +
		"-roles 1,2,3,4" +
		"-roles 1 -roles 2 -roles 3",
	Destination: &userRoles,
}

// createUsers is a subcommand of users. It creates user with userName, userEmail, userPassword, userRoles
// from userNameFlag, userEmailFlag, userPasswordFlag, userRoles.
var createUsers = &cli.Command{
	Name:        "create",
	Usage:       "Make a post request to api using token to create a user.",
	Description: "Create user.",
	Action: func(context *cli.Context) error {
		fmt.Println("Creating")
		fmt.Println(context.StringSlice("roles"), len(context.StringSlice("roles")))
		return nil
	},
}

var userIdUpdate string
var userNameUpdate string
var userEmailUpdate string
var userPasswordUpdate string

var userIdUpdateFlag = &cli.StringFlag{
	Name:        "user_id",
	Usage:       "The id of user to update",
	Destination: &userIdUpdate,
	Required:    true,
}

var userEmailUpdateFlag = &cli.StringFlag{
	Name:        "email",
	Usage:       "The email to set for updating the user.",
	Destination: &userEmailUpdate,
}

var userPasswordUpdateFlag = &cli.StringFlag{
	Name:        "password",
	Usage:       "The password to set for updating the user.",
	Destination: &userPasswordUpdate,
}

var userNameUpdateFlag = &cli.StringFlag{
	Name:        "name",
	Usage:       "The name to set for updating the user.",
	Destination: &userNameUpdate,
}

// updateUsers is a subcommand of users. It updates user having userIdUpdate from userIdUpdateFlag, with userNameUpdate, userEmailUpdate, userPasswordUpdate
// from userNameUpdateFlag, userEmailUpdateFlag, userPasswordUpdateFlag.
var updateUsers = &cli.Command{
	Name:        "update",
	Usage:       "Make a put request to api using token to update a user by id.",
	Description: "Update user by id.",
	Action: func(context *cli.Context) error {
		return nil
	},
}

var userIdDelete string
var userIdDeleteFlag = &cli.StringFlag{
	Name:        "user_id",
	Usage:       "The id of user to delete.",
	Destination: &userIdDelete,
	Required:    true,
}

// deleteUsers is a subcommand of users. It deletes user with userIdDelete from userIdDeleteFlag.
var deleteUsers = &cli.Command{
	Name:        "delete",
	Usage:       "Make a delete request to api using token to delete a user by id.",
	Description: "Delete user by id.",
	Action: func(context *cli.Context) error {
		if context.String("user_id") == "" {
			return fmt.Errorf("%v must be set", userIdDeleteFlag.Name)
		}

		fmt.Printf("user with %v was successfully deleted", userIdDelete)

		return nil
	},
}

func init() {
	// Append flags to subcommands
	createUsers.Flags = append(createUsers.Flags, userNameFlag, userEmailFlag, userPasswordFlag, userRolesFlag)

	// Append Subcommands to command
	users.Subcommands = append(users.Subcommands, createUsers)

	// Append command to App command line interface (CLI)
	rootCmd.Commands = append(rootCmd.Commands, users)
}
