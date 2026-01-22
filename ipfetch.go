package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func fetchIPInfo(ip string) (map[string]interface{}, error) {
	url := fmt.Sprintf("http://ip-api.com/json/%s", ip)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	return result, nil
}

func getString(data map[string]interface{}, key string) string {
	if val, ok := data[key]; ok {
		if s, ok := val.(string); ok {
			return s
		}
	}
	return "N/A"
}

func getFloat(data map[string]interface{}, key string) float64 {
	if val, ok := data[key]; ok {
		if f, ok := val.(float64); ok {
			return f
		}
	}
	return 0
}

func printHelp() {
	fmt.Fprintf(os.Stderr, `IPFetch - IP Geolocation Lookup

Usage:
  ipfetch <IP_ADDRESS>          Multi-line short (default)
  ipfetch -full <IP_ADDRESS>    Multi-line full (all fields)
  ipfetch -1 <IP_ADDRESS>       One-line short
  ipfetch -1 -full <IP_ADDRESS> One-line full (key=value)
  ipfetch -json <IP_ADDRESS>    Raw JSON output
  ipfetch -h, --help            Show this help

Example:
  ipfetch 8.8.8.8

API: ip-api.com (free, no token required)
`)
}

func printShortMultiLine(data map[string]interface{}) {
	fmt.Printf("  %-10s %s\n", "City:", getString(data, "city"))
	fmt.Printf("  %-10s %s\n", "Region:", getString(data, "regionName"))
	fmt.Printf("  %-10s %s (%s)\n", "Country:", getString(data, "country"), getString(data, "countryCode"))
	fmt.Printf("  %-10s %s\n", "ZIP:", getString(data, "zip"))
	fmt.Printf("  %-10s %s\n", "ISP:", getString(data, "isp"))
	fmt.Printf("  %-10s %s\n", "Org:", getString(data, "org"))
	fmt.Printf("  %-10s %.4f, %.4f\n", "Coords:", getFloat(data, "lat"), getFloat(data, "lon"))
	fmt.Printf("  %-10s %s\n", "Timezone:", getString(data, "timezone"))
}

func printShortOneLine(data map[string]interface{}) {
	city := getString(data, "city")
	region := getString(data, "regionName")
	country := getString(data, "country")
	isp := getString(data, "isp")
	lat := getFloat(data, "lat")
	lon := getFloat(data, "lon")

	fmt.Printf("%s | %s | %s | %s | %.2f, %.2f\n", city, region, country, isp, lat, lon)
}

func printFullMultiLine(data map[string]interface{}) {
	labels := map[string]string{
		"status":      "Status",
		"query":       "Query",
		"country":     "Country",
		"countryCode": "Country Code",
		"region":      "Region",
		"regionName":  "Region Name",
		"city":        "City",
		"zip":         "ZIP",
		"lat":         "Latitude",
		"lon":         "Longitude",
		"timezone":    "Timezone",
		"isp":         "ISP",
		"org":         "Org",
		"as":          "AS",
	}

	order := []string{"status", "query", "country", "countryCode", "region", "regionName",
		"city", "zip", "lat", "lon", "timezone", "isp", "org", "as"}

	for _, k := range order {
		if val, ok := data[k]; ok {
			label := labels[k]
			switch v := val.(type) {
			case string:
				fmt.Printf("  %-12s %s\n", label+":", v)
			case float64:
				fmt.Printf("  %-12s %.4f\n", label+":", v)
			}
		}
	}
}

func printFullOneLine(data map[string]interface{}) {
	labels := map[string]string{
		"status":      "Status",
		"query":       "Query",
		"country":     "Country",
		"countryCode": "Country Code",
		"region":      "Region",
		"regionName":  "Region Name",
		"city":        "City",
		"zip":         "ZIP",
		"lat":         "Latitude",
		"lon":         "Longitude",
		"timezone":    "Timezone",
		"isp":         "ISP",
		"org":         "Org",
		"as":          "AS",
	}

	order := []string{"status", "query", "country", "countryCode", "region", "regionName",
		"city", "zip", "lat", "lon", "timezone", "isp", "org", "as"}

	parts := make([]string, 0)
	for _, k := range order {
		if val, ok := data[k]; ok {
			label := labels[k]
			switch v := val.(type) {
			case string:
				parts = append(parts, fmt.Sprintf("%s=%s", label, v))
			case float64:
				parts = append(parts, fmt.Sprintf("%s=%.4f", label, v))
			}
		}
	}

	fmt.Println(strings.Join(parts, " | "))
}

func main() {
	full := false
	oneline := false
	jsonOutput := false

	args := os.Args[1:]
	for _, arg := range args {
		switch arg {
		case "-f", "-full":
			full = true
		case "-1", "--oneline":
			oneline = true
		case "-j", "-json":
			jsonOutput = true
		case "-h", "--help":
			printHelp()
			os.Exit(0)
		default:
			if arg[0] == '-' {
				fmt.Fprintf(os.Stderr, "Unknown option: %s\n", arg)
				os.Exit(1)
			}
		}
	}

	ip := ""
	for _, arg := range args {
		if arg[0] != '-' {
			ip = arg
			break
		}
	}

	if ip == "" {
		printHelp()
		os.Exit(1)
	}

	data, err := fetchIPInfo(ip)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	status, _ := data["status"].(string)
	if status != "success" {
		fmt.Fprintf(os.Stderr, "Error: API returned %s\n", status)
		os.Exit(1)
	}

	if jsonOutput {
		jsonBytes, _ := json.Marshal(data)
		if oneline {
			fmt.Println(string(jsonBytes))
		} else {
			fmt.Println(string(jsonBytes))
		}
	} else if full {
		if oneline {
			printFullOneLine(data)
		} else {
			printFullMultiLine(data)
		}
	} else {
		if oneline {
			printShortOneLine(data)
		} else {
			printShortMultiLine(data)
		}
	}
}
