package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/apcrz/go-rhythm/internal/adapters/input"
	"github.com/apcrz/go-rhythm/internal/adapters/storage"
	"github.com/apcrz/go-rhythm/internal/core/services"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Aviso: Arquivo .env não encontrado, usando variáveis de sistema.")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	keyboard, err := input.NewLinuxKeyboard()
	if err != nil {
		fmt.Printf("\033[31m[ERRO]\033[0m Teclado: %v\n", err)
		os.Exit(1)
	}

	db, err := storage.NewSqliteRepo("gorhythm.db")
	if err != nil {
		fmt.Printf("\033[31m[ERRO]\033[0m SQLite: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	fmt.Println("\033[34m[GO-RHYTHM]\033[0m Daemon iniciado com sucesso.")
	fmt.Printf("\033[34m[DEVICE]\033[0m Monitorando: %v\n", keyboard.GetDeviceNames())

	tracker := services.NewTracker(keyboard, db)
	
	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_KEY")
	
	if supabaseURL != "" && supabaseKey != "" {
		syncer := services.NewSupabaseSyncer(db, supabaseURL, supabaseKey)
		go syncer.Run(ctx)
	} else {
		fmt.Println("\033[33m[AVISO]\033[0m Supabase não configurado. Rodando apenas em modo local.")
	}

	go func() {
		<-sigChan
		fmt.Println("\n\033[33m[!]\033[0m Encerrando e sincronizando buffer final...")
		cancel()
	}()

	if err := tracker.Start(ctx); err != nil {
		fmt.Printf("\033[31m[ERRO EXECUÇÃO]:\033[0m %v\n", err)
	}

	fmt.Println("\033[32m[OK]\033[0m Daemon finalizado de forma limpa.")
}
