package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/api"
	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/models"
	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/pdf"
	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/store"
)

const testInternalKey = "test-secret-key"

func newTestServer(t *testing.T) http.Handler {
	t.Helper()

	repoRoot := filepath.Join("..", "..", "..")
	seed, err := store.LoadSeedFile(filepath.Join(repoRoot, "src", "data", "order.json"))
	if err != nil {
		t.Fatalf("load seed: %v", err)
	}

	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	if err := st.SeedIfEmpty(context.Background(), seed); err != nil {
		t.Fatalf("seed db: %v", err)
	}

	compiler := pdf.NewCompiler(filepath.Join(repoRoot, "templates"), "invoice.typ")
	srv := api.New(api.Config{
		Store:          st,
		PDF:            compiler,
		Seed:           seed,
		InternalAPIKey: testInternalKey,
	})
	return srv.Handler()
}

func TestSeededOrderAndTokenAccessControl(t *testing.T) {
	h := newTestServer(t)

	// Unknown token -> 404
	rec404 := httptest.NewRecorder()
	h.ServeHTTP(rec404, httptest.NewRequest(http.MethodGet, "/api/orders/wrong-token", nil))
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown token, got %d", rec404.Code)
	}

	// Valid seeded token -> 200 with exact 13178600 kopecks (9 matched, 1 pending)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/orders/"+store.DemoAccessToken, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var order models.Order
	if err := json.Unmarshal(rec.Body.Bytes(), &order); err != nil {
		t.Fatalf("decode order: %v", err)
	}
	if order.Number != "853933" {
		t.Fatalf("expected order 853933, got %s", order.Number)
	}
	if order.ProcessedCount != 9 || order.TotalCount != 10 {
		t.Fatalf("expected 9/10 processed, got %d/%d", order.ProcessedCount, order.TotalCount)
	}
	if order.TotalKopecks != 13178600 {
		t.Fatalf("expected 13178600 kopecks, got %d", order.TotalKopecks)
	}
	if order.ProcessingStatus != "sourcing" || order.PaymentStatus != "unpaid" {
		t.Fatalf("unexpected statuses: processing=%s payment=%s", order.ProcessingStatus, order.PaymentStatus)
	}
}

func TestInternalAuthAndItemMutationAndReset(t *testing.T) {
	h := newTestServer(t)

	patchBody := []byte(`{
		"supplierName": "Тройник ПВХ для наружной канализации DN160/110, 45°",
		"supplierSku": "DEMO-010",
		"unitPriceKopecks": 148500,
		"shippingEta": "5-7 рабочих дней после оплаты",
		"status": "matched"
	}`)

	// Missing key -> 401
	recNoKey := httptest.NewRecorder()
	h.ServeHTTP(recNoKey, httptest.NewRequest(http.MethodPatch, "/api/internal/orders/853933/items/10", bytes.NewReader(patchBody)))
	if recNoKey.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without X-API-Key, got %d", recNoKey.Code)
	}

	// Wrong key -> 401
	reqWrong := httptest.NewRequest(http.MethodPatch, "/api/internal/orders/853933/items/10", bytes.NewReader(patchBody))
	reqWrong.Header.Set("X-API-Key", "bad-key")
	recWrong := httptest.NewRecorder()
	h.ServeHTTP(recWrong, reqWrong)
	if recWrong.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with wrong X-API-Key, got %d", recWrong.Code)
	}

	// Valid key -> 200, recalculated total 13772600 (13178600 + 4*148500), version incremented to 2
	reqOK := httptest.NewRequest(http.MethodPatch, "/api/internal/orders/853933/items/10", bytes.NewReader(patchBody))
	reqOK.Header.Set("X-API-Key", testInternalKey)
	recOK := httptest.NewRecorder()
	h.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200 on PATCH item, got %d: %s", recOK.Code, recOK.Body.String())
	}

	var updated models.Order
	if err := json.Unmarshal(recOK.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode updated order: %v", err)
	}
	if updated.TotalKopecks != 13772600 {
		t.Fatalf("expected recalculated total 13772600, got %d", updated.TotalKopecks)
	}
	if updated.ProcessedCount != 10 || updated.ProcessingStatus != "offer_ready" {
		t.Fatalf("expected 10 matched + offer_ready, got %d + %s", updated.ProcessedCount, updated.ProcessingStatus)
	}
	if updated.Version != 2 {
		t.Fatalf("expected version 2, got %d", updated.Version)
	}

	// Mark paid -> version 3, fulfillment
	payReq := httptest.NewRequest(http.MethodPatch, "/api/internal/orders/853933/payment", bytes.NewReader([]byte(`{"paymentStatus":"paid"}`)))
	payReq.Header.Set("X-API-Key", testInternalKey)
	payRec := httptest.NewRecorder()
	h.ServeHTTP(payRec, payReq)
	if payRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on PATCH payment, got %d", payRec.Code)
	}
	var paid models.Order
	_ = json.Unmarshal(payRec.Body.Bytes(), &paid)
	if paid.PaymentStatus != "paid" || paid.ProcessingStatus != "fulfillment" || paid.Version != 3 {
		t.Fatalf("unexpected paid state: %+v", paid)
	}

	// Reset -> back to 9/10, 13178600, version 4
	resetReq := httptest.NewRequest(http.MethodPost, "/api/internal/orders/853933/reset", nil)
	resetReq.Header.Set("X-API-Key", testInternalKey)
	resetRec := httptest.NewRecorder()
	h.ServeHTTP(resetRec, resetReq)
	if resetRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on reset, got %d", resetRec.Code)
	}
	var resetOrder models.Order
	_ = json.Unmarshal(resetRec.Body.Bytes(), &resetOrder)
	if resetOrder.ProcessedCount != 9 || resetOrder.TotalKopecks != 13178600 || resetOrder.Version != 4 {
		t.Fatalf("unexpected reset state: processed=%d total=%d version=%d", resetOrder.ProcessedCount, resetOrder.TotalKopecks, resetOrder.Version)
	}
}

func TestLiveTypstPDFAndETagCaching(t *testing.T) {
	h := newTestServer(t)

	// First request -> 200 OK, application/pdf, %PDF- header, ETag
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/api/orders/"+store.DemoAccessToken+"/invoice.pdf", nil))
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200 for live Typst PDF, got %d: %s", rec1.Code, rec1.Body.String())
	}
	if ct := rec1.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Fatalf("expected Content-Type application/pdf, got %q", ct)
	}
	if !bytes.HasPrefix(rec1.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("response body does not start with %%PDF-")
	}
	etag := rec1.Header().Get("ETag")
	if etag == "" {
		t.Fatalf("expected ETag header on PDF response")
	}

	// Repeat request with If-None-Match -> 304 Not Modified
	req2 := httptest.NewRequest(http.MethodGet, "/api/orders/"+store.DemoAccessToken+"/invoice.pdf", nil)
	req2.Header.Set("If-None-Match", etag)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusNotModified {
		t.Fatalf("expected 304 Not Modified with matching ETag, got %d", rec2.Code)
	}
}
