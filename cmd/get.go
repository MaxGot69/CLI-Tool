package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	RootCmd.AddCommand(getCmd)
	getCmd.Flags().StringVarP(&id, "id", "i", "", "ID for CLI")
}

var id string

var getCmd = &cobra.Command{
	Use:   "get",
	Short: "Get commands",
	Run: func(cmd *cobra.Command, args []string) {
		entry, err := Store.Get(id) // Вызов хранилища, ентри сама запись, фонд - бул значение true false
		if err != nil {
			fmt.Printf("Error getting entry: %v\n", err)
			return
		}
		fmt.Printf("Found entry: Title=%s, Password=%s\n", entry.Title, entry.Password)
	},
}
