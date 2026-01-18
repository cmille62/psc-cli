package main

import (
	"fmt"
	"os"

	"github.com/cmille62/psc-cli/cli"
)

func main() {
	if err := cli.RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
