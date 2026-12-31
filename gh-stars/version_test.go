package main

import (
	"bytes"
	"context"
	"io"
	"testing"
)

func TestRunVersionFlag(t *testing.T) {
	prev := Version
	Version = "v1.2.0"
	defer func() { Version = prev }()
	origTerm, origTUI := isTerminal, runTUI
	defer func() { isTerminal, runTUI = origTerm, origTUI }()
	var out bytes.Buffer
	if code := run(
		context.Background(),
		[]string{"--version"},
		&out,
		io.Discard,
		nil,
	); code != 0 ||
		out.String() != "gh stars v1.2.0\n" {
		t.Fatalf("code=%d out=%q", code, out.String())
	}
}
