package configRestAPI

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
)

type Config struct {
	Setting1 string `json:"setting1"`
	Setting2 int    `json:"setting2"`
}

var configPaths = map[string]string{
	"devices":   "config/devices.json",
	"networks":  "config/networks.json",
	"tags":      "config/tags.json",
	"workers":   "config/workers.json",
	"systemLog": "config/systemLog.json",
}

func InitConfigRestAPI() {
	http.HandleFunc("/api/config/get/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		configType := strings.TrimPrefix(r.URL.Path, "/api/config/get/")
		GetConfig(w, r, configType)
	})

	http.HandleFunc("/api/config/set/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		configType := strings.TrimPrefix(r.URL.Path, "/api/config/set/")
		PostConfig(w, r, configType)
	})

	err := http.ListenAndServe(":1274", nil)
	if err != nil {
		panic(err)
	}
}

func GetConfig(w http.ResponseWriter, r *http.Request, configType string) {
	configPath, ok := configPaths[configType]
	if !ok {
		http.Error(w, "Invalid config type requested", http.StatusBadRequest)
		return
	}

	file, err := os.Open(configPath)
	if err != nil {
		http.Error(w, "Failed to open config file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := ioutil.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read config file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func PostConfig(w http.ResponseWriter, r *http.Request, configType string) {
	configPath, ok := configPaths[configType]
	if !ok {
		http.Error(w, "Invalid config type requested", http.StatusBadRequest)
		return
	}

	var configData json.RawMessage
	err := json.NewDecoder(r.Body).Decode(&configData)
	if err != nil {
		http.Error(w, "Invalid JSON data: "+err.Error(), http.StatusBadRequest)
		return
	}

	err = ioutil.WriteFile(configPath, configData, 0644)
	if err != nil {
		http.Error(w, "Failed to write config file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
