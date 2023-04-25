package http

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

var usersResource = "/users"

type User struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Roles    []*Role  `json:"roles"`
	Groups   []*Group `json:"groups"`
	Password string   `json:"-"`
}

func GetUsers(token, server string) ([]User, error) {
	users := make([]User, 0)
	var bearer = "Bearer " + token

	url := "http://" + server + usersResource
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return users, err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var msg JSONErrorResponse
		if err := json.Unmarshal(body, &msg); err != nil {
			return users, err
		}
		return users, fmt.Errorf("code=%d, message=%s", msg.Code, msg.Message)

	}

	if err := json.Unmarshal(body, &users); err != nil {
		return nil, err
	}

	return users, nil
}
