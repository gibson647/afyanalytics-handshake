package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"github.com/mambo-dev/afya-handshake/internal/config"
	"github.com/mambo-dev/afya-handshake/internal/handshake"
	"github.com/mambo-dev/afya-handshake/internal/httpclient"
	"github.com/mambo-dev/afya-handshake/internal/store"
)

func main() {
	cfg := config.Load()

	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0755); err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	st := store.New(db)
	client := handshake.NewClient(cfg.AfyaBaseURL)
	handler := httpclient.NewHandler(cfg, st, client)
	router := httpclient.NewRouter(handler)

	addr := ":" + cfg.Port
	log.Printf("server running on %s", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
