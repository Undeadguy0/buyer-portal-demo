package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/models"
	_ "modernc.org/sqlite"
)

const DemoAccessToken = "demo-853933-token"

var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
)

type Store struct {
	db *sql.DB
}

func Open(dbPath string) (*Store, error) {
	if dbPath != ":memory:" {
		dir := filepath.Dir(dbPath)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create db dir: %w", err)
			}
		}
	}

	dsn := dbPath
	if dbPath != ":memory:" {
		dsn = fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)", dbPath)
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if dbPath == ":memory:" {
		// Keep a single connection for in-memory SQLite so schema persists across queries.
		db.SetMaxOpenConns(1)
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS orders (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	number TEXT NOT NULL UNIQUE,
	access_token TEXT NOT NULL UNIQUE,
	processing_status TEXT NOT NULL,
	payment_status TEXT NOT NULL,
	payer_json TEXT NOT NULL,
	currency TEXT NOT NULL,
	processing_note TEXT NOT NULL,
	version INTEGER NOT NULL DEFAULT 1,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS order_items (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	order_id INTEGER NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
	line_no INTEGER NOT NULL,
	client_name TEXT NOT NULL,
	supplier_name TEXT,
	supplier_sku TEXT,
	quantity INTEGER NOT NULL,
	unit TEXT NOT NULL,
	unit_price_kopecks INTEGER,
	line_total_kopecks INTEGER,
	shipping_eta TEXT,
	status TEXT NOT NULL,
	UNIQUE(order_id, line_no)
);

CREATE INDEX IF NOT EXISTS idx_orders_access_token ON orders(access_token);
CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id, line_no);
`
	_, err := s.db.Exec(schema)
	if err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}
	return nil
}

func LoadSeedFile(path string) (*models.SeedOrder, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read seed file %s: %w", path, err)
	}
	var seed models.SeedOrder
	if err := json.Unmarshal(raw, &seed); err != nil {
		return nil, fmt.Errorf("parse seed json: %w", err)
	}
	return &seed, nil
}

func (s *Store) SeedIfEmpty(ctx context.Context, seed *models.SeedOrder) error {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM orders`).Scan(&count); err != nil {
		return fmt.Errorf("count orders: %w", err)
	}
	if count > 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	payerBytes, err := json.Marshal(seed.Payer)
	if err != nil {
		return err
	}

	matched := 0
	for _, it := range seed.Items {
		if it.Status == "matched" {
			matched++
		}
	}
	procStatus := deriveProcessingStatus(matched, len(seed.Items), seed.PaymentStatus)
	now := time.Now().UTC().Format(time.RFC3339)

	res, err := tx.ExecContext(ctx, `
		INSERT INTO orders (number, access_token, processing_status, payment_status, payer_json, currency, processing_note, version, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?)
	`, seed.Number, DemoAccessToken, procStatus, seed.PaymentStatus, string(payerBytes), seed.Currency, seed.ProcessingNote, now)
	if err != nil {
		return fmt.Errorf("insert seed order: %w", err)
	}
	orderID, err := res.LastInsertId()
	if err != nil {
		return err
	}

	for _, item := range seed.Items {
		var lineTotal *int64
		if item.Status == "matched" && item.UnitPriceKopecks != nil {
			v := int64(item.Quantity) * (*item.UnitPriceKopecks)
			lineTotal = &v
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO order_items (
				order_id, line_no, client_name, supplier_name, supplier_sku,
				quantity, unit, unit_price_kopecks, line_total_kopecks, shipping_eta, status
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, orderID, item.ID, item.ClientName, item.SupplierName, item.SupplierSKU,
			item.Quantity, item.Unit, item.UnitPriceKopecks, lineTotal, item.ShippingETA, item.Status)
		if err != nil {
			return fmt.Errorf("insert seed item %d: %w", item.ID, err)
		}
	}

	return tx.Commit()
}

func (s *Store) GetOrderByToken(ctx context.Context, token string) (*models.Order, error) {
	return s.getOrderByColumn(ctx, "access_token", token)
}

func (s *Store) GetOrderByNumber(ctx context.Context, number string) (*models.Order, error) {
	return s.getOrderByColumn(ctx, "number", number)
}

func (s *Store) getOrderByColumn(ctx context.Context, col, value string) (*models.Order, error) {
	query := fmt.Sprintf(`
		SELECT id, number, access_token, processing_status, payment_status,
		       payer_json, currency, processing_note, version, updated_at
		FROM orders WHERE %s = ?
	`, col)

	var (
		o         models.Order
		payerJSON string
		updatedAt string
	)
	err := s.db.QueryRowContext(ctx, query, value).Scan(
		&o.ID, &o.Number, &o.AccessToken, &o.ProcessingStatus, &o.PaymentStatus,
		&payerJSON, &o.Currency, &o.ProcessingNote, &o.Version, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query order: %w", err)
	}
	if err := json.Unmarshal([]byte(payerJSON), &o.Payer); err != nil {
		return nil, fmt.Errorf("unmarshal payer: %w", err)
	}
	if t, err := time.Parse(time.RFC3339, updatedAt); err == nil {
		o.UpdatedAt = t
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT line_no, client_name, supplier_name, supplier_sku,
		       quantity, unit, unit_price_kopecks, line_total_kopecks, shipping_eta, status
		FROM order_items
		WHERE order_id = ?
		ORDER BY line_no ASC
	`, o.ID)
	if err != nil {
		return nil, fmt.Errorf("query items: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var (
		items          []models.OrderItem
		processedCount int
		totalKopecks   int64
	)

	for rows.Next() {
		var (
			it           models.OrderItem
			supplierName sql.NullString
			supplierSKU  sql.NullString
			unitPrice    sql.NullInt64
			lineTotal    sql.NullInt64
			shippingETA  sql.NullString
		)
		if err := rows.Scan(
			&it.ID, &it.ClientName, &supplierName, &supplierSKU,
			&it.Quantity, &it.Unit, &unitPrice, &lineTotal, &shippingETA, &it.Status,
		); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		if supplierName.Valid {
			v := supplierName.String
			it.SupplierName = &v
		}
		if supplierSKU.Valid {
			v := supplierSKU.String
			it.SupplierSKU = &v
		}
		if unitPrice.Valid {
			v := unitPrice.Int64
			it.UnitPriceKopecks = &v
		}
		if lineTotal.Valid {
			v := lineTotal.Int64
			it.LineTotalKopecks = &v
		}
		if shippingETA.Valid {
			v := shippingETA.String
			it.ShippingETA = &v
		}

		// Server-authoritative summation strictly in integer kopecks.
		if it.Status == "matched" && it.UnitPriceKopecks != nil {
			processedCount++
			computed := int64(it.Quantity) * (*it.UnitPriceKopecks)
			it.LineTotalKopecks = &computed
			totalKopecks += computed
		} else {
			it.LineTotalKopecks = nil
		}

		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	o.Items = items
	o.ProcessedCount = processedCount
	o.TotalCount = len(items)
	o.TotalKopecks = totalKopecks

	if processedCount > 0 {
		isPreliminary := processedCount < len(items)
		note := "Учебный счёт, сгенерированный сервером через Typst. Не для реальных платежей."
		if isPreliminary {
			note = fmt.Sprintf("Предварительный учебный счёт на %d из %d подобранных позиций (Typst). Не для реальных платежей.", processedCount, len(items))
		}
		o.Invoice = &models.InvoiceMeta{
			Number:        fmt.Sprintf("DEMO-%s-v%d", o.Number, o.Version),
			Filename:      fmt.Sprintf("invoice-DEMO-%s-v%d.pdf", o.Number, o.Version),
			URL:           fmt.Sprintf("/api/orders/%s/invoice.pdf", o.AccessToken),
			IsTraining:    true,
			IsPreliminary: isPreliminary,
			Note:          note,
		}
	}

	return &o, nil
}

func (s *Store) UpdateItem(ctx context.Context, orderNumber string, lineNo int, req models.UpdateItemRequest) (*models.Order, error) {
	if req.Status != "matched" && req.Status != "pending" {
		return nil, fmt.Errorf("%w: status must be 'matched' or 'pending'", ErrInvalidInput)
	}
	if req.Status == "matched" {
		if req.SupplierName == nil || *req.SupplierName == "" {
			return nil, fmt.Errorf("%w: supplierName is required when status is 'matched'", ErrInvalidInput)
		}
		if req.UnitPriceKopecks == nil || *req.UnitPriceKopecks <= 0 {
			return nil, fmt.Errorf("%w: positive unitPriceKopecks is required when status is 'matched'", ErrInvalidInput)
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		orderID       int64
		paymentStatus string
	)
	err = tx.QueryRowContext(ctx, `SELECT id, payment_status FROM orders WHERE number = ?`, orderNumber).
		Scan(&orderID, &paymentStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	var qty int
	err = tx.QueryRowContext(ctx, `SELECT quantity FROM order_items WHERE order_id = ? AND line_no = ?`, orderID, lineNo).Scan(&qty)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if req.Status == "matched" {
		lineTotal := int64(qty) * (*req.UnitPriceKopecks)
		_, err = tx.ExecContext(ctx, `
			UPDATE order_items
			SET supplier_name = ?, supplier_sku = ?, unit_price_kopecks = ?, line_total_kopecks = ?, shipping_eta = ?, status = 'matched'
			WHERE order_id = ? AND line_no = ?
		`, req.SupplierName, req.SupplierSKU, req.UnitPriceKopecks, lineTotal, req.ShippingETA, orderID, lineNo)
	} else {
		_, err = tx.ExecContext(ctx, `
			UPDATE order_items
			SET supplier_name = NULL, supplier_sku = NULL, unit_price_kopecks = NULL, line_total_kopecks = NULL, shipping_eta = NULL, status = 'pending'
			WHERE order_id = ? AND line_no = ?
		`, orderID, lineNo)
	}
	if err != nil {
		return nil, err
	}

	if err := recomputeOrderStateTx(ctx, tx, orderID, paymentStatus); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return s.GetOrderByNumber(ctx, orderNumber)
}

func (s *Store) UpdatePayment(ctx context.Context, orderNumber, paymentStatus string) (*models.Order, error) {
	if paymentStatus != "unpaid" && paymentStatus != "paid" {
		return nil, fmt.Errorf("%w: paymentStatus must be 'unpaid' or 'paid'", ErrInvalidInput)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var orderID int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM orders WHERE number = ?`, orderNumber).Scan(&orderID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if err := recomputeOrderStateTx(ctx, tx, orderID, paymentStatus); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return s.GetOrderByNumber(ctx, orderNumber)
}

func (s *Store) ResetOrder(ctx context.Context, orderNumber string, seed *models.SeedOrder) (*models.Order, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var orderID int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM orders WHERE number = ?`, orderNumber).Scan(&orderID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM order_items WHERE order_id = ?`, orderID); err != nil {
		return nil, err
	}

	for _, item := range seed.Items {
		var lineTotal *int64
		if item.Status == "matched" && item.UnitPriceKopecks != nil {
			v := int64(item.Quantity) * (*item.UnitPriceKopecks)
			lineTotal = &v
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO order_items (
				order_id, line_no, client_name, supplier_name, supplier_sku,
				quantity, unit, unit_price_kopecks, line_total_kopecks, shipping_eta, status
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, orderID, item.ID, item.ClientName, item.SupplierName, item.SupplierSKU,
			item.Quantity, item.Unit, item.UnitPriceKopecks, lineTotal, item.ShippingETA, item.Status)
		if err != nil {
			return nil, err
		}
	}

	if err := recomputeOrderStateTx(ctx, tx, orderID, seed.PaymentStatus); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return s.GetOrderByNumber(ctx, orderNumber)
}

func recomputeOrderStateTx(ctx context.Context, tx *sql.Tx, orderID int64, paymentStatus string) error {
	var totalCount, matchedCount int
	err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(CASE WHEN status = 'matched' THEN 1 ELSE 0 END), 0)
		FROM order_items WHERE order_id = ?
	`, orderID).Scan(&totalCount, &matchedCount)
	if err != nil {
		return err
	}

	procStatus := deriveProcessingStatus(matchedCount, totalCount, paymentStatus)
	now := time.Now().UTC().Format(time.RFC3339)

	_, err = tx.ExecContext(ctx, `
		UPDATE orders
		SET processing_status = ?, payment_status = ?, version = version + 1, updated_at = ?
		WHERE id = ?
	`, procStatus, paymentStatus, now, orderID)
	return err
}

func deriveProcessingStatus(matchedCount, totalCount int, paymentStatus string) string {
	if matchedCount == 0 {
		return "received"
	}
	if matchedCount < totalCount {
		return "sourcing"
	}
	if paymentStatus == "paid" {
		return "fulfillment"
	}
	return "offer_ready"
}
