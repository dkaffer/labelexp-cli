package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

const fetchTimeout = 30 * time.Second

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "labelexp:", err)
		os.Exit(1)
	}
}

// run keeps the CLI testable: every dependency arrives as an argument.
func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("labelexp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outPath := fs.String("out", "", "write the CSV here instead of stdout")
	remote := fs.String("url", "", "read JSONL from an HTTP(S) endpoint")
	minConf := fs.Float64("min-confidence", 0, "drop records scored below this value")
	keepUnlabeled := fs.Bool("keep-unlabeled", false, "keep records with an empty label set")
	if err := fs.Parse(args); err != nil {
		return err
	}

	src, closeSrc, err := openInput(fs.Args(), *remote)
	if err != nil {
		return err
	}
	defer closeSrc()

	dst := stdout
	if *outPath != "" {
		f, err := os.Create(*outPath)
		if err != nil {
			return fmt.Errorf("create %s: %w", *outPath, err)
		}
		defer f.Close()
		dst = f
	}

	stats, err := Export(src, dst, Options{MinConfidence: *minConf, KeepUnlabeled: *keepUnlabeled})
	if err != nil {
		return err
	}
	fmt.Fprintln(stderr, stats)
	return nil
}

func openInput(args []string, remote string) (io.Reader, func(), error) {
	noop := func() {}
	if remote != "" {
		body, err := FetchJSONL(context.Background(), remote, fetchTimeout)
		if err != nil {
			return nil, noop, err
		}
		return body, func() { body.Close() }, nil
	}
	if len(args) != 1 {
		return nil, noop, errors.New("usage: labelexp data.jsonl [--out review.csv]")
	}
	f, err := os.Open(args[0])
	if err != nil {
		return nil, noop, fmt.Errorf("open %s: %w", args[0], err)
	}
	return f, func() { f.Close() }, nil
}
