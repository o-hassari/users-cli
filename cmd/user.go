package cmd

import (
	"encoding/json"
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

		users, err := http.GetUsers(token, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err: %v", err)
		}
		resp, err := json.MarshalIndent(&users, "", "  ")
		if err != nil {
			return fmt.Errorf("error occured while trying to marshal response, err: %v", err)
		}

		fmt.Printf("%v", string(resp))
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
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)

		user, err := http.GetUserById(token, userId, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err: %v", err)
		}

		resp, err := json.MarshalIndent(user, "", "  ")
		if err != nil {
			return fmt.Errorf("error occured while trying to marshal response, err: %v", err)
		}

		fmt.Printf("%v", string(resp))
		return nil
	},
}

var userName string
var userEmail string
var userPassword string
var userRoles cli.UintSlice
var userGroups cli.UintSlice

var userNameFlag = &cli.StringFlag{
	Name:        "name",
	Usage:       "The name to set for created user.",
	Destination: &userName,
	Required:    true,
}
var userEmailFlag = &cli.StringFlag{
	Name:        "email",
	Usage:       "The email to set for created user.",
	Destination: &userEmail,
	Required:    true,
}
var userPasswordFlag = &cli.StringFlag{
	Name:        "password",
	Usage:       "The password to set for created user.",
	Destination: &userPassword,
	Required:    true,
}

var userRolesFlag = &cli.UintSliceFlag{
	Name: "roles",
	Usage: "set a list of roles id to add for this user. By default defaultSliceFlagSeparator i ','." +
		"Examples:" +
		"-roles 1,2,3,4" +
		"-roles 1 -roles 2 -roles 3",
	Destination: &userRoles,
}

var userGroupsFlag = &cli.UintSliceFlag{
	Name: "groups",
	Usage: "set a list of groups id to add for this user. By default defaultSliceFlagSeparator i ','." +
		"Examples:" +
		"-groups 1,2,3,4" +
		"-groups 1 -groups 2 -groups 3",
	Destination: &userGroups,
}

// createUsers is a subcommand of users. It creates user with userName, userEmail, userPassword, userRoles, userGroups
// from userNameFlag, userEmailFlag, userPasswordFlag, userRolesFlag, userGroupsFlag.
var createUsers = &cli.Command{
	Name:        "create",
	Usage:       "Make a post request to api using token to create a user.",
	Description: "Create user.",
	Action: func(context *cli.Context) error {
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)

		user, err := http.CreateUser(token, server, userName, userEmail, userPassword, context.UintSlice("roles"), context.UintSlice("groups"))
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err: %v", err)
		}

		resp, err := json.MarshalIndent(user, "", "  ")
		if err != nil {
			return fmt.Errorf("error occured while trying to marshal response, err: %v", err)
		}

		fmt.Printf("%v", string(resp))
		return nil
	},
}

var userIdUpdate string
var userNameUpdate string
var userEmailUpdate string
var userPasswordUpdate string
var userRolesUpdate cli.UintSlice
var userGroupsUpdate cli.UintSlice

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

var userRolesUpdateFlag = &cli.UintSliceFlag{
	Name:        "roles",
	Usage:       "The list of roles ids to set for user.",
	Destination: &userRolesUpdate,
}

var userGroupsUpdateFlag = &cli.UintSliceFlag{
	Name:        "groups",
	Usage:       "The list of groups ids to set for user.",
	Destination: &userGroupsUpdate,
}

// updateUsers is a subcommand of users. It updates user having userIdUpdate from userIdUpdateFlag, with userNameUpdate, userEmailUpdate, userPasswordUpdate
// userRolesUpdate, userGroupsUpdate
// from userNameUpdateFlag, userEmailUpdateFlag, userPasswordUpdateFlag, userRolesUpdateFlag and userGroupsUpdateFlag.
var updateUsers = &cli.Command{
	Name:        "update",
	Usage:       "Make a put request to api using token to update a user by id.",
	Description: "Update user by id.",
	Action: func(context *cli.Context) error {
		userToUpdate := make(map[string]interface{}, 0)
		ctxFlags := context.FlagNames()
		// To loop on flags context and set names on map key and value of flag on interface
		// so on side http will be connected with changes happened on cli flag
		// and request will not break only if server body changes for PUT
		for _, value := range ctxFlags {
			if sliceValue, ok := context.Value(value).(cli.UintSlice); ok {
				userToUpdate[value] = sliceValue.Value()
			} else {
				userToUpdate[value] = context.Value(value)
			}
		}

		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)

		user, err := http.UpdateUser(token, server, userToUpdate)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err: %v", err)
		}

		resp, err := json.MarshalIndent(user, "", "  ")
		if err != nil {
			return fmt.Errorf("error occured while trying to marshal response, err: %v", err)
		}

		fmt.Printf("%v", string(resp))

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

		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)

		err := http.DeleteUserById(token, userIdDelete, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err: %v", err)
		}

		fmt.Printf("user with %v was successfully deleted", userIdDelete)
		return nil
	},
}

func init() {

	// Append flags to subcommands
	getUsers.Flags = append(getUsers.Flags, userIdFlag)
	createUsers.Flags = append(createUsers.Flags, userNameFlag, userEmailFlag, userPasswordFlag, userRolesFlag, userGroupsFlag)
	updateUsers.Flags = append(updateUsers.Flags, userIdUpdateFlag, userNameUpdateFlag, userEmailUpdateFlag, userPasswordUpdateFlag, userRolesUpdateFlag, userGroupsUpdateFlag)
	deleteUsers.Flags = append(deleteUsers.Flags, userIdDeleteFlag)

	// Append Subcommands to command
	users.Subcommands = append(users.Subcommands, listUsers, getUsers, createUsers, updateUsers, deleteUsers)

	// Append command to App command line interface (CLI)
	rootCmd.Commands = append(rootCmd.Commands, users)
}
