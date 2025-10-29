package handlers

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"wb-l0/internal/cache"
)

type Handler struct {
	cache *cache.Cache
	tmpl  *template.Template
}

func New(cache *cache.Cache) *Handler {
	tmpl := template.Must(template.ParseFiles("web/templates/index.html"))

	return &Handler{
		cache: cache,
		tmpl:  tmpl,
	}
}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	orderUID := chi.URLParam(r, "id")

	if orderUID == "" {
		http.Error(w, "order_uid is required", http.StatusBadRequest)
		return
	}

	order, exists := h.cache.Get(orderUID)
	if !exists {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(order); err != nil {
		log.Printf("ERROR: Failed to encode order: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) IndexPage(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"CacheSize": h.cache.Size(),
	}

	if err := h.tmpl.Execute(w, data); err != nil {
		log.Printf("ERROR: Failed to execute template: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "ok",
		"cache_size": h.cache.Size(),
	})
}

func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"orders_in_cache": h.cache.Size(),
	})
}
