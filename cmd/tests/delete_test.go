package tests

import (
	"bytes"
	"os"
	"testing"

	"mycli/cmd"
	"mycli/cmd/tests/mocks"

	"github.com/stretchr/testify/assert"
)

// TestDeleteCommand tests the delete command functionality
// TestDeleteCommand тестирует функциональность команды delete
func TestDeleteCommand(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput string
		expectedError  bool
		mockSetup      func(*mocks.MockStorage)
	}{
		{
			name:           "successful delete - успешное удаление",
			args:           []string{"delete", "--id", "test-id"},
			expectedOutput: "Entry deleted: test-id",
			expectedError:  false,
			mockSetup: func(m *mocks.MockStorage) {
				// Mock successful delete operation
				// Мокируем успешную операцию удаления
				m.On("Delete", "test-id").Return(nil)
			},
		},
		{
			name:           "delete with error - удаление с ошибкой",
			args:           []string{"delete", "--id", "nonexistent-id"},
			expectedOutput: "Error deleting entry:",
			expectedError:  true,
			mockSetup: func(m *mocks.MockStorage) {
				// Mock delete error
				// Мокируем ошибку удаления
				m.On("Delete", "nonexistent-id").Return(assert.AnError)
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
