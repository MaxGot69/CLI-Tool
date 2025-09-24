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

// TestUpdateCommand tests the update command functionality
// TestUpdateCommand тестирует функциональность команды update
func TestUpdateCommand(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput string
		expectedError  bool
		mockSetup      func(*mocks.MockStorage)
	}{
		{
			name:           "successful update - успешное обновление",
			args:           []string{"update", "--id", "test-id", "--title", "Updated Title", "--password", "newpass"},
			expectedOutput: "Updating updated: test-id",
			expectedError:  false,
			mockSetup: func(m *mocks.MockStorage) {
				// Mock successful update operation
				// Мокируем успешную операцию обновления
				m.On("Update", mock.MatchedBy(func(entry storage.Entry) bool {
					return entry.ID == "test-id" && entry.Title == "Updated Title" && entry.Password == "newpass"
				})).Return(nil)
			},
		},
		{
			name:           "update with error - обновление с ошибкой",
			args:           []string{"update", "--id", "nonexistent-id", "--title", "Updated Title", "--password", "newpass"},
			expectedOutput: "Error updating entry:",
			expectedError:  true,
			mockSetup: func(m *mocks.MockStorage) {
				// Mock update error
				// Мокируем ошибку обновления
				m.On("Update", mock.AnythingOfType("storage.Entry")).Return(assert.AnError)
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
