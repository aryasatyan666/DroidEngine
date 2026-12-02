package updater

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const githubAPI = "https://api.github.com/repos/aryasatyan666/DroidEngine/tags"

type Tag struct {
	Name string `json:"name"`
}

// Mengambil daftar versi dari GitHub
func FetchTags() ([]Tag, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	req, err := http.NewRequest("GET", githubAPI, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "DroidEngine-Updater")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API error: %s", resp.Status)
	}

	var tags []Tag

	if err := json.NewDecoder(resp.Body).Decode(&tags); err != nil {
		return nil, err
	}

	return tags, nil
}
