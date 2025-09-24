package cmd

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "mycli/internal/app/grpc/api"
	"mycli/internal/storage"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Запустить gRPC-сервер",
	Run: func(cmd *cobra.Command, args []string) {
		runGRPCServer()
	},
}

func init() {
	RootCmd.AddCommand(serverCmd)
}

type server struct {
	pb.UnimplementedPasswordServiceServer
	store storage.Storage
}

func runGRPCServer() {
	initConfig()

	store, err := NewStorage(viper.GetString("storage_type"))
	if err != nil {
		log.Fatalf("failed to initialize storage: %v", err)
	}

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterPasswordServiceServer(s, &server{store: store})

	log.Println("gRPC-сервер запущен на :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func (s *server) AddEntry(ctx context.Context, req *pb.AddEntryRequest) (*pb.AddEntryResponse, error) {
	entry := storage.Entry{
		ID:        uuid.NewString(),
		Title:     req.GetTitle(),
		Password:  req.GetPassword(),
		CreatedAt: time.Now(),
	}

	addedEntry, err := s.store.Add(entry)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "не удалось сохранить запись: %v", err)
	}

	return &pb.AddEntryResponse{
		Success: true,
		Id:      addedEntry.ID,
	}, nil
}

func (s *server) ListEntries(ctx context.Context, _ *pb.Empty) (*pb.ListEntriesResponse, error) {
	entries := s.store.List()

	var protoEntries []*pb.Entry
	for _, e := range entries {
		protoEntries = append(protoEntries, &pb.Entry{
			Id:        e.ID,
			Title:     e.Title,
			Password:  e.Password,
			CreatedAt: e.CreatedAt.Format(time.RFC3339),
		})
	}

	return &pb.ListEntriesResponse{Entries: protoEntries}, nil
}

// Функция initConfig и NewStorage должны быть доступны из main.go
func initConfig() {
	viper.SetConfigName("mycli")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}
}

func NewStorage(storageType string) (storage.Storage, error) {
	switch storageType {
	case "memory":
		return storage.NewMemoryStorage(), nil
	case "json":
		key := []byte(viper.GetString("encryption_key"))
		store, err := storage.NewJSONFile(viper.GetString("json_file_path"), key)
		return store, err
	default:
		return nil, fmt.Errorf("unknown storage type: %s", storageType)
	}
}
