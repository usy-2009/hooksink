package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type config struct {
	dir             string
	maxBytes        int64
	addr            string
	path            string
	maxRequestBytes int64
}

type writeResponse struct {
	File  string `json:"file"`
	Bytes int    `json:"bytes"`
}

func main() {
	var cfg config
	flag.StringVar(&cfg.dir, "dir", "inbox", "directory for rotated payload files")
	flag.Int64Var(&cfg.maxBytes, "max-bytes", 1<<20, "rotate before the active file exceeds this size")
	flag.StringVar(&cfg.addr, "addr", "127.0.0.1:8080", "HTTP listen address")
	flag.StringVar(&cfg.path, "path", "/hook", "webhook endpoint path")
	flag.Int64Var(&cfg.maxRequestBytes, "max-request-bytes", 8<<20, "maximum request body size")
	flag.Parse()
	if err := run(cfg); err != nil {
		log.Fatal(err)
	}
}

func run(cfg config) error {
	if cfg.dir == "" {
		return fmt.Errorf("dir must not be empty")
	}
	if cfg.maxBytes <= 0 {
		return fmt.Errorf("max-bytes must be positive")
	}
	if cfg.maxRequestBytes <= 0 {
		return fmt.Errorf("max-request-bytes must be positive")
	}
	if cfg.path == "" || cfg.path[0] != '/' {
		return fmt.Errorf("path must start with /")
	}
	snk, err := newSink(cfg.dir, cfg.maxBytes)
	if err != nil {
		return err
	}
	defer snk.Close()

	mux := http.NewServeMux()
	mux.HandleFunc(cfg.path, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, cfg.maxRequestBytes)
		payload, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read body: "+err.Error(), http.StatusBadRequest)
			return
		}
		if len(payload) == 0 {
			http.Error(w, "empty payload", http.StatusBadRequest)
			return
		}
		path, err := snk.Append(payload)
		if err != nil {
			http.Error(w, "append payload: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(writeResponse{File: path, Bytes: len(payload)}); err != nil {
			log.Printf("encode response: %v", err)
		}
	})

	server := &http.Server{
		Addr:              cfg.addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("listening on %s path %s dir %s", cfg.addr, cfg.path, cfg.dir)
	return server.ListenAndServe()
}
