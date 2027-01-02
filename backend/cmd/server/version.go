package main

import (
	_ "embed"
	"encoding/json"
	"log"

	"github.com/gofiber/fiber/v2"
)

const (
	appVersion   = "20270102c"
	appBuildDate = "2027-01-02"
)

//go:embed changelog.json
var rawChangelogJSON []byte

type changelogEntry struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Title   string   `json:"title"`
	Items   []string `json:"items"`
}

var (
	versionLightJSON []byte
	versionFullJSON  []byte
)

func init() {
	var entries []changelogEntry
	if err := json.Unmarshal(rawChangelogJSON, &entries); err != nil {
		log.Fatalf("invalid embedded changelog.json: %v", err)
	}
	light := entries
	if len(light) > 15 {
		light = entries[:15]
	}
	var err error
	versionLightJSON, err = json.Marshal(fiber.Map{
		"version":       appVersion,
		"build_date":    appBuildDate,
		"total_entries": len(entries),
		"changelog":     light,
	})
	if err != nil {
		log.Fatalf("marshal versionLightJSON: %v", err)
	}
	versionFullJSON, err = json.Marshal(fiber.Map{
		"version":       appVersion,
		"build_date":    appBuildDate,
		"total_entries": len(entries),
		"changelog":     entries,
	})
	if err != nil {
		log.Fatalf("marshal versionFullJSON: %v", err)
	}
}

func serveVersion(c *fiber.Ctx) error {
	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
	if c.Query("all") == "1" {
		return c.Send(versionFullJSON)
	}
	return c.Send(versionLightJSON)
}
