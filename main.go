package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Server struct {
	engine *Engine
}

type setRequest struct {
	Value string `json:"value"`
}

func NewServer(e *Engine) (s *Server) {
	return &Server{
		engine: e,
	}
}

func (s *Server) handlerSet(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))

	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
	}

	defer r.Body.Close()

	var value string
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		var req setRequest

		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, "invalid Json body", http.StatusBadRequest)
			return
		}

		value = req.Value
	} else {
		value = strings.TrimRight(string(body), "\r\n")
	}

	if err := s.engine.Set(key, value); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)

	fmt.Fprintln(w, "OK")
}

func (s *Server) handlerGet(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	val, err := s.engine.Get(key)

	if err != nil {
		if strings.Contains(err.Error(), "key not found") {
			http.Error(w, "key not found", http.StatusNotFound)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	fmt.Fprintln(w, val)
}

func (s *Server) handlerDelete(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if err := s.engine.Delete(key); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) routes() http.Handler {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /keys/{key}", s.handlerGet)
	mux.HandleFunc("POST /keys/{key}", s.handlerSet)
	mux.HandleFunc("DELETE /keys/{key}", s.handlerDelete)

	return mux
}

func main() {
	engine := NewEngine()

	defer engine.Close()

	engine.Restore()

	go engine.Compact()

	server := NewServer(engine)

	address := ":8080"
	//
	fmt.Printf("KV HTTP server listening at localhost%s\n", address)

	if err := http.ListenAndServe(address, server.routes()); err != nil {
		fmt.Println("Error", err)
	}
}
