# 🔐 MyCLI - Мощный CLI менеджер паролей

<div align="center">

![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Build Status](https://img.shields.io/badge/Build-Passing-brightgreen?style=for-the-badge)
![Security](https://img.shields.io/badge/Security-AES--GCM-blue?style=for-the-badge)

**Современный CLI инструмент для безопасного управления паролями с поддержкой gRPC API**

[🚀 Быстрый старт](#-быстрый-старт) • [📖 Документация](#-документация) • [🔧 Установка](#-установка) • [💡 Примеры](#-примеры)

</div>

---

## ✨ Особенности

- 🔐 **AES-GCM шифрование** - современный и безопасный алгоритм шифрования
- 🗄️ **Два типа хранения** - в памяти (Memory) и в зашифрованном JSON файле
- 🌐 **gRPC API** - современный RPC протокол для удаленного доступа
- 🖥️ **CLI интерфейс** - удобные команды с автодополнением
- 🧪 **Полное тестирование** - интеграционные тесты с mock'ами
- 🏗️ **Чистая архитектура** - SOLID принципы и dependency injection
- 🚀 **Кроссплатформенность** - работает на Linux, macOS, Windows
- 📊 **Красивый вывод** - таблицы и цветной вывод

## 🚀 Быстрый старт

### Установка

```bash
# Клонируем репозиторий
git clone https://github.com/MaxGot69/CLI-Tool.git
cd CLI-Tool

# Собираем проект
make build

# Или вручную
go build -o bin/mycli cmd/mycli/main.go
```

### Первое использование

```bash
# Добавляем пароль
./bin/mycli add -t "Gmail" -p "mypassword123"

# Просматриваем все пароли
./bin/mycli list

# Получаем конкретный пароль
./bin/mycli get -i "entry-id"

# Обновляем пароль
./bin/mycli update -i "entry-id" -t "Gmail" -p "newpassword"

# Удаляем пароль
./bin/mycli delete -i "entry-id"
```

## 📖 Документация

### CLI Команды

| Команда | Описание | Пример |
|---------|----------|--------|
| `add` | Добавить новый пароль | `mycli add -t "Gmail" -p "pass123"` |
| `list` | Показать все пароли | `mycli list` |
| `get` | Получить пароль по ID | `mycli get -i "uuid"` |
| `update` | Обновить пароль | `mycli update -i "uuid" -t "New Title" -p "newpass"` |
| `delete` | Удалить пароль | `mycli delete -i "uuid"` |
| `server` | Запустить gRPC сервер | `mycli server` |
| `client` | Тестировать gRPC клиент | `mycli client` |

### Флаги

| Флаг | Короткий | Описание | По умолчанию |
|------|----------|----------|--------------|
| `--title` | `-t` | Название сервиса | - |
| `--password` | `-p` | Пароль | - |
| `--id` | `-i` | ID записи | - |
| `--storage` | - | Тип хранилища (memory/json) | memory |

### Конфигурация

Создайте файл `mycli.yaml`:

```yaml
storage_type: json
json_file_path: data.json
encryption_key: your-32-character-encryption-key-here
```

## 🔧 Установка

### Требования

- Go 1.25+
- Git

### Сборка из исходников

```bash
# Клонируем репозиторий
git clone https://github.com/MaxGot69/CLI-Tool.git
cd CLI-Tool

# Устанавливаем зависимости
go mod download

# Собираем для текущей платформы
make build

# Собираем для всех платформ
make build-all

# Запускаем тесты
make test

# Проверяем код
make lint
```

### Docker

```bash
# Собираем Docker образ
docker build -t mycli .

# Запускаем контейнер
docker run -it --rm mycli
```

## 💡 Примеры

### Базовое использование

```bash
# Добавляем несколько паролей
mycli add -t "GitHub" -p "github_password_123"
mycli add -t "AWS Console" -p "aws_secret_key"
mycli add -t "Bank Account" -p "banking_password"

# Просматриваем все пароли
mycli list
```

### Работа с JSON хранилищем

```bash
# Переключаемся на JSON хранилище
mycli --storage json add -t "Database" -p "db_password"

# Пароли сохраняются в data.json в зашифрованном виде
cat data.json
```

### gRPC сервер

```bash
# Запускаем сервер
mycli server

# В другом терминале тестируем клиент
mycli client
```

### Программное использование

```go
package main

import (
    "mycli/internal/storage"
    "mycli/internal/crypto"
)

func main() {
    // Создаем хранилище
    store := storage.NewMemoryStorage()
    
    // Добавляем запись
    entry, err := store.Add(storage.Entry{
        Title:    "My Service",
        Password: "secret123",
    })
    
    if err != nil {
        panic(err)
    }
    
    // Получаем все записи
    entries := store.List()
    for _, e := range entries {
        fmt.Printf("ID: %s, Title: %s\n", e.ID, e.Title)
    }
}
```

## 🏗️ Архитектура

```
CLI Tool/
├── cmd/                    # CLI команды
│   ├── add.go             # Добавление записи
│   ├── list.go            # Список записей
│   ├── get.go             # Получение записи
│   ├── delete.go          # Удаление записи
│   ├── update.go          # Обновление записи
│   ├── server.go          # gRPC сервер
│   └── client.go          # gRPC клиент
├── internal/
│   ├── storage/           # Слой хранения
│   │   ├── interface.go   # Интерфейс Storage
│   │   ├── memory.go      # Хранение в памяти
│   │   └── jsonfile.go    # Хранение в JSON
│   ├── crypto/            # Шифрование
│   │   └── aes.go         # AES-GCM реализация
│   └── app/
│       ├── model/         # Модели данных
│       └── grpc/          # gRPC API
├── cmd/tests/             # Тесты
│   ├── mocks/             # Mock объекты
│   └── *_test.go          # Тестовые файлы
├── proto/                 # gRPC протокол
├── Makefile              # Автоматизация сборки
└── README.md             # Документация
```

## 🔐 Безопасность

- **AES-GCM шифрование** - использует современный алгоритм шифрования
- **Уникальные nonce** - для каждого шифрования генерируется новый nonce
- **Base64 кодирование** - для безопасного хранения в JSON
- **Валидация данных** - проверка входных параметров
- **Безопасное хранение** - пароли никогда не хранятся в открытом виде

## 🧪 Тестирование

```bash
# Запуск всех тестов
make test

# Запуск тестов с покрытием
make test-coverage

# Запуск конкретных тестов
go test ./cmd/tests/... -v

# Запуск тестов с race detection
go test -race ./...
```

## 📊 Производительность

- **Memory Storage**: ~1ms на операцию
- **JSON Storage**: ~5ms на операцию (включая шифрование)
- **gRPC API**: ~2ms на запрос
- **Память**: ~1MB для 1000 записей

## 🤝 Вклад в проект

1. Форкните репозиторий
2. Создайте ветку для новой функции (`git checkout -b feature/amazing-feature`)
3. Зафиксируйте изменения (`git commit -m 'Add amazing feature'`)
4. Отправьте в ветку (`git push origin feature/amazing-feature`)
5. Откройте Pull Request

## 📝 Лицензия

Этот проект лицензирован под MIT License - см. файл [LICENSE](LICENSE) для деталей.

## 👨‍💻 Автор

**MaxGot69**
- GitHub: [@MaxGot69](https://github.com/MaxGot69)
- Email: gotovchenko04@bk.ru

## 🙏 Благодарности

- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Viper](https://github.com/spf13/viper) - конфигурация
- [Testify](https://github.com/stretchr/testify) - тестирование
- [gRPC](https://grpc.io/) - RPC framework

---

<div align="center">

**⭐ Если проект понравился, поставьте звезду! ⭐**

[🔝 Наверх](#-mycli---мощный-cli-менеджер-паролей)

</div>

---

# 🔐 MyCLI - Powerful CLI Password Manager

<div align="center">

![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)
![Build Status](https://img.shields.io/badge/Build-Passing-brightgreen?style=for-the-badge)
![Security](https://img.shields.io/badge/Security-AES--GCM-blue?style=for-the-badge)

**Modern CLI tool for secure password management with gRPC API support**

[🚀 Quick Start](#-quick-start) • [📖 Documentation](#-documentation) • [🔧 Installation](#-installation) • [💡 Examples](#-examples)

</div>

---

## ✨ Features

- 🔐 **AES-GCM Encryption** - modern and secure encryption algorithm
- 🗄️ **Dual Storage** - in-memory (Memory) and encrypted JSON file storage
- 🌐 **gRPC API** - modern RPC protocol for remote access
- 🖥️ **CLI Interface** - convenient commands with auto-completion
- 🧪 **Full Testing** - integration tests with mocks
- 🏗️ **Clean Architecture** - SOLID principles and dependency injection
- 🚀 **Cross-platform** - works on Linux, macOS, Windows
- 📊 **Beautiful Output** - tables and colored output

## 🚀 Quick Start

### Installation

```bash
# Clone the repository
git clone https://github.com/MaxGot69/CLI-Tool.git
cd CLI-Tool

# Build the project
make build

# Or manually
go build -o bin/mycli cmd/mycli/main.go
```

### First Use

```bash
# Add a password
./bin/mycli add -t "Gmail" -p "mypassword123"

# View all passwords
./bin/mycli list

# Get a specific password
./bin/mycli get -i "entry-id"

# Update a password
./bin/mycli update -i "entry-id" -t "Gmail" -p "newpassword"

# Delete a password
./bin/mycli delete -i "entry-id"
```

## 📖 Documentation

### CLI Commands

| Command | Description | Example |
|---------|-------------|---------|
| `add` | Add new password | `mycli add -t "Gmail" -p "pass123"` |
| `list` | Show all passwords | `mycli list` |
| `get` | Get password by ID | `mycli get -i "uuid"` |
| `update` | Update password | `mycli update -i "uuid" -t "New Title" -p "newpass"` |
| `delete` | Delete password | `mycli delete -i "uuid"` |
| `server` | Start gRPC server | `mycli server` |
| `client` | Test gRPC client | `mycli client` |

### Flags

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--title` | `-t` | Service name | - |
| `--password` | `-p` | Password | - |
| `--id` | `-i` | Entry ID | - |
| `--storage` | - | Storage type (memory/json) | memory |

### Configuration

Create `mycli.yaml` file:

```yaml
storage_type: json
json_file_path: data.json
encryption_key: your-32-character-encryption-key-here
```

## 🔧 Installation

### Requirements

- Go 1.25+
- Git

### Build from Source

```bash
# Clone the repository
git clone https://github.com/MaxGot69/CLI-Tool.git
cd CLI-Tool

# Install dependencies
go mod download

# Build for current platform
make build

# Build for all platforms
make build-all

# Run tests
make test

# Check code
make lint
```

### Docker

```bash
# Build Docker image
docker build -t mycli .

# Run container
docker run -it --rm mycli
```

## 💡 Examples

### Basic Usage

```bash
# Add several passwords
mycli add -t "GitHub" -p "github_password_123"
mycli add -t "AWS Console" -p "aws_secret_key"
mycli add -t "Bank Account" -p "banking_password"

# View all passwords
mycli list
```

### Working with JSON Storage

```bash
# Switch to JSON storage
mycli --storage json add -t "Database" -p "db_password"

# Passwords are saved in data.json in encrypted form
cat data.json
```

### gRPC Server

```bash
# Start server
mycli server

# In another terminal test client
mycli client
```

### Programmatic Usage

```go
package main

import (
    "mycli/internal/storage"
    "mycli/internal/crypto"
)

func main() {
    // Create storage
    store := storage.NewMemoryStorage()
    
    // Add entry
    entry, err := store.Add(storage.Entry{
        Title:    "My Service",
        Password: "secret123",
    })
    
    if err != nil {
        panic(err)
    }
    
    // Get all entries
    entries := store.List()
    for _, e := range entries {
        fmt.Printf("ID: %s, Title: %s\n", e.ID, e.Title)
    }
}
```

## 🏗️ Architecture

```
CLI Tool/
├── cmd/                    # CLI commands
│   ├── add.go             # Add entry
│   ├── list.go            # List entries
│   ├── get.go             # Get entry
│   ├── delete.go          # Delete entry
│   ├── update.go          # Update entry
│   ├── server.go          # gRPC server
│   └── client.go          # gRPC client
├── internal/
│   ├── storage/           # Storage layer
│   │   ├── interface.go   # Storage interface
│   │   ├── memory.go      # Memory storage
│   │   └── jsonfile.go    # JSON file storage
│   ├── crypto/            # Encryption
│   │   └── aes.go         # AES-GCM implementation
│   └── app/
│       ├── model/         # Data models
│       └── grpc/          # gRPC API
├── cmd/tests/             # Tests
│   ├── mocks/             # Mock objects
│   └── *_test.go          # Test files
├── proto/                 # gRPC protocol
├── Makefile              # Build automation
└── README.md             # Documentation
```

## 🔐 Security

- **AES-GCM Encryption** - uses modern encryption algorithm
- **Unique nonces** - new nonce generated for each encryption
- **Base64 encoding** - for safe storage in JSON
- **Data validation** - input parameter validation
- **Secure storage** - passwords never stored in plain text

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific tests
go test ./cmd/tests/... -v

# Run tests with race detection
go test -race ./...
```

## 📊 Performance

- **Memory Storage**: ~1ms per operation
- **JSON Storage**: ~5ms per operation (including encryption)
- **gRPC API**: ~2ms per request
- **Memory**: ~1MB for 1000 entries

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 👨‍💻 Author

**MaxGot69**
- GitHub: [@MaxGot69](https://github.com/MaxGot69)
- Email: maxgot69@example.com

## 🙏 Acknowledgments

- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Viper](https://github.com/spf13/viper) - configuration
- [Testify](https://github.com/stretchr/testify) - testing
- [gRPC](https://grpc.io/) - RPC framework

---

<div align="center">

**⭐ If you liked the project, give it a star! ⭐**

[🔝 Back to top](#-mycli---powerful-cli-password-manager)

</div>
