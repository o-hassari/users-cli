package cmd

import (
	"encoding/json"
	"fmt"
	"github.com/urfave/cli/v2"
	"users-cli/pkg/config"
	"users-cli/pkg/http"
)

// groups is the main command to manipulate groups resource on API server.
var groups = &cli.Command{
	Name: "groups",
	Action: func(context *cli.Context) error {
		fmt.Println("Group")
		return nil
	},
}

// listGroups is a subcommand of groups. It lists all groups.
var listGroups = &cli.Command{
	Name:        "list",
	Usage:       "Make a get request to api using token and returns an array of groups",
	Description: "Get all Groups.",
	Action: func(context *cli.Context) error {
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)

		groups, err := http.GetGroups(token, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err: %v", err)
		}

		resp, err := json.MarshalIndent(&groups, "", "  ")
		if err != nil {
			return fmt.Errorf("error occured while trying to marshal response, err: %v", err)
		}

		fmt.Printf("Groups :\n%v", string(resp))
		return nil
	},
}

var groupId string

var groupIdFlag = &cli.StringFlag{
	Name:        "group_id",
	Usage:       "The id of group to fetch.",
	Destination: &groupId,
	Required:    true,
}

// getGroups is a subcommand of groups. It lists group with groupId from groupIdFlag.
var getGroups = &cli.Command{
	Name:        "get",
	Usage:       "Make a get request to api using token to get a group by id.",
	Description: "Get group by id.",
	Action: func(context *cli.Context) error {
		//if context.String("role_id") == "" {
		//	return fmt.Errorf("%v must be set", roleIdFlag.Name)
		//}
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)

		group, err := http.GetGroupById(token, groupId, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err: %v", err)
		}

		resp, err := json.MarshalIndent(group, "", "  ")
		if err != nil {
			return fmt.Errorf("error occured while trying to marshal response, err: %v", err)
		}

		fmt.Printf("Group :\n%v", string(resp))
		//fmt.Println(role)
		return nil
	},
}

var groupName string
var parentGroupId uint

var groupNameFlag = &cli.StringFlag{
	Name:        "name",
	Usage:       "The name to set in created group.",
	Destination: &groupName,
	Required:    true,
}

var parentGroupIdFlag = &cli.UintFlag{
	Name:        "parent_group_id",
	Usage:       "The parent group id to set in created group.",
	Destination: &parentGroupId,
}

// createGroups is a subcommand of groups. It creates group with groupName, parentGroupId
// recovered from groupNameFlag, parentGroupIdFlag.
var createGroups = &cli.Command{
	Name:        "create",
	Usage:       "Make a post request to api using token to create a group.",
	Description: "Create group.",
	Action: func(context *cli.Context) error {
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)
		group, err := http.CreateGroup(groupName, token, server, &parentGroupId)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err: %v", err)
		}

		resp, err := json.MarshalIndent(group, "", "  ")
		if err != nil {
			return fmt.Errorf("error occured while trying to marshal response, err: %v", err)
		}

		fmt.Printf("Group :\n%v", string(resp))
		//fmt.Println(role)
		return nil
	},
}

var groupIdUpdate string
var groupNameUpdate string

var groupIdUpdateFlag = &cli.StringFlag{
	Name:        "group_id",
	Usage:       "The id of group to update",
	Destination: &groupIdUpdate,
	Required:    true,
}

var groupNameUpdateFlag = &cli.StringFlag{
	Name:        "name",
	Usage:       "The name to set for updating the group.",
	Destination: &groupNameUpdate,
}

// updateGroups is a subcommand of groups. It updates group having groupIdUpdate from groupIdUpdateFlag, with groupNameUpdate
// from groupNameUpdateFlag.
var updateGroups = &cli.Command{
	Name:        "update",
	Usage:       "Make a put request to api using token to update a group by id.",
	Description: "Update group by id.",
	Action: func(context *cli.Context) error {
		if context.String("name") != "" {
			server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
			token := config.SecretsConfig.Get("access_token").(string)

			group, err := http.UpdateGroupById(token, groupIdUpdate, groupNameUpdate, server)
			if err != nil {
				return fmt.Errorf("error occured while trying to reach server, err: %v", err)
			}

			resp, err := json.MarshalIndent(group, "", "  ")
			if err != nil {
				return fmt.Errorf("error occured while trying to marshal response, err: %v", err)
			}

			fmt.Printf("Group :\n%v", string(resp))
			//fmt.Println(role)
			return nil

		}
		return fmt.Errorf("%v must be set", groupNameUpdateFlag.Name)
	},
}

var groupIdDelete string

var groupIdDeleteFlag = &cli.StringFlag{
	Name:        "group_id",
	Usage:       "The id of group to delete.",
	Destination: &groupIdDelete,
	Required:    true,
}

// deleteGroups is a subcommand of groups. It deletes group with groupIdDelete from groupIdDeleteFlag.
var deleteGroups = &cli.Command{
	Name:        "delete",
	Usage:       "Make a delete request to api using token to delete a group by id.",
	Description: "Delete group by id.",
	Action: func(context *cli.Context) error {
		//if context.String("role_id") == "" {
		//	return fmt.Errorf("%v must be set", roleIdDeleteFlag.Name)
		//}
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token := config.SecretsConfig.Get("access_token").(string)

		err := http.DeleteGroupById(token, groupIdDelete, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err: %v", err)
		}

		fmt.Printf("group with id=%v was successfully deleted", groupIdDelete)

		return nil
	},
}

func init() {
	// Append flags to subcommands
	getGroups.Flags = append(getGroups.Flags, groupIdFlag)
	createGroups.Flags = append(createGroups.Flags, groupNameFlag, parentGroupIdFlag)
	updateGroups.Flags = append(updateGroups.Flags, groupIdUpdateFlag, groupNameUpdateFlag)
	deleteGroups.Flags = append(deleteGroups.Flags, groupIdDeleteFlag)

	// Append Subcommands to command
	groups.Subcommands = append(groups.Subcommands, listGroups, getGroups, createGroups, updateGroups, deleteGroups)

	// Append command to App command line interface (CLI)
	rootCmd.Commands = append(rootCmd.Commands, groups)
}
