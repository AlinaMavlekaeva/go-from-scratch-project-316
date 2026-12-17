package main

import (
	"code/crawler"
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/urfave/cli/v3"
)

func main() {
	flags := []cli.Flag{
		&cli.IntFlag{
			Name:  "depth",
			Value: 10,
			Usage: "crawl depth",
		},
		&cli.IntFlag{
			Name:  "retries",
			Value: 1,
			Usage: "number of retries for failed requests",
		},
		&cli.DurationFlag{
			Name:  "delay",
			Value: 0 * time.Second,
			Usage: "delay between requests (example: 200ms, 1s)",
		},
		&cli.DurationFlag{
			Name:  "timeout",
			Value: 15 * time.Second,
			Usage: "per-request timeout ",
		},
		&cli.IntFlag{
			Name:  "rps",
			Value: 0,
			Usage: "limit requests per second (overrides delay)",
		},
		&cli.StringFlag{
			Name:  "user-agent",
			Usage: "custom user agent",
		},
		&cli.IntFlag{
			Name:  "workers",
			Value: 4,
			Usage: "number of concurrent workers",
		},
	}
	cmd := &cli.Command{
		Name:  "hexlet-go-crawler",
		Usage: "analyze a website structure",
		Flags: flags,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			client := &http.Client{}
			opts := crawler.Options{
				URL:         cmd.Args().Get(0),
				Depth:       cmd.Int("depth"),
				Retries:     cmd.Int("retries"),
				Delay:       cmd.Duration("delay"),
				Timeout:     cmd.Duration("timeout"),
				UserAgent:   cmd.String("user-agent"),
				Concurrency: cmd.Int("workers"),
				HTTPClient:  client,
			}
			response, err := crawler.Analyze(ctx, opts)
			if err != nil {
				return fmt.Errorf("Analyze error: %w", err)
			}
			fmt.Println(string(response))
			return nil
		},
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
