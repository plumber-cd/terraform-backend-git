package main

//go:generate go run -tags gendocs ./internal/gendocs

import (
	"github.com/plumber-cd/terraform-backend-git/cmd"
)

func main() {
	cmd.Exec()
}
