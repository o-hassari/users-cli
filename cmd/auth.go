package cmd

import (
	"encoding/json"
	"fmt"
	"github.com/urfave/cli/v2"
	"users-cli/pkg/config"
	"users-cli/pkg/http"
)

var email string
var password string

var emailFlag = &cli.StringFlag{
	Name:        "email",
	Usage:       "email used when account created on server api.",
	Destination: &email,
}

var passwordFlag = &cli.StringFlag{
	Name:        "password",
	Usage:       "password used when account created on server api.",
	Destination: &password,
}

var login = &cli.Command{
	Name:        "login",
	Usage:       "Make a post request to api using email and password passed as args and get tokens.",
	Description: "Auth user to api server.",
	Action: func(context *cli.Context) error {
		if context.String("email") == "" || context.String("password") == "" {
			return fmt.Errorf("%v and %v must be set", emailFlag.Name, passwordFlag.Name)
		}
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		tokens, err := http.AuthUser(email, password, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err=%v", err)
		}

		config.UpdateConfig(tokens)
		fmt.Printf("successfully logged in and tokens were successfully added to the configuration file: %v\n", config.SecretsConfig.ConfigFileUsed())

		resp, err := json.MarshalIndent(tokens, "", "  ")
		if err != nil {
			return fmt.Errorf("error occured while trying to marshal response, err: %v", err)
		}

		fmt.Printf("tokens :\n%v", string(resp))
		return nil
	},
}

var refreshToken string

var refreshTokenFlag = &cli.StringFlag{
	Name:        "refresh_token",
	Usage:       "refresh token received when logged in.",
	Destination: &refreshToken,
}

var refresh = &cli.Command{
	Name:        "refresh",
	Usage:       "Make a get request to api using refresh token passed and get a new access token.",
	Description: "Refresh user token.",
	Action: func(context *cli.Context) error {
		if context.String("refresh_token") == "" {
			return fmt.Errorf("%v must be set", refreshTokenFlag.Name)
		}
		server := config.RemoteConfig.Address + ":" + config.RemoteConfig.Port
		token, err := http.RefreshUserToken(refreshToken, server)
		if err != nil {
			return fmt.Errorf("error occured while trying to reach server, err=%v", err)
		}

		tokens := http.TokensResponse{
			AccessToken:  token,
			RefreshToken: "",
		}
		config.UpdateConfig(tokens)
		fmt.Printf("access token successfully refreshed and added to the configuration file: %v\n", config.SecretsConfig.ConfigFileUsed())

		resp, err := json.MarshalIndent(tokens, "", "  ")
		if err != nil {
			return fmt.Errorf("error occured while trying to marshal response, err: %v", err)
		}

		fmt.Printf("token :\n%v", string(resp))
		//fmt.Println(tokens)
		return nil
	},
}

var accessTokenDelete string
var refreshTokenDelete string

var accessTokenDeleteFlag = &cli.StringFlag{
	Name:        "access_token",
	Usage:       "access token to delete.",
	Destination: &accessTokenDelete,
}

var refreshTokenDeleteFlag = &cli.StringFlag{
	Name:        "refresh_token",
	Usage:       "refresh token to delete.",
	Destination: &refreshTokenDelete,
}

var logout = &cli.Command{
	Name:        "logout",
	Usage:       "Logout user by deleting tokens",
	Description: "Logout user",
	Action: func(context *cli.Context) error {
		if context.String("access_token") != "" || context.String("refresh_token") != "" {
			secrets := make(map[string]bool)
			if accessTokenDelete != "" {
				at, ok := config.SecretsConfig.Get("access_token").(string)
				if !ok {
					return fmt.Errorf("error while trying to access value of acces token stored")
				}
				if at != accessTokenDelete {
					return fmt.Errorf("%v passed different from the one stored", accessTokenDeleteFlag.Name)
				}
				secrets["access_token"] = true
			}

			if refreshTokenDelete != "" {
				rt, ok := config.SecretsConfig.Get("refresh_token").(string)
				if !ok {
					return fmt.Errorf("error while trying to access value of refresh token stored")
				}
				if rt != refreshTokenDelete {
					return fmt.Errorf("%v passed different from the one stored", refreshTokenDeleteFlag.Name)
				}

				secrets["refresh_token"] = true
			}

			if err := config.DeleteSecrets(secrets); err != nil {
				return fmt.Errorf("error while trying to logout, err=%v", err)
			}

			fmt.Printf("successfully logged out and configuration file updated: %v", config.SecretsConfig.ConfigFileUsed())
			return nil

		}
		return fmt.Errorf("%v or %v must be given", accessTokenDeleteFlag.Name, refreshTokenDeleteFlag.Name)
	},
}

func init() {
	// Append flags to commands
	login.Flags = append(login.Flags, emailFlag, passwordFlag)
	refresh.Flags = append(refresh.Flags, refreshTokenFlag)
	logout.Flags = append(logout.Flags, accessTokenDeleteFlag, refreshTokenDeleteFlag)

	// Append commands to App command line interface (CLI)
	rootCmd.Commands = append(rootCmd.Commands, login, refresh, logout)
}
