//Тут базовые команды

package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"mycli/internal/storage"
)

var RootCmd = &cobra.Command{
	Use:   "mycli",
	Short: "mycli is a CLI tool for managing your projects",
	Run: func(cmd *cobra.Command, args []string) {
		// Do Stuff Here
	},
}
var Store storage.Storage

func Execute() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var StorageType string

func init() {
	RootCmd.PersistentFlags().StringVar(&StorageType, "storage", "memory", "Storage type (memory or json)")
}
