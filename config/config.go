package config

import "time"

type Config struct {
	DefaultSLA time.Duration
	Listen     string
	DataDir    string
}
