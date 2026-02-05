package main

import (
	"context"
	"fmt"
	"github.com/apcrz/go-rhythm/internal/adapters/input"
	"github.com/apcrz/go-rhythm/internal/adapters/storage"
	"github.com/apcrz/go-rhythm/internal/core/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	keyboard, err := input.NewLinuxKeyboard()
	if err != nil {
		fmt.Printf("\033[31m[ERRO]\033[0m Falha ao inicializar teclado: %v\n", err)
		os.Exit(1)
	}

	db, err := storage.NewSqliteRepo("gorhythm.db")
	if err != nil {
		fmt.Printf("\033[31m[ERRO]\033[0m Falha no banco de dados: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	fmt.Println("\033[32m┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓\033[0m")
	fmt.Println("\033[32m┃\033[0m  \033[1mGO-RHYTHM\033[0m - Monitor de Produtividade Ativo           \033[32m┃\033[0m")
	fmt.Println("\033[32m┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛\033[0m")
	fmt.Println("🚀 Capturando eventos dos seguintes dispositivos:")
	for _, name := range keyboard.GetDeviceNames() {
		fmt.Printf("   \033[34m•\033[0m %s\n", name)
	}
	fmt.Println("\n\033[90mPressione Ctrl+C para encerrar e salvar os dados.\033[0m")

	tracker := services.NewTracker(keyboard, db)

	server := &http.Server{
		Addr: ":8080",
	}

	go func() {
		gin.SetMode(gin.ReleaseMode)
		r := gin.New()
		r.Use(cors.Default())

		r.GET("/metrics", func(c *gin.Context) {
			startStr := c.Query("start")
			endStr := c.Query("end")

			start, err := strconv.ParseInt(startStr, 10, 64)
			if err != nil {
				c.JSON(400, gin.H{"error": "start inválido"})
				return
			}

			end, err := strconv.ParseInt(endStr, 10, 64)
			if err != nil {
				end = time.Now().Unix()
			}
			if end == 0 {
				end = time.Now().Unix()
			}

			data, err := db.GetRange(c.Request.Context(), start, end)
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}
			c.JSON(200, data)
		})

		fmt.Println("📡 API ativa em http://localhost:8080")
		server.Handler = r
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("\033[31m[ERRO] API: %v\033[0m\n", err)
		}
	}()

	go func() {
		<-sigChan
		fmt.Println("\n\033[33m[!] Sinal de interrupção recebido.\033[0m")
		fmt.Println("💾 Sincronizando buffer com o banco... Aguarde.")
		cancel()

		ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelShutdown()
		if err := server.Shutdown(ctxShutdown); err != nil {
			fmt.Printf("\033[31m[ERRO] ao desligar API: %v\033[0m\n", err)
		}
	}()

	if err := tracker.Start(ctx); err != nil {
		fmt.Printf("\033[31m[ERRO DURANTE EXECUÇÃO]: %v\033[0m\n", err)
	}

	userName := os.Getenv("USER")
	if userName == "" {
		userName = "Dev"
	}

	fmt.Println("\033[32m✅ Dados salvos com sucesso. Até logo, " + userName + "!\033[0m")
}
