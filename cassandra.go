// Package utils provides helper functions for string manipulation
// and message formatting
package utils

import (
	"log"
	"os"
	"strconv"
)

// Cassandra connect info
type CassandraInfo struct {
	User     string
	Pass     string
	Host     string
	Port     int
	Keyspace string
}

// GetCassandraInfoFromEnv gets environment variables from env
func GetCassandraInfoFromEnv() CassandraInfo {

	user := os.Getenv("CASSANDRA_USER")
	if user == "" {
		log.Panicf("OOPS: missing CASSANDRA_USER env\n")
	}

	password := os.Getenv("CASSANDRA_PASS")
	if password == "" {
		log.Panicf("OOPS: missing CASSANDRA_PASS env\n")
	}

	host := os.Getenv("CASSANDRA_HOST")
	if host == "" {
		log.Panicf("OOPS: missing CASSANDRA_HOST nev\n")
	}

	portString := os.Getenv("CASSANDRA_PORT")
	if portString == "" {
		log.Panicf("OOPS: missing CASSANDRA_PORT env\n")
	}
	port, err := strconv.Atoi(portString)
	if err != nil {
		log.Panicf("OOPS: failed convert string (%s) to int\n", portString)
	}

	keyspace := os.Getenv("CASSANDRA_KEYSPACE")
	if keyspace == "" {
		log.Panicf("OOPS: missing CASSANDRA_KEYSPACE env\n")
	}

	cinfo := CassandraInfo{
		User:     user,
		Pass:     password,
		Host:     host,
		Port:     port,
		Keyspace: keyspace,
	}

	return cinfo
}
