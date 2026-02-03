# 🎹 Go-Rhythm

Go-Rhytm é um monitor de produtividade e cadência de digitação desenvolvido em GO, focado em alta performance e baixo consumo de recursos. A ferramenta utiliza a interface `evdev` do kernel do Linux para capturar eventos de múltiplos teclados simultaneamente, permitindo uma análise comparativa de performance entre diferentes hardwares (ex: teclado embarcado vs teclado mecânico USB).

# 🚀 Organização Técnica

- **Arquitetura Hexagonal (Ports & Adapters)**: o core da aplicação é totalmente desacoplado dos drivers de entrada e do banco de dados, facilitando a extensibilidade e manutenção;
- **Concorrência Nativa**: Utiliza goroutines para monitorar múltiplos dispositivos de entrada sem bloqueio e canais para comunicação segura entre threads;
- **Buffer & Batch Persistense**: Implementa uma estratégia de persisência em lote (a cada 10s ou no encerramento) para minimizar o I/O no disco, e garantir a vida útil do SSD;
- **Multi-Device Aware**: Identifica e separa as métricas por dispositivo físico, permitindo insights ergonomicos e de performance específicos;

# 🛠️ Stack Tecnológica
- **Linguagem**: Go (Golang);
- **Input**: `evdev` (Linux Input Event Device);
- **Database**: SQLite 3;
- **Arquitetura**: Clean Architecture / Hexagonal Architecture;

# 📂 Estrutura do Projeto

```
.
├── cmd/gorhythm        # Entry point da aplicação
├── internal/
│   ├── core/           # Regras de negócio e Interfaces (Ports)
│   │   ├── ports/      # Definição dos contratos
│   │   └── services/   # Orquestração (Tracker)
│   └── adapters/       # Implementações específicas (Adapters)
│       ├── input/      # Driver de teclado Linux
│       └── storage/    # Persistência em SQLite
└── Makefile            # Automação de build e execução
```

# ⚙️ Como Executar
Este utilitário requer acesso aos arquivos de dispositivos em `/dev/input/`. Por segurança, recomendamos o uso do binário compilado co mpermissões elevadas via `sudo` em vez de alterar as permissões globais do usuário.

**Pré-requisitos:**
- Go 1.20+;
- SQLite 3;
- Sistema Linux (Kubuntu/Ubuntu/Xubuntu/Debian recomendados). 

**Comandos**:

```bash
# Para compilar e rodar imediatamente
make run

# Para ver o relatório de teclas mais digitadas
make report

# Para limpar binários e o banco de dados
make clean
```

# 📊 Insights de Produto (Roadmap)

Como uma ferramenta de analise de produtividade, o **Go-Rhythm** planeja evoluir as seguintes funcionalidades:
- **Dashboard em Next.js**: Visualização de WPM (Words Per Minute) em tempo real via API local;
- **Window Context**: Identificar em qual software as teclas foram digitadas (VSCode, Terminal, Browser, etc);
- **Privacy Filter**: Proteção nativa para não persistir padrões que se assemelhem a senhas ou dados sensíveis;
- **Gamificação**: Implementar desafios e metas diárias para incentivar a produtividade;