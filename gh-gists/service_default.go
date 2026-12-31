//go:build !demo

package main

import "github.com/maoyeedy/gh-extensions/gh-gists/internal/githubapi"

func newService() githubapi.Service { return githubapi.NewProductionService() }
