//go:build !demo

package main

import "github.com/maoyeedy/gh-extensions/gh-stars/internal/githubapi"

func newService() githubapi.Service { return githubapi.NewProductionService() }
