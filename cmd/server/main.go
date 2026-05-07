package main

import (
	"flag"
	"fmt"
	"github.com/gbc-collib/opamp-server/internal/config"
	"os"
)

func main() {
	fmt.Println("OpAMP Management Server")
	configPath := flag.String("config", "config.yaml", "path to configuration file")
	flag.Parse()
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading config file: %v\n", err)
	}
	os.Exit(0)
}
