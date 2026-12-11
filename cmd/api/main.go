package main

import (
	"log"

	"github.com/bezyl-mophat-otieno/wifi-hotspot-management/internal/config"
)

func main() {
	_, err := config.Load()
	if err != nil {
		log.Fatal(err.Error())
	}

}
