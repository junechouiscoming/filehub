package main

import (
	"log"
	"os"

	"filehub/internal/filehub"
)

func main() {
	if err := filehub.Run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
