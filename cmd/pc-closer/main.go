package main

import (
	"os"

	"go.codnect.io/procyon"
	"go.codnect.io/procyon/component"

	"github.com/berksemerci/pc-closer-timer/internal/bootstrap"
)

func init() {
	component.Register(bootstrap.NewRunner, component.AsSingleton())
}

func main() {
	if err := procyon.Run(os.Args[1:]...); err != nil {
		os.Exit(1)
	}
}
