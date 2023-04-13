package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

var rolesResource = "/roles"

type Role struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func GetRoles(token, server string) ([]Role, error) {
	var roles []Role
	var bearer = "Bearer " + token
	url := "http://" + server + rolesResource
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return roles, err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return roles, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return roles, err
	}

	if resp.StatusCode != http.StatusOK {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return roles, err
		}
		return roles, fmt.Errorf("code=%v, message=%v", msg["code"], msg["message"])
	}

	if err := json.Unmarshal(body, &roles); err != nil {
		return roles, err
	}

	return roles, nil
}

func GetRoleById(token, id, server string) (Role, error) {
	var role Role
	var bearer = "Bearer " + token
	url := "http://" + server + rolesResource + fmt.Sprintf("/%v", id)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return role, err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return role, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return role, err
	}

	if resp.StatusCode != http.StatusOK {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return role, err
		}
		return role, fmt.Errorf("code=%v, message=%v", msg["code"], msg["message"])
	}

	if err := json.Unmarshal(body, &role); err != nil {
		return role, err
	}

	return role, nil
}

type RoleCreate struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"required"`
}

func CreateRole(name, description, token, server string) (Role, error) {
	var roles Role
	var bearer = "Bearer " + token
	url := "http://" + server + rolesResource

	roleCreate := RoleCreate{Name: name, Description: description}
	buf, err := json.Marshal(&roleCreate)
	if err != nil {
		return roles, err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(buf))
	if err != nil {
		return roles, err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return roles, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return roles, err
	}

	if resp.StatusCode != http.StatusCreated {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return roles, err
		}
		return roles, fmt.Errorf("code=%v, message=%v", msg["code"], msg["message"])
	}

	if err := json.Unmarshal(body, &roles); err != nil {
		return roles, err
	}

	return roles, nil
}

type RoleUpdate struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func UpdateRoleById(token, id, name, description, server string) (Role, error) {
	var roleUpdated Role
	var bearer = "Bearer " + token
	url := "http://" + server + rolesResource + fmt.Sprintf("/%v", id)

	roleUpdate := RoleUpdate{Name: name, Description: description}
	buf, err := json.Marshal(&roleUpdate)
	if err != nil {
		return roleUpdated, err
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(buf))
	if err != nil {
		return roleUpdated, err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return roleUpdated, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return roleUpdated, err
	}

	if resp.StatusCode != http.StatusOK {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return roleUpdated, err
		}
		return roleUpdated, fmt.Errorf("code=%v, message=%v", msg["code"], msg["message"])
	}

	if err := json.Unmarshal(body, &roleUpdated); err != nil {
		return roleUpdated, err
	}

	return roleUpdated, nil
}

func DeleteRoleById(token, id, server string) error {
	var bearer = "Bearer " + token
	url := "http://" + server + rolesResource + fmt.Sprintf("/%v", id)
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
