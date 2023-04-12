package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

var authResource = "/auth"

type TokensResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type UserAuth struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func AuthUser(email, password, server string) (TokensResponse, error) {
	var tokens TokensResponse
	url := "http://" + server + authResource
	cred := UserAuth{
		Email:    email,
		Password: password,
	}

	buf, err := json.Marshal(&cred)
	if err != nil {
		return tokens, err
	}

	resp, err := http.Post(url, "application/json;charset=utf-8", bytes.NewBuffer(buf))
	if err != nil {
		return tokens, err
	}

	//err = json.NewDecoder(resp.Body).Decode(&tokens)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return tokens, err
	}
	if resp.StatusCode != http.StatusOK {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return tokens, err
		}
		return tokens, fmt.Errorf("%v", msg["err"])
	}
	if err := json.Unmarshal(body, &tokens); err != nil {
		return tokens, err
	}

	return tokens, nil
}

func RefreshUserToken(refreshToken, server string) (string, error) {
	var tokens = ""
	var bearer = "Bearer " + refreshToken
	url := "http://" + server + authResource
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return tokens, err
	}

	req.Header.Add("Authorization", bearer)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return tokens, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return tokens, err
	}
	if resp.StatusCode != http.StatusOK {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return tokens, err
		}
		return tokens, fmt.Errorf("code=%v, err=%v", msg["code"], msg["message"])
	}

	var accessToken map[string]interface{}
	if err := json.Unmarshal(body, &accessToken); err != nil {
		return tokens, err
	}

	tokens = accessToken["access_token"].(string)

	return tokens, nil
}
