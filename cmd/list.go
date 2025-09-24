package cmd

import (
	"fmt"

	"os"

	"github.com/spf13/cobra"

	"github.com/olekukonko/tablewriter"
)

func init() {
	RootCmd.AddCommand(listCmd)
	listCmd.Flags().StringVarP(&list, "list", "l", "", "List Entry for CLI")
}

var list string

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List commands",
	Run: func(cmd *cobra.Command, args []string) {
		entries := Store.List() // Получаем все записи из хранилища
		//Проверяем на наличие
		if len(entries) == 0 {
			fmt.Println("No entries found")
			return
		}
		table := tablewriter.NewWriter(os.Stdout) // создание таблицы
		table.Header([]string{"ID", "Title", "Password"})

		for _, entry := range entries {
			//Обрабатываю ошибки
			if err := table.Append([]string{entry.ID, entry.Title, entry.Password}); err != nil {

				fmt.Println("Error при добавлении строки:", err)
				return
			}
		}
		if err := table.Render(); err != nil {
			fmt.Println("Error при рендеринге таблицы:", err)
			return
		}

	},
}
