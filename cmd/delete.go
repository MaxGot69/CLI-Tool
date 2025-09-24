//Тут команда delete

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	RootCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().StringVarP(&deleteID, "id", "i", "", "ID of the entry to delete")

}

var deleteID string

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete an entry",
	Run: func(cmd *cobra.Command, args []string) {

		fmt.Println("Entry deleted:", deleteID)

		if err := Store.Delete(deleteID); err != nil {
			fmt.Println("Error deleting entry:", err)
			return
		}
	},
}
