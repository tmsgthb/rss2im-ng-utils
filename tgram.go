// Utils package provides helper functions for string manipulation
// and message formatting
package utils

import (
	"log"
	"os"
	"strconv"
)

// TGInfo provides base connect info to Telegram
type TGInfo struct {
	Token   string
	Channel string
	ChanId  int64
}

// GetTGInfoFromEnv reads environment variables and generates TGInfo
func GetTGInfoFromEnv() TGInfo {

	token := os.Getenv("TGRAM_TOKEN")
	if token == "" {
		log.Panic("OOPS: Missing TGRAM_TOKEN env\n")
	}

	channel := os.Getenv("TGRAM_CHANNEL")
	if channel == "" {
		log.Panic("OOPS: Missing TGRAM_CHANNEL env\n")
	}

	chid := os.Getenv("TGRAM_CHANNEL_ID")
	if chid == "" {
		log.Panic("OOPS: Missing TGRAM_CHANNEL_ID env\n")
	}

	id, err := strconv.ParseInt(chid, 10, 64)
	if err != nil {
		log.Panicf("OOPS: String to int64 parse error: %v\n", err)
	}

	tginfo := TGInfo{
		Token:   token,
		Channel: "chan",
		ChanId:  id,
	}

	return tginfo
}
