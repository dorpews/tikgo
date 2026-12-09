package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/dorpews/tikgo/downloader"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./examples/download URL")
	}

	result, err := downloader.Download(
		context.Background(),
		os.Args[1],
		downloader.Options{
			OutputPath: ".",
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("downloaded: %s\n", result.Path)
	fmt.Printf("size: %d bytes\n", result.Size)
}
