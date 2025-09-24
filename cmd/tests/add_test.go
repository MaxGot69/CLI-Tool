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
	"github.com/stretchr/testify/mock"
)

// TestAddCommand tests the add command functionality
// TestAddCommand тестирует функциональность команды add
func TestAddCommand(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedOutput string
		expectedError  bool
		mockSetup      func(*mocks.MockStorage)
	}{
		{
			name:           "successful add - успешное добавление",
			args:           []string{"add", "--title", "Test Title", "--password", "testpass"},
			expectedOutput: "Entry saved: Title=Test Title, Password=testpass",
			expectedError:  false,
			mockSetup: func(m *mocks.MockStorage) {
				// Mock successful add operation
				// Мокируем успешную операцию добавления
				m.On("Add", mock.MatchedBy(func(entry storage.Entry) bool {
					return entry.Title == "Test Title" && entry.Password == "testpass"
				})).Return(
					storage.Entry{
						ID:        "test-id-123",
						Title:     "Test Title",
						Password:  "testpass",
						CreatedAt: time.Now(),
					}, nil)
			},
		},
		{
			name:           "add with storage error - добавление с ошибкой хранилища",
			args:           []string{"add", "--title", "Test Title", "--password", "testpass"},
			expectedOutput: "Error adding entry:",
			expectedError:  true,
			mockSetup: func(m *mocks.MockStorage) {
				// Mock storage error
				// Мокируем ошибку хранилища
				m.On("Add", mock.AnythingOfType("storage.Entry")).Return(
					storage.Entry{}, assert.AnError)
			},
		},
		{
			name:           "add with empty title - добавление с пустым заголовком",
			args:           []string{"add", "--title", "", "--password", "testpass"},
			expectedOutput: "Error adding entry:",
			expectedError:  true,
			mockSetup: func(m *mocks.MockStorage) {
				// Mock validation error
				// Мокируем ошибку валидации
				m.On("Add", mock.AnythingOfType("storage.Entry")).Return(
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
