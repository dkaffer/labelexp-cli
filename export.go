package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Record mirrors one line of the annotation JSONL input.
type Record struct {
	ID         string   `json:"id"`
	Text       string   `json:"text"`
	Labels     []string `json:"labels"`
	Confidence float64  `json:"confidence"`
	Annotator  string   `json:"annotator"`
}

// ErrEmptyID marks lines that cannot be addressed in the review CSV.
var ErrEmptyID = errors.New("record without id")

// Options controls which records survive the export.
type Options struct {
	MinConfidence float64
	KeepUnlabeled bool
}

// Stats summarises one export run.
type Stats struct {
	Read    int
	Written int
	Skipped int
	Blank   int
}

// String renders the footer printed after every run.
func (s Stats) String() string {
	return fmt.Sprintf("read=%d written=%d skipped=%d blank=%d", s.Read, s.Written, s.Skipped, s.Blank)
}

// ParseLine decodes a single JSONL line and normalises its label set.
func ParseLine(line []byte) (Record, error) {
	var rec Record
	if err := json.Unmarshal(line, &rec); err != nil {
		return Record{}, fmt.Errorf("decode line: %w", err)
	}
	rec.ID = strings.TrimSpace(rec.ID)
	if rec.ID == "" {
		return Record{}, ErrEmptyID
	}
	rec.Text = strings.TrimSpace(rec.Text)
	rec.Annotator = strings.TrimSpace(rec.Annotator)
	rec.Labels = NormalizeLabels(rec.Labels)
	return rec, nil
}

// NormalizeLabels lowercases, trims and de-duplicates labels, then sorts them
// so that repeated exports of the same batch stay byte-identical.
func NormalizeLabels(labels []string) []string {
	seen := make(map[string]struct{}, len(labels))
	out := make([]string, 0, len(labels))
	for _, raw := range labels {
		label := strings.ToLower(strings.TrimSpace(raw))
		label = strings.Join(strings.Fields(label), " ")
		if label == "" {
			continue
		}
		if _, ok := seen[label]; ok {
			continue
		}
		seen[label] = struct{}{}
		out = append(out, label)
	}
	sort.Strings(out)
	return out
}

// Header is the fixed column order of the review CSV.
func Header() []string {
	return []string{"id", "labels", "label_count", "confidence", "annotator", "text"}
}

// Row projects a record onto the header order.
func Row(rec Record) []string {
	return []string{
		rec.ID,
		strings.Join(rec.Labels, ";"),
		strconv.Itoa(len(rec.Labels)),
		strconv.FormatFloat(rec.Confidence, 'f', 3, 64),
		rec.Annotator,
		rec.Text,
	}
}

// Export streams JSONL from r into w as CSV and reports what it kept.
func Export(r io.Reader, w io.Writer, opts Options) (Stats, error) {
	var stats Stats
	cw := csv.NewWriter(w)
	if err := cw.Write(Header()); err != nil {
		return stats, fmt.Errorf("write header: %w", err)
	}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for scanner.Scan() {
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" {
			stats.Blank++
			continue
		}
		rec, err := ParseLine([]byte(raw))
		if err != nil {
			stats.Skipped++
			continue
		}
		stats.Read++
		if rec.Confidence < opts.MinConfidence {
			stats.Skipped++
			continue
		}
		if len(rec.Labels) == 0 && !opts.KeepUnlabeled {
			stats.Skipped++
			continue
		}
		if err := cw.Write(Row(rec)); err != nil {
			return stats, fmt.Errorf("write row %s: %w", rec.ID, err)
		}
		stats.Written++
	}
	if err := scanner.Err(); err != nil {
		return stats, fmt.Errorf("read input: %w", err)
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		return stats, fmt.Errorf("flush csv: %w", err)
	}
	return stats, nil
}
