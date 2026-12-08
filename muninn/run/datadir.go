package run

import "github.com/veridit/hug/muninn/internal/config"

// DataDir is hug's data folder (HUG_HOME/data, else the platform's data
// folder): where the store lives and hug apps writes hug's PiG extension.
func DataDir() string { return config.DataDir() }
