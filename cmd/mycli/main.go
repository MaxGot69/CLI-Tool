package main

import (
	"fmt"
	"log"
	"mycli/cmd"
	"mycli/internal/storage"

	//"os"
	//"path/filepath"

	"github.com/spf13/viper"
)

// Viper
func initConfig() {
	/*home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("Failed to find home directory: %v", err)
	}
	*/
	viper.SetConfigName("mycli")
	viper.SetConfigType("yaml")
	//viper.AddConfigPath(filepath.Join(home, ".mycli"))
	viper.AddConfigPath(".") //fallback текущая папка

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}
	// Отладка
	fmt.Println("CONFIG PATH:", viper.ConfigFileUsed())
	fmt.Println("KEY LENGTH:", len(viper.GetString("encryption_key")))
	fmt.Println("KEY VALUE:", viper.GetString("encryption_key"))
}

func main() {
	//Вызываю Viper
	initConfig()

	store, err := NewStorage(viper.GetString("storage_type")) // Получаю из Viper
	if err != nil {
		log.Fatalf("failed to initialize JSON storage: %v", err)
	}

	cmd.Store = store
	cmd.Execute()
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
