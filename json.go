// Utils package provides helper functions for string manipulation
// and message formatting
package utils

import (
	"encoding/json"
	"time"
)

// Feed struct provides feed struct
type Feed struct {
	Categories      []string   `json:"categories"`
	Description     string     `json:"description"`
	Link            string     `json:"link"`
	PublishedDatum  *time.Time `json:"publishedDatum"`
	TelegramedDatum *time.Time `json:"telegramedDatum"`
	Title           string     `json:"title"`
}

// FeedJSON2Struct converts json string to Feed struct
func FeedJSON2Struct(jsonInput string) (Feed, error) {
	var retval Feed

	err := json.Unmarshal([]byte(jsonInput), &retval)

	return retval, err
}

// FeedStruct2JSON convert feed to json string
func FeedStruct2JSON(feed Feed) (string, error) {

	retval, err := json.MarshalIndent(feed, "", "  ")

	return string(retval), err
}
