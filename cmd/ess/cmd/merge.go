package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/trew/ess/internal/ess"
)

var mergeCommand = &cobra.Command{
	Use:   "merge [parts...]",
	Short: "Merge a number of parts to reconstruct the secret",
	Run: func(cmd *cobra.Command, filePaths []string) {
		secretParts, err := ess.ReadPartsFromFile(filePaths)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		merged, err := ess.Merge(secretParts)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		fmt.Printf("Secret: %s\n", merged)
	},
}

func init() {
	essCommand.AddCommand(mergeCommand)
}
