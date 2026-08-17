package config

import "time"

func Default() Config { return Config{DefaultSLA: 48 * time.Hour, Listen: ":8080", DataDir: "./data"} }
