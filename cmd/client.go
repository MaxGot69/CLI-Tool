package cmd

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "mycli/internal/app/grpc/api"
)

var clientCmd = &cobra.Command{
	Use:   "client",
	Short: "Тестировать gRPC клиент",
	Run: func(cmd *cobra.Command, args []string) {
		testGRPCClient()
	},
}

func init() {
	RootCmd.AddCommand(clientCmd)
}

func testGRPCClient() {
	// Подключение к серверу
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Не удалось подключиться: %v", err)
	}
	defer conn.Close()

	client := pb.NewPasswordServiceClient(conn)

	// Тест добавления записи
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	addResp, err := client.AddEntry(ctx, &pb.AddEntryRequest{
		Title:    "Test Entry",
		Password: "testpassword123",
	})
	if err != nil {
		log.Fatalf("Ошибка при добавлении: %v", err)
	}
	fmt.Printf("Добавлена запись с ID: %s, Success: %v\n", addResp.Id, addResp.Success)

	// Тест получения списка записей
	listResp, err := client.ListEntries(ctx, &pb.Empty{})
	if err != nil {
		log.Fatalf("Ошибка при получении списка: %v", err)
	}

	fmt.Println("Список записей:")
	for _, entry := range listResp.Entries {
		fmt.Printf("ID: %s, Title: %s, Password: %s, Created: %s\n", 
			entry.Id, entry.Title, entry.Password, entry.CreatedAt)
	}
}
