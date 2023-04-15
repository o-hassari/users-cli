package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

var groupsResource = "/groups"

type Group struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	ParentID    *uint    `json:"parentGroupID"`
	ChildGroups []*Group `json:"childrenGroups,omitempty"`
}

func GetGroups(token, server string) ([]Group, error) {
	var groups []Group
	var bearer = "Bearer " + token

	url := "http://" + server + groupsResource
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return groups, err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return groups, err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return groups, err
	}
	defer resp.Body.Close()
	fmt.Println(string(body))
	if resp.StatusCode != http.StatusOK {
		// have prob when token expire
		// TODO: Find why is the only one where having this prob
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return groups, fmt.Errorf("code=%d, message=%s", msg["code"], msg["message"])
		}

	}

	if err := json.Unmarshal(body, &groups); err != nil {
		return groups, err
	}

	return groups, nil
}

func GetGroupById(token, id, server string) (Group, error) {
	var group Group
	var bearer = "Bearer " + token

	url := "http://" + server + groupsResource + fmt.Sprintf("/%v", id)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return group, err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return group, err
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return group, err
	}

	if resp.StatusCode != http.StatusOK {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return group, err
		}
		return group, fmt.Errorf("code=%v, message=%v", msg["code"], msg["message"])
	}

	if err := json.Unmarshal(body, &group); err != nil {
		return group, err
	}

	return group, nil
}

type GroupCreate struct {
	Name          string `json:"name"`
	ParentGroupID *uint  `json:"parentGroupID"`
}

func CreateGroup(groupName, token, server string, parentGroupId *uint) (Group, error) {
	var groupCreated Group
	var bearer = "Bearer " + token
	url := "http://" + server + groupsResource

	group := GroupCreate{Name: groupName, ParentGroupID: parentGroupId}
	buf, err := json.Marshal(&group)
	if err != nil {
		return groupCreated, err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(buf))
	if err != nil {
		return groupCreated, err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return groupCreated, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return groupCreated, err
	}

	if resp.StatusCode != http.StatusCreated {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return groupCreated, err
		}
		return groupCreated, fmt.Errorf("code=%v, message=%v", msg["code"], msg["message"])
	}

	if err := json.Unmarshal(body, &groupCreated); err != nil {
		return groupCreated, err
	}

	return groupCreated, nil
}

type GroupUpdate struct {
	Name string `json:"name"`
}

func UpdateGroupById(token, groupId, groupName, server string) (Group, error) {
	var groupUpdated Group
	var bearer = "Bearer " + token
	url := "http://" + server + groupsResource + fmt.Sprintf("/%v", groupId)

	group := GroupUpdate{Name: groupName}
	buf, err := json.Marshal(&group)
	if err != nil {
		return groupUpdated, err
	}

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(buf))
	if err != nil {
		return groupUpdated, err
	}

	req.Header.Add("Authorization", bearer)
	req.Header.Add("Content-Type", "application/json;charset=utf-8")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return groupUpdated, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return groupUpdated, err
	}

	if resp.StatusCode != http.StatusOK {
		var msg map[string]interface{}
		if err := json.Unmarshal(body, &msg); err != nil {
			return groupUpdated, err
		}
		return groupUpdated, fmt.Errorf("code=%v, message=%v", msg["code"], msg["message"])
	}

	if err := json.Unmarshal(body, &groupUpdated); err != nil {
		return groupUpdated, err
	}

	return groupUpdated, nil
}

func DeleteGroupById(token, id, server string) error {
	var bearer = "Bearer " + token

	url := "http://" + server + groupsResource + fmt.Sprintf("/%v", id)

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
