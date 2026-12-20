//go:build !headless

package main

import "go-webapp/ui"

func init() {
	frontendFS = ui.Files
}
