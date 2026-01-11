package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func main() {
	url := "http://localhost:8080/"

	Device := map[string]string{
		"name":       "PC0",
		"type":       "PC",
		"ip":         "192.168.1.2",
		"route_type": "Static",
	}

	jsonData, _ := json.Marshal(Device)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))

	if err != nil {
		fmt.Printf("Error connecting: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusCreated {
		fmt.Printf("Device %s successfuly sent.\n", Device["name"])
	}
}
