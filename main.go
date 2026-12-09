package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/dorpews/tikgo/downloader"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	flags := flag.NewFlagSet("tikgo", flag.ContinueOnError)
	outputDir := flags.String("o", ".", "output directory")
	outputName := flags.String("O", "", "output filename")
	info := flags.Bool("info", false, "print metadata and exit")
	timeout := flags.Duration("timeout", 30*time.Second, "timeout per request")
	retries := flags.Int("retries", 3, "download attempts")
	noFallback := flags.Bool("no-fallback", false, "disable the tikwm API fallback")
	showVersion := flags.Bool("version", false, "print version")

	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: tikgo [options] URL [URL...]\n\n")
		fmt.Fprintln(flags.Output(), "Downloads public TikTok videos and image posts.")
		fmt.Fprintln(flags.Output(), "\nOptions:")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if *showVersion {
		fmt.Println(version)
		return 0
	}

	urls := flags.Args()
	if len(urls) == 0 {
		flags.Usage()
		return 2
	}

	options := downloader.Options{
		OutputPath:      *outputDir,
		OutputName:      *outputName,
		Timeout:         *timeout,
		Retries:         *retries,
		DisableFallback: *noFallback,
	}

	ctx := context.Background()
	failed := false

	for _, rawURL := range urls {
		rawURL = strings.TrimSpace(rawURL)
		if rawURL == "" {
			continue
		}

		if *info {
			metadata, err := downloader.Fetch(ctx, rawURL, options)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				failed = true
				continue
			}
			if err := json.NewEncoder(os.Stdout).Encode(metadata); err != nil {
				fmt.Fprintf(os.Stderr, "error encoding JSON: %v\n", err)
				failed = true
			}
			continue
		}

		result, err := downloader.Download(ctx, rawURL, options)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error downloading %s: %v\n", rawURL, err)
			failed = true
			continue
		}

		fmt.Printf("downloaded: %s (%d bytes)\n", result.Path, result.Size)
	}

	if failed {
		return 1
	}
	return 0
}
