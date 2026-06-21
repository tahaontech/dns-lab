package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	apiURL   = "http://localhost:8081/api/v1"
	apiKey   = "supersecretkey"
	serverID = "localhost"
)

type ZoneRequest struct {
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	NameServers []string `json:"nameservers"`
}

type Record struct {
	Content string `json:"content"`
	Disabled bool   `json:"disabled"`
}

type RRSet struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	TTL        int      `json:"ttl"`
	ChangeType string   `json:"changetype"`
	Records    []Record `json:"records"`
}

type PatchRequest struct {
	RRSets []RRSet `json:"rrsets"`
}

func main() {
	domain := "example.test."
	ip := "1.2.3.4"

	fmt.Println("🚀 Creating DNS zone...")

	if err := createZone(domain); err != nil {
		panic(err)
	}

	fmt.Println("✅ Zone created")

	fmt.Println("🧾 Adding A record...")

	if err := addARecord(domain, domain, ip); err != nil {
		panic(err)
	}

	fmt.Println("✅ Record added")

	fmt.Println("🔍 Testing zone via API...")

	if err := getZone(domain); err != nil {
		panic(err)
	}

	fmt.Println("🎉 Done")
}

// -------------------- CREATE ZONE --------------------

func createZone(domain string) error {
	payload := ZoneRequest{
		Name: domain,
		Kind: "Native",
		NameServers: []string{
			"ns1.localdns.test.",
			"ns2.localdns.test.",
		},
	}

	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(
		"POST",
		fmt.Sprintf("%s/servers/%s/zones", apiURL, serverID),
		bytes.NewBuffer(body),
	)

	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}

	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	respBody, _ := io.ReadAll(res.Body)

	fmt.Println("Zone Response:", string(respBody))

	if res.StatusCode >= 300 {
		return fmt.Errorf("failed to create zone")
	}

	return nil
}

// -------------------- ADD RECORD --------------------

func addARecord(zone, name, ip string) error {
	payload := PatchRequest{
		RRSets: []RRSet{
			{
				Name:       name,
				Type:       "A",
				TTL:        300,
				ChangeType: "REPLACE",
				Records: []Record{
					{
						Content:  ip,
						Disabled: false,
					},
				},
			},
		},
	}

	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(
		"PATCH",
		fmt.Sprintf("%s/servers/%s/zones/%s", apiURL, serverID, zone),
		bytes.NewBuffer(body),
	)

	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}

	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	respBody, _ := io.ReadAll(res.Body)

	fmt.Println("Record Response:", string(respBody))

	if res.StatusCode >= 300 {
		return fmt.Errorf("failed to add record")
	}

	return nil
}

// -------------------- GET ZONE --------------------

func getZone(zone string) error {
	req, _ := http.NewRequest(
		"GET",
		fmt.Sprintf("%s/servers/%s/zones/%s", apiURL, serverID, zone),
		nil,
	)

	req.Header.Set("X-API-Key", apiKey)

	client := &http.Client{Timeout: 5 * time.Second}

	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, _ := io.ReadAll(res.Body)

	fmt.Println("Zone Data:", string(body))

	return nil
}