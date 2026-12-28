package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/trew/ess/internal/ess"
	"golang.org/x/term"
)

var splitCommand = &cobra.Command{
	Use:   "split",
	Short: "Split a secret into N parts. K parts can be used to reconstruct the secret. Secret is prompted.",
	Run: func(cmd *cobra.Command, args []string) {
		partCount, err := cmd.Flags().GetInt("parts")
		if err != nil || partCount < 2 {
			fmt.Println("parts must be >= 2")
			os.Exit(1)
		}

		threshold, err := cmd.Flags().GetInt("threshold")
		if err != nil || threshold < 2 {
			fmt.Println("threshold must be >= 2")
			os.Exit(1)
		}

		outdir, err := cmd.Flags().GetString("outdir")
		if err != nil {
			fmt.Println("Error getting outdir:", err)
			os.Exit(1)
		}

		if _, err := os.Stat(outdir); os.IsNotExist(err) {
			err := os.MkdirAll(outdir, 0755)
			if err != nil {
				fmt.Printf("Error creating output directory: %v\n", err)
				os.Exit(1)
			}
		}
		outdirAbs, err := filepath.Abs(outdir)
		if err != nil {
			fmt.Printf("Error getting absolute path of output directory: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Enter secret: ")
		//This is a required conversion, because syscall.Stdin have different types on different platforms
		//goland:noinspection GoRedundantConversion
		pwd, err := term.ReadPassword(int(syscall.Stdin))
		if err != nil {
			fmt.Printf("Error reading password: %v\n", err)
			os.Exit(1)
		}
		fmt.Println()

		parts, err := ess.Split(string(pwd), partCount, threshold)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		err = ess.WritePartsToFile(parts, outdirAbs)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Printf("Parts written to %s\n", outdirAbs)
	},
}

func init() {
	essCommand.AddCommand(splitCommand)
	splitCommand.PersistentFlags().IntP("parts", "n", 0, "Number of parts to create")
	splitCommand.PersistentFlags().IntP("threshold", "k", 0, "Number of parts needed to reconstruct the secret")
	splitCommand.PersistentFlags().StringP("outdir", "o", ".", "Location to write the parts to. (default: .)")
}
