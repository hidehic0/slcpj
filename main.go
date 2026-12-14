package main

import (
	"os"

	"github.com/hidehic0/slcpj/cmd"
)

func main() {
	err := cmd.Execute()

	if err != nil {
		os.Exit(1)
	}
}
