BINARY_NAME=gorhythm
DB_NAME=gorhythm.db
GO_FILES=cmd/gorhythm/main.go

.PHONY: all build run clean report help

all: help

help:
	@echo "🎹 \033[1mGO-RHYTHM - Automação\033[0m"
	@echo "-------------------------------------------"
	@echo "\033[34mbuild\033[0m  - Compila o binário"
	@echo "\033[34mrun\033[0m    - Compila e executa com sudo (seguro)"
	@echo "\033[34mreport\033[0m - Mostra o Top 10 teclas por dispositivo"
	@echo "\033[34mclean\033[0m  - Remove o binário e limpa o banco de dados"
	@echo "-------------------------------------------"

build:
	@echo "🛠️  Compilando..."
	@go build -o $(BINARY_NAME) $(GO_FILES)

run: build
	@echo "🚀 Iniciando como root..."
	@sudo ./$(BINARY_NAME)

report:
	@echo "📊 \033[1mRelatório de Uso Atual:\033[0m"
	@if [ -f $(DB_NAME) ]; then \
		sqlite3 $(DB_NAME) "SELECT device_name, key_name, SUM(count) as total FROM keystrokes GROUP BY device_name, key_name ORDER BY total DESC LIMIT 10;"; \
	else \
		echo "❌ Banco de dados $(DB_NAME) não encontrado."; \
	fi

clean:
	@echo "🧹 Limpando tudo..."
	@rm -f $(BINARY_NAME)
	@rm -f $(DB_NAME)