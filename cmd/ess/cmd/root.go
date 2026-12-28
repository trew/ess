package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/trew/ess/internal"
)

var essCommand = &cobra.Command{
	Use:     "ess",
	Short:   "Emergency Secret Sharing",
	Version: internal.Version,
}

func Execute() {
	err := essCommand.Execute()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
