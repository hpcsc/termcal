package google

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// ReadClientFile reads the JSON file that Google Cloud gives for an OAuth client.
func ReadClientFile(path string) (Client, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Client{}, err
	}
	var file struct {
		Installed *struct {
			ID     string `json:"client_id"`
			Secret string `json:"client_secret"`
		} `json:"installed"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return Client{}, fmt.Errorf("read %s: %w", path, err)
	}
	if file.Installed == nil || file.Installed.ID == "" {
		return Client{}, errors.New(path + " is not the file of an OAuth client of the type \"Desktop app\"")
	}
	return Client{ID: file.Installed.ID, Secret: file.Installed.Secret}, nil
}
