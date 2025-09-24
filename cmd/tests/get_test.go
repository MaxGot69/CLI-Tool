package tests

import (
	"bytes"
	"os"
	"testing"
	"time"

	"mycli/cmd"
	"mycli/cmd/tests/mocks"
	"mycli/internal/storage"

	"github.com/stretchr/testify/assert"
)

// TestGetCommand tests the get command functionality
// TestGetCommand тестирует функциональность команды get
func TestGetCommand(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput string
		expectedError  bool
		mockSetup      func(*mocks.MockStorage)
	}{
		{
			name:           "successful get - успешное получение",
			args:           []string{"get", "--id", "test-id"},
			expectedOutput: "Found entry: Title=Test Title, Password=testpass",
			expectedError:  false,
			mockSetup: func(m *mocks.MockStorage) {
				// Mock successful get operation
				// Мокируем успешную операцию получения
				m.On("Get", "test-id").Return(
					storage.Entry{
						ID:        "test-id",
						Title:     "Test Title",
						Password:  "testpass",
						CreatedAt: time.Now(),
					}, nil)
			},
		},
		{
			name:           "get not found - запись не найдена",
			args:           []string{"get", "--id", "nonexistent-id"},
			expectedOutput: "Error getting entry:",
			expectedError:  true,
			mockSetup: func(m *mocks.MockStorage) {
				// Mock not found error
				// Мокируем ошибку "не найдено"
				m.On("Get", "nonexistent-id").Return(
					storage.Entry{}, assert.AnError)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock storage
			// Создаем mock хранилища
			mockStorage := mocks.NewMockStorage(t)
			tt.mockSetup(mockStorage)

			// Set the global Store to our mock
			// Устанавливаем глобальное Store в наш mock
			originalStore := cmd.Store
			cmd.Store = mockStorage
			defer func() { cmd.Store = originalStore }()

			// Capture stdout
			// Захватываем stdout
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			// Execute command
			// Выполняем команду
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
			if tt.expectedError {
				assert.Error(t, err, "Expected error but got none")
			} else {
				assert.NoError(t, err, "Expected no error but got: %v", err)
			}
			assert.Contains(t, output, tt.expectedOutput, "Output should contain expected text")

			// Verify mock expectations
			// Проверяем ожидания mock'а
			mockStorage.AssertExpectations(t)
		})
	}
}
