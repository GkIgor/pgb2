# Makefile para pgb2

.PHONY: all build test lint clean install-tools

# Variáveis de compilação
BINARY_NAME=pgb2
GOOS_TARGET=linux
GOARCH_TARGET=amd64

# Target padrão
all: build

# Compila a aplicação para ser executada em uma VPS DigitalOcean (Linux AMD64)
build:
	@echo "Construindo $(BINARY_NAME) para $(GOOS_TARGET)/$(GOARCH_TARGET)..."
	mkdir -p build
	GOOS=$(GOOS_TARGET) GOARCH=$(GOARCH_TARGET) go build -o build/$(BINARY_NAME) .
	@echo "Construção concluída. Executável: $(BINARY_NAME)"

# Executa todos os testes unitários
test:
	@echo "Executando testes..."
	go test ./...

# Executa as verificações de lint
lint: install-tools
	@echo "Executando lint com golangci-lint e go vet..."
	golangci-lint run ./...
	go vet ./...

# Instala as ferramentas de desenvolvimento necessárias
install-tools:
	@echo "Verificando e instalando golangci-lint..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Limpa os artefatos de build
clean:
	@echo "Limpando artefatos de build..."
	go clean
	rm -f $(BINARY_NAME)
	@echo "Limpeza concluída."

.PHONY: help
help:
	@echo "Targets disponíveis:"
	@echo "  all           - Constrói o executável (padrão)"
	@echo "  build         - Constrói o executável para Linux AMD64"
	@echo "  test          - Executa todos os testes unitários"
	@echo "  lint          - Executa as verificações de lint (requer golangci-lint)"
	@echo "  install-tools - Instala ferramentas de desenvolvimento (golangci-lint)"
	@echo "  clean         - Remove o executável e arquivos temporários"
