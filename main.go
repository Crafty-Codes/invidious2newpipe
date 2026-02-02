package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Invidious struct {
	Subscriptions []string `json:"subscriptions"`
}

type NewPipe struct {
	AppVersion     string         `json:"app_version"`
	AppVersion_ini int            `json:"app_version_ini"`
	Subscriptions  []Subscription `json:"subscriptions"`
}
type Subscription struct {
	ServiceId int    `json:"service_id"`
	Url       string `json:"url"`
	Name      string `json:"name"`
}

func main() {
	// Check if first argument exists
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <json-file>")
		os.Exit(1)
	}

	// Get first argument (filename)
	filename := os.Args[1]

	// Read file content
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Parse JSON (into map[string]interface{} for generic JSON)
	var invidious Invidious
	if err := json.Unmarshal(data, &invidious); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	var newpipe NewPipe

	newpipe.AppVersion = "0.28.2"
	newpipe.AppVersion_ini = 1007
	newpipe.Subscriptions = []Subscription{}

	for i, channelId := range invidious.Subscriptions {
		var subscription Subscription
		subscription.ServiceId = 0
		subscription.Name = fmt.Sprint(i)

		subscription.Url = "https://www.youtube.com/channel/" + channelId

		newpipe.Subscriptions = append(newpipe.Subscriptions, subscription)
	}

	// Struct → JSON (pretty formatted)
	jsonBytes, err := json.MarshalIndent(newpipe, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(jsonBytes))
}
