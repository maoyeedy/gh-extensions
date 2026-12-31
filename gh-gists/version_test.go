package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"

	"github.com/maoyeedy/gh-extensions/gh-gists/internal/githubapi"
)

func TestRunVersionFlag(t *testing.T) {
	prev := Version
	Version = "v1.2.0"
	defer func() { Version = prev }()
	swapGlobals(t, func(*os.File) bool { return false }, func(context.Context, githubapi.Service) error { return nil })
	var out bytes.Buffer
	if code := run(
		context.Background(),
		[]string{"--version"},
		&out,
		io.Discard,
		nil,
	); code != 0 ||
		out.String() != "gh gists v1.2.0\n" {
		t.Fatalf("code=%d out=%q", code, out.String())
	}
}
