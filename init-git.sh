#!/bin/bash

# MyCLI - Git Repository Initialization Script
# Скрипт инициализации Git репозитория для MyCLI

set -e

echo "🚀 Initializing MyCLI Git repository..."

# Initialize git repository
git init

# Add all files
git add .

# Create initial commit
git commit -m "🎉 Initial commit: MyCLI - Powerful CLI Password Manager

✨ Features:
- AES-GCM encryption
- Dual storage (Memory/JSON)
- gRPC API support
- CLI interface with Cobra
- Full test coverage
- Cross-platform builds
- Docker support
- CI/CD pipeline

🏗️ Architecture:
- Clean architecture with SOLID principles
- Dependency injection
- Interface-based design
- Mock testing with testify

📦 Build System:
- Makefile with 30+ targets
- Multi-platform builds
- Docker multi-stage builds
- GitHub Actions CI/CD

🔐 Security:
- AES-GCM encryption
- Secure password storage
- Input validation
- Non-root Docker user

🧪 Testing:
- Unit tests
- Integration tests
- Mock testing
- Coverage reports

📚 Documentation:
- Comprehensive README (RU/EN)
- API documentation
- Usage examples
- Architecture diagrams"

echo "✅ Git repository initialized successfully!"
echo "📝 Next steps:"
echo "   1. Add remote: git remote add origin https://github.com/MaxGot69/CLI-Tool.git"
echo "   2. Push: git push -u origin main"
echo "   3. Create releases: make release"
echo "   4. Run tests: make test"
echo "   5. Build: make build-all"
