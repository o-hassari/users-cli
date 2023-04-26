package http

import (
	"bytes"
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

func GetUserById(token, id, server string) (User, error) {
	var user User
	var bearer = "Bearer " + token

	url := "http://" + server + usersResource + fmt.Sprintf("/%v", id)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return user, err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return user, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return user, err
	}

	if resp.StatusCode != http.StatusOK {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return user, err
		}
		return user, fmt.Errorf("code=%v, message=%v", msg["code"], msg["message"])
	}

	if err := json.Unmarshal(body, &user); err != nil {
		return user, err
	}

	return user, nil
}

type UserCreate struct {
	Name     string       `json:"name"`
	Email    string       `json:"email"`
	Password string       `json:"password"`
	Roles    []UserRoles  `json:"roles"`
	Groups   []UserGroups `json:"groups"`
}

type UserRoles struct {
	ID uint `json:"id"`
}

type UserGroups struct {
	ID uint `json:"id"`
}

func CreateUser(token, server string, name, email, password string, roles, groups []uint) (User, error) {
	var userCreated User
	var bearer = "Bearer " + token
	url := "http://" + server + usersResource

	user := UserCreate{Name: name, Email: email, Password: password}
	if len(roles) != 0 {
		for _, role := range roles {
			r := UserRoles{ID: role}
			user.Roles = append(user.Roles, r)
		}
	}
	if len(groups) != 0 {
		for _, group := range groups {
			g := UserGroups{ID: group}
			user.Groups = append(user.Groups, g)
		}
	}
	buf, err := json.Marshal(&user)
	if err != nil {
		return userCreated, err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(buf))
	if err != nil {
		return userCreated, err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return userCreated, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return userCreated, err
	}

	if resp.StatusCode != http.StatusCreated {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return userCreated, err
		}
		return userCreated, fmt.Errorf("code=%v, message=%v", msg["code"], msg["message"])
	}

	if err := json.Unmarshal(body, &userCreated); err != nil {
		return userCreated, err
	}

	return userCreated, nil
}

func DeleteUserById(token, id, server string) error {
	var bearer = "Bearer " + token

	url := "http://" + server + usersResource + fmt.Sprintf("/%v", id)

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return err
		}
		return fmt.Errorf("code=%v, message=%v", msg["code"], msg["message"])
	}

	return nil
}
