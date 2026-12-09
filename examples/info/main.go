package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/dorpews/tikgo/downloader"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./examples/info URL")
	}

	metadata, err := downloader.Fetch(
		context.Background(),
		os.Args[1],
		downloader.Options{},
	)
	if err != nil {
		log.Fatal(err)
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(metadata); err != nil {
		log.Fatal(err)
	}
}
