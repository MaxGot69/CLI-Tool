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

// TestListCommand tests the list command functionality
// TestListCommand тестирует функциональность команды list
func TestListCommand(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput string
		mockSetup      func(*mocks.MockStorage)
	}{
		{
			name:           "list with entries - список с записями",
			args:           []string{"list"},
			expectedOutput: "Test Title",
			mockSetup: func(m *mocks.MockStorage) {
				// Mock successful list operation
				// Мокируем успешную операцию получения списка
				m.On("List").Return([]storage.Entry{
					{
						ID:        "test-id-1",
						Title:     "Test Title",
						Password:  "testpass",
						CreatedAt: time.Now(),
					},
					{
						ID:        "test-id-2",
						Title:     "Another Title",
						Password:  "anotherpass",
						CreatedAt: time.Now(),
					},
				})
			},
		},
		{
			name:           "list empty - пустой список",
			args:           []string{"list"},
			expectedOutput: "No entries found",
			mockSetup: func(m *mocks.MockStorage) {
				// Mock empty list
				// Мокируем пустой список
				m.On("List").Return([]storage.Entry{})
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
			assert.NoError(t, err, "Expected no error but got: %v", err)
			assert.Contains(t, output, tt.expectedOutput, "Output should contain expected text")

			// Verify mock expectations
			// Проверяем ожидания mock'а
			mockStorage.AssertExpectations(t)
		})
	}
}
