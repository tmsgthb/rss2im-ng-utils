// Utils package provides helper functions for string manipulation
// and message formatting
package utils

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
)

const ExchangeName string = "rssex"

// MQInfo holds connect information to mq server
type MQInfo struct {
	User       string
	Pass       string
	Host       string
	Port       int
	VHost      string
	RoutingKey string
	Messages   []string
}

// FailOnError prints error if exists
func FailOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}

// Dump dumps MQInfo structure
func (mq MQInfo) Dump() string {
	return fmt.Sprintf("[MQInfo] User: %s, Pass: %s, Host: %s, Port: %d, VHost: %s, Messages size: %d\n", mq.User, mq.Pass, mq.Host, mq.Port, mq.VHost, len(mq.Messages))
}

// ConnectString create RabbitMQ connect string from MQInfo
func ConnectString(mqinfo MQInfo) string {
	return fmt.Sprintf("amqp://%s:%s@%s:%d/%s", mqinfo.User, mqinfo.Pass, mqinfo.Host, mqinfo.Port, mqinfo.VHost)
}

// RoutingKeyFromFeed creates routing key from feed url
func RoutingKeyFromFeed(feed string) string {
	re := regexp.MustCompile(`^https?://([^/]+)`)

	m := re.FindStringSubmatch(feed)

	return m[1]
}

// GetRabbitInfoFromEnv reads environment variables and generates MQinfo struct
func GetRabbitInfoFromEnv() MQInfo {
	feedUrl := os.Getenv("FEED")
	if feedUrl == "" {
		log.Panicf("OOPS: missing FEED env\n")
	}

	user := os.Getenv("RABBIT_USER")
	if user == "" {
		log.Panicf("OOPS: missing RABBIT_USER env\n")
	}

	password := os.Getenv("RABBIT_PASS")
	if password == "" {
		log.Panicf("OOPS: missing RABBIT_PASS env\n")
	}

	host := os.Getenv("RABBIT_HOST")
	if host == "" {
		log.Panicf("OOPS: missing RABBIT_HOST nev\n")
	}

	portString := os.Getenv("RABBIT_PORT")
	if portString == "" {
		log.Panicf("OOPS: missing RABBIT_PORT env\n")
	}
	port, err := strconv.Atoi(portString)
	if err != nil {
		log.Panicf("OOPS: failed convert string (%s) to int\n", portString)
	}

	vhost := os.Getenv("RABBIT_VHOST")
	if vhost == "" {
		log.Panicf("OOPS: missing RABBIT_VHOST env\n")
	}

	mqinfo := MQInfo{
		User:       user,
		Pass:       password,
		Host:       host,
		Port:       port,
		VHost:      vhost,
		RoutingKey: RoutingKeyFromFeed(feedUrl),
	}

	return mqinfo
}
