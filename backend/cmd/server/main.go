package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/api"
	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/pdf"
	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/store"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := envOr("PORT", "8080")
	dbPath := envOr("DB_PATH", "./portal.db")
	internalKey := envOr("INTERNAL_API_KEY", "dev-internal-key")
	typstRoot := envOr("TYPST_ROOT", "../templates")
	typstTemplate := envOr("TYPST_TEMPLATE", "invoice.typ")
	seedPath := envOr("SEED_PATH", "../src/data/order.json")
	staticDir := os.Getenv("STATIC_DIR")
	corsOrigin := envOr("CORS_ORIGIN", "*")

	seed, err := store.LoadSeedFile(seedPath)
	if err != nil {
		log.Fatalf("load seed order: %v", err)
	}

	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer func() { _ = st.Close() }()

	if err := st.SeedIfEmpty(context.Background(), seed); err != nil {
		log.Fatalf("seed database: %v", err)
	}

	compiler := pdf.NewCompiler(typstRoot, typstTemplate)
	srv := api.New(api.Config{
		Store:          st,
		PDF:            compiler,
		Seed:           seed,
		InternalAPIKey: internalKey,
		StaticDir:      staticDir,
		CORSOrigin:     corsOrigin,
	})

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("buyer-portal backend listening on :%s (db=%s, typst=%v, static=%q)", port, dbPath, compiler.Available(), staticDir)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
	log.Println("server stopped cleanly")
}
