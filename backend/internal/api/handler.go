package api

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/models"
	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/pdf"
	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/store"
)

type Config struct {
	Store          *store.Store
	PDF            *pdf.Compiler
	Seed           *models.SeedOrder
	InternalAPIKey string
	StaticDir      string
	CORSOrigin     string
}

type Server struct {
	cfg Config
	mux *http.ServeMux
}

func New(cfg Config) *Server {
	s := &Server{
		cfg: cfg,
		mux: http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.corsMiddleware(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealthz)
	s.mux.HandleFunc("GET /api/orders/{token}", s.handleGetOrder)
	s.mux.HandleFunc("GET /api/orders/{token}/invoice.pdf", s.handleGetInvoicePDF)

	s.mux.HandleFunc("PATCH /api/internal/orders/{number}/items/{itemId}", s.requireInternalKey(s.handlePatchItem))
	s.mux.HandleFunc("PATCH /api/internal/orders/{number}/payment", s.requireInternalKey(s.handlePatchPayment))
	s.mux.HandleFunc("POST /api/internal/orders/{number}/reset", s.requireInternalKey(s.handleResetOrder))

	if s.cfg.StaticDir != "" {
		s.mux.Handle("/", s.spaHandler(s.cfg.StaticDir))
	}
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	typstState := "unavailable"
	if s.cfg.PDF != nil && s.cfg.PDF.Available() {
		typstState = "available"
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"typst":  typstState,
	})
}

func (s *Server) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	order, err := s.cfg.Store.GetOrderByToken(r.Context(), token)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Заявка не найдена")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ошибка чтения заявки")
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (s *Server) handleGetInvoicePDF(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	order, err := s.cfg.Store.GetOrderByToken(r.Context(), token)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Заявка не найдена")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ошибка чтения заявки")
		return
	}
	if order.ProcessedCount == 0 {
		writeError(w, http.StatusConflict, "Счёт пока не может быть сформирован: ни одна позиция ещё не подобрана")
		return
	}

	etag := pdf.ETagForOrder(order)
	if match := r.Header.Get("If-None-Match"); match != "" && strings.TrimSpace(match) == etag {
		w.Header().Set("ETag", etag)
		w.WriteHeader(http.StatusNotModified)
		return
	}

	pdfBytes, etag, err := s.cfg.PDF.CompileInvoice(r.Context(), order)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Ошибка генерации PDF-счёта: %v", err))
		return
	}

	disposition := "inline"
	if r.URL.Query().Get("download") == "1" {
		disposition = "attachment"
	}
	filename := fmt.Sprintf("invoice-DEMO-%s-v%d.pdf", order.Number, order.Version)

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("%s; filename=\"%s\"", disposition, filename))
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, must-revalidate")
	w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}

func (s *Server) handlePatchItem(w http.ResponseWriter, r *http.Request) {
	number := r.PathValue("number")
	itemID, err := strconv.Atoi(r.PathValue("itemId"))
	if err != nil || itemID <= 0 {
		writeError(w, http.StatusBadRequest, "Некорректный номер позиции")
		return
	}

	var req models.UpdateItemRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректный JSON в теле запроса")
		return
	}

	order, err := s.cfg.Store.UpdateItem(r.Context(), number, itemID, req)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Заявка или позиция не найдены")
		return
	}
	if errors.Is(err, store.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ошибка обновления позиции")
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (s *Server) handlePatchPayment(w http.ResponseWriter, r *http.Request) {
	number := r.PathValue("number")
	var req models.UpdatePaymentRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректный JSON в теле запроса")
		return
	}

	order, err := s.cfg.Store.UpdatePayment(r.Context(), number, req.PaymentStatus)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Заявка не найдена")
		return
	}
	if errors.Is(err, store.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ошибка обновления статуса оплаты")
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (s *Server) handleResetOrder(w http.ResponseWriter, r *http.Request) {
	number := r.PathValue("number")
	if s.cfg.Seed == nil || number != s.cfg.Seed.Number {
		writeError(w, http.StatusNotFound, "Сброс поддерживается только для учебной заявки "+s.cfg.Seed.Number)
		return
	}

	order, err := s.cfg.Store.ResetOrder(r.Context(), number, s.cfg.Seed)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Заявка не найдена")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ошибка сброса заявки")
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (s *Server) requireInternalKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provided := r.Header.Get("X-API-Key")
		expected := s.cfg.InternalAPIKey
		if expected == "" || len(provided) != len(expected) || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
			writeError(w, http.StatusUnauthorized, "Требуется валидный заголовок X-API-Key")
			return
		}
		next(w, r)
	}
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	origin := s.cfg.CORSOrigin
	if origin == "" {
		origin = "*"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key, If-None-Match")
		w.Header().Set("Access-Control-Expose-Headers", "ETag, Content-Disposition")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) spaHandler(staticDir string) http.Handler {
	fs := http.FileServer(http.Dir(staticDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/healthz" {
			http.NotFound(w, r)
			return
		}
		clean := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		target := filepath.Join(staticDir, clean)
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
