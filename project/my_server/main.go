package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

type DeviceLog struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	IP        string `json:"ip"`
	RouteType string `json:"route_type"`
	Timestamp string `json:"timestamp,omitempty"`
}

var (
	logs []DeviceLog
	mu   sync.Mutex
)

const logFileName = "network_logs.json"

func logHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		mu.Lock()
		w.Header().Set("Content-Type", "application/json")

		fmt.Printf("\n GET \n%v\n", logs)

		json.NewEncoder(w).Encode(logs)
		mu.Unlock()

	case "POST":
		var newEntry DeviceLog
		if err := json.NewDecoder(r.Body).Decode(&newEntry); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		newEntry.Timestamp = time.Now().Format("2006-01-02 15:04:05")

		mu.Lock()
		logs = append(logs, newEntry)

		data, _ := json.MarshalIndent(logs, "", "  ")
		os.WriteFile(logFileName, data, 0644)

		fmt.Printf("New Log Entry: [%s] %s (%s) connected\n",
			newEntry.Timestamp, newEntry.Name, newEntry.IP)
		mu.Unlock()

		w.WriteHeader(http.StatusCreated)

	case "DELETE":
		mu.Lock()
		logs = []DeviceLog{}
		os.Remove(logFileName)
		mu.Unlock()
		fmt.Println("Log cleared.")
		w.WriteHeader(http.StatusOK)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", logHandler)
	fmt.Println("Server started at: http://localhost:8080/")
	http.ListenAndServe(":8080", nil)
}
