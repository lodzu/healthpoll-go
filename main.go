package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"
)

const defaultTimeout = 3 * time.Second

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "healthpoll:", err)
		os.Exit(2)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("healthpoll", flag.ContinueOnError)
	fs.SetOutput(out)
	interval := fs.Duration("interval", 5*time.Second, "pause between polling rounds")
	once := fs.Bool("once", false, "run a single round and exit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: healthpoll endpoints.ini --interval 5s")
	}
	if *interval <= 0 {
		return fmt.Errorf("interval must be positive")
	}
	endpoints, err := LoadEndpoints(fs.Arg(0))
	if err != nil {
		return err
	}

	poller := NewPoller(defaultTimeout)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var last []Result
	for {
		last = poller.PollAll(ctx, endpoints)
		WriteTable(out, last)
		fmt.Fprintln(out, Summary(last))
		if *once || ctx.Err() != nil {
			break
		}
		select {
		case <-ctx.Done():
		case <-time.After(*interval):
		}
	}
	if !AllHealthy(last) {
		return fmt.Errorf("one or more endpoints are down")
	}
	return nil
}
