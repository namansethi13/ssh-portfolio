package main

import (
	"log"

	"ssh-portfolio/server"
)

func main() {
	if err := server.Start(); err != nil {
		log.Fatal(err)
	}
}
