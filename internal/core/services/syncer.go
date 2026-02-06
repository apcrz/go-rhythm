package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/apcrz/go-rhythm/internal/core/ports"
)

type SupabaseSyncer struct {
	repo     ports.Repository
	url      string
	apiKey   string
	interval time.Duration
}

func NewSupabaseSyncer(repo ports.Repository, url, key string) *SupabaseSyncer {
	return &SupabaseSyncer{
		repo:     repo,
		url:      url + "/rest/v1/keystrokes",
		apiKey:   key,
		interval: 1 * time.Hour,
	}
}

func (s *SupabaseSyncer) Run(ctx context.Context) {
	fmt.Println("\033[34m[SYNCER]\033[0m Trabalhador iniciado (Intervalo: 1h)")
	
	s.sync(ctx)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("\033[33m[SYNCER]\033[0m Encerrando sincronizador...")
			return
		case <-ticker.C:
			s.sync(ctx)
		}
	}
}

func (s *SupabaseSyncer) sync(ctx context.Context) {
	records, err := s.repo.GetUnsynced(ctx, 100)
	if err != nil {
		fmt.Printf("\033[31m[SYNCER ERRO]\033[0m Falha ao ler SQLite: %v\n", err)
		return
	}

	if len(records) == 0 {
		return
	}

	var ids []int64
	for _, r := range records {
		ids = append(ids, r.ID)
	}

	jsonData, err := json.Marshal(records)
	if err != nil {
		fmt.Printf("\033[31m[SYNCER ERRO]\033[0m Falha no Marshal: %v\n", err)
		return
	}

	req, err := http.NewRequestWithContext(ctx, "POST", s.url, bytes.NewBuffer(jsonData))
	if err != nil {
		return
	}

	req.Header.Set("apikey", s.apiKey)
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")
	
	req.Header.Set("Content-Profile", "rhythm") 
	
	req.Header.Set("Prefer", "return=minimal")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	
	if err != nil {
		fmt.Printf("\033[31m[SYNCER ERRO]\033[0m Sem conexão com Supabase: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if err := s.repo.MarkAsSynced(ctx, ids); err != nil {
			fmt.Printf("\033[31m[SYNCER ERRO]\033[0m Falha ao atualizar SQLite local: %v\n", err)
		} else {
			fmt.Printf("\033[32m[SYNCER SUCCESS]\033[0m %d registros enviados para o schema 'rhythm'\n", len(records))
		}
	} else {
		fmt.Printf("\033[31m[SYNCER ERRO]\033[0m Supabase rejeitou (Status %d)\n", resp.StatusCode)
	}
}