package cmd

import (
	"fmt"
	"mycli/internal/storage"

	"github.com/spf13/cobra"
)

func init() {
	RootCmd.AddCommand(updateCmd)
	updateCmd.Flags().StringVarP(&updateID, "id", "i", "", "Update ID")
	updateCmd.Flags().StringVarP(&updateTitle, "title", "t", "", "Update title")
	updateCmd.Flags().StringVarP(&updatePassword, "password", "p", "", "Update password")

}

var updateID string
var updateTitle string
var updatePassword string

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an entry",
	Run: func(cmd *cobra.Command, args []string) {
		entry := storage.Entry{
			ID:       updateID,
			Title:    updateTitle,
			Password: updatePassword,
		}

		if err := Store.Update(entry); err != nil {
			fmt.Println("Error updating entry:", err)
			return
		}
		fmt.Println("Updating updated:", updateID)

	},
}
