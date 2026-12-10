package main

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeLabels(t *testing.T) {
	got := NormalizeLabels([]string{" UI ", "bug", "ui", "", "   ", "Bug"})
	want := []string{"bug", "ui"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("labels = %v, want %v", got, want)
	}
}

func TestParseLineTrimsFields(t *testing.T) {
	rec, err := ParseLine([]byte(`{"id":" r1 ","text":" hello ","labels":["UI"],"confidence":0.5,"annotator":" kim "}`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if rec.ID != "r1" || rec.Text != "hello" || rec.Annotator != "kim" {
		t.Fatalf("unexpected record %+v", rec)
	}
}

func TestParseLineRejectsMissingID(t *testing.T) {
	if _, err := ParseLine([]byte(`{"text":"no id"}`)); err != ErrEmptyID {
		t.Fatalf("err = %v, want ErrEmptyID", err)
	}
}

const sampleJSONL = `{"id":"r1","text":"hello","labels":["Bug","ui"],"confidence":0.91,"annotator":"kim"}
{"id":"r2","text":"low","labels":["ui"],"confidence":0.2,"annotator":"kim"}
{"text":"no id","labels":["ui"],"confidence":0.9,"annotator":"kim"}
{"id":"r3","text":"unlabeled","labels":[],"confidence":0.8,"annotator":"sam"}
`

func TestExportFiltersRows(t *testing.T) {
	var buf bytes.Buffer
	stats, err := Export(strings.NewReader(sampleJSONL), &buf, Options{MinConfidence: 0.5})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if stats.Read != 3 || stats.Written != 1 || stats.Skipped != 3 {
		t.Fatalf("stats = %+v", stats)
	}
	rows := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	if rows[0] != "id,labels,label_count,confidence,annotator,text" {
		t.Fatalf("header = %q", rows[0])
	}
	if rows[1] != "r1,bug;ui,2,0.910,kim,hello" {
		t.Fatalf("row = %q", rows[1])
	}
}

func TestExportKeepsUnlabeledWhenAsked(t *testing.T) {
	var buf bytes.Buffer
	stats, err := Export(strings.NewReader(sampleJSONL), &buf, Options{KeepUnlabeled: true})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if stats.Written != 3 {
		t.Fatalf("written = %d, want 3", stats.Written)
	}
}
