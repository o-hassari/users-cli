package cmd

import (
	"fmt"
	"github.com/urfave/cli/v2"
	"users-cli/pkg/config"
	"users-cli/pkg/http"
)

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
		//fmt.Println(email, password, tokens)
		return nil
	},
}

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
		fmt.Println(tokens)
		return nil
	},
}

var refreshToken string

var refreshTokenFlag = &cli.StringFlag{
	Name:        "refresh_token",
	Usage:       "refresh token received when logged in.",
	Destination: &refreshToken,
}

func init() {
	login.Flags = append(login.Flags, emailFlag, passwordFlag)
	refresh.Flags = append(refresh.Flags, refreshTokenFlag)

	rootCmd.Commands = append(rootCmd.Commands, login, refresh)
}
