package tests

import (
	"bytes"
	"os"
	"testing"

	"mycli/cmd"
	"mycli/cmd/tests/mocks"
	"mycli/internal/storage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// TestCommandsIntegration tests all commands integration
// TestCommandsIntegration тестирует интеграцию всех команд
func TestCommandsIntegration(t *testing.T) {
	// Test help command
	// Тестируем команду help
	t.Run("help command - команда help", func(t *testing.T) {
		// Capture stdout
		// Захватываем stdout
		old := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		// Execute help command
		// Выполняем команду help
		cmd.RootCmd.SetArgs([]string{"--help"})
		cmd.RootCmd.SilenceUsage = true
		cmd.RootCmd.SilenceErrors = true
		err := cmd.RootCmd.Execute()

		// Restore stdout
		// Восстанавливаем stdout
		w.Close()
		os.Stdout = old

		// Read output
		// Читаем вывод
		var buf bytes.Buffer
		buf.ReadFrom(r)
		output := buf.String()

		// Assertions
		// Проверки
		assert.NoError(t, err)
		assert.Contains(t, output, "mycli is a CLI tool for managing your projects")
		assert.Contains(t, output, "Available Commands:")
		assert.Contains(t, output, "add")
		assert.Contains(t, output, "list")
		assert.Contains(t, output, "get")
		assert.Contains(t, output, "delete")
		assert.Contains(t, output, "update")
	})

	// Test invalid command
	// Тестируем неверную команду
	t.Run("invalid command - неверная команда", func(t *testing.T) {
		// Capture stderr
		// Захватываем stderr
		old := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w

		// Execute invalid command
		// Выполняем неверную команду
		cmd.RootCmd.SetArgs([]string{"invalid-command"})
		cmd.RootCmd.SilenceUsage = true
		cmd.RootCmd.SilenceErrors = true
		err := cmd.RootCmd.Execute()

		// Restore stderr
		// Восстанавливаем stderr
		w.Close()
		os.Stderr = old

		// Read output
		// Читаем вывод
		var buf bytes.Buffer
		buf.ReadFrom(r)
		output := buf.String()

		// Assertions
		// Проверки
		assert.Error(t, err)
		assert.Contains(t, output, "unknown command")
	})
}

// TestCommandFlags tests command flags
// TestCommandFlags тестирует флаги команд
func TestCommandFlags(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{
			name:     "add command flags - флаги команды add",
			args:     []string{"add", "--help"},
			expected: "Add a new entry",
		},
		{
			name:     "list command flags - флаги команды list",
			args:     []string{"list", "--help"},
			expected: "List commands",
		},
		{
			name:     "get command flags - флаги команды get",
			args:     []string{"get", "--help"},
			expected: "Get commands",
		},
		{
			name:     "delete command flags - флаги команды delete",
			args:     []string{"delete", "--help"},
			expected: "Delete an entry",
		},
		{
			name:     "update command flags - флаги команды update",
			args:     []string{"update", "--help"},
			expected: "Update an entry",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Capture stdout
			// Захватываем stdout
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			// Execute command with help flag
			// Выполняем команду с флагом help
			cmd.RootCmd.SetArgs(tt.args)
			cmd.RootCmd.SilenceUsage = true
			cmd.RootCmd.SilenceErrors = true
			err := cmd.RootCmd.Execute()

			// Restore stdout
			// Восстанавливаем stdout
			w.Close()
			os.Stdout = old

			// Read output
			// Читаем вывод
			var buf bytes.Buffer
			buf.ReadFrom(r)
			output := buf.String()

			// Assertions
			// Проверки
			assert.NoError(t, err)
			assert.Contains(t, output, tt.expected)
		})
	}
}

// TestStorageMockIntegration tests storage mock integration
// TestStorageMockIntegration тестирует интеграцию mock хранилища
func TestStorageMockIntegration(t *testing.T) {
	t.Run("mock storage integration - интеграция mock хранилища", func(t *testing.T) {
		// Create mock storage
		// Создаем mock хранилища
		mockStorage := mocks.NewMockStorage(t)

		// Set up mock expectations
		// Настраиваем ожидания mock'а
		mockStorage.On("Add", mock.AnythingOfType("storage.Entry")).Return(
			storage.Entry{ID: "test-id", Title: "Test", Password: "pass"}, nil)
		mockStorage.On("List").Return([]storage.Entry{
			{ID: "test-id", Title: "Test", Password: "pass"},
		})
		mockStorage.On("Get", "test-id").Return(
			storage.Entry{ID: "test-id", Title: "Test", Password: "pass"}, nil)
		mockStorage.On("Delete", "test-id").Return(nil)
		mockStorage.On("Update", mock.AnythingOfType("storage.Entry")).Return(nil)

		// Set the global Store to our mock
		// Устанавливаем глобальное Store в наш mock
		originalStore := cmd.Store
		cmd.Store = mockStorage
		defer func() { cmd.Store = originalStore }()

		// Test that mock is working
		// Тестируем, что mock работает
		entry, err := mockStorage.Add(storage.Entry{Title: "Test", Password: "pass"})
		assert.NoError(t, err)
		assert.Equal(t, "test-id", entry.ID)

		// Verify mock expectations
		// Проверяем ожидания mock'а
		mockStorage.AssertExpectations(t)
	})
}
