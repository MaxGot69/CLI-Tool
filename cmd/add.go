//Тут команда add

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mycli/internal/storage"

	"github.com/google/uuid" // для уникал id
)

func init() {
	RootCmd.AddCommand(addCmd)
	addCmd.Flags().StringVarP(&title, "title", "t", "", "Title for CLI")
	addCmd.Flags().StringVarP(&password, "password", "p", "", "Password for CLI")
}

var title string
var password string

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new entry",
	Run: func(cmd *cobra.Command, args []string) {
		entry := storage.Entry{
			ID:       uuid.New().String(),
			Title:    title,
			Password: password,
		}

		//Вызываем и проверяем результат
		if _, err := Store.Add(entry); err != nil {

			fmt.Println("Error adding entry:", err)
			return
		}
		fmt.Printf("Entry saved: Title=%s, Password=%s\n", title, password)
	},
}
