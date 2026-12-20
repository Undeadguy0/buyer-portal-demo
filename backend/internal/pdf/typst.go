package pdf

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Undeadguy0/buyer-portal-demo/backend/internal/models"
)

type Compiler struct {
	typstBin     string
	typstRoot    string
	templatePath string
	timeout      time.Duration

	mu    sync.RWMutex
	cache map[string][]byte
}

type typstItem struct {
	ID               int    `json:"id"`
	SupplierName     string `json:"supplierName"`
	SupplierSKU      string `json:"supplierSku"`
	Quantity         int    `json:"quantity"`
	Unit             string `json:"unit"`
	UnitPriceKopecks int64  `json:"unitPriceKopecks"`
	LineTotalKopecks int64  `json:"lineTotalKopecks"`
	ShippingETA      string `json:"shippingEta"`
}

type typstPayload struct {
	InvoiceNumber      string       `json:"invoiceNumber"`
	OrderNumber        string       `json:"orderNumber"`
	InvoiceSubtitle    string       `json:"invoiceSubtitle"`
	PaymentStatus      string       `json:"paymentStatus"`
	PaymentStatusLabel string       `json:"paymentStatusLabel"`
	TotalCount         int          `json:"totalCount"`
	TotalKopecks       int64        `json:"totalKopecks"`
	Payer              models.Payer `json:"payer"`
	Items              []typstItem  `json:"items"`
	SummaryNote        string       `json:"summaryNote"`
}

func NewCompiler(typstRoot, templateName string) *Compiler {
	bin, err := exec.LookPath("typst")
	if err != nil {
		bin = "typst"
	}
	return &Compiler{
		typstBin:     bin,
		typstRoot:    typstRoot,
		templatePath: filepath.Join(typstRoot, templateName),
		timeout:      5 * time.Second,
		cache:        make(map[string][]byte),
	}
}

func (c *Compiler) Available() bool {
	_, err := exec.LookPath(c.typstBin)
	return err == nil
}

func ETagForOrder(o *models.Order) string {
	return fmt.Sprintf("\"inv-%s-v%d\"", o.Number, o.Version)
}

func (c *Compiler) CompileInvoice(ctx context.Context, o *models.Order) ([]byte, string, error) {
	etag := ETagForOrder(o)
	cacheKey := fmt.Sprintf("%d:%d", o.ID, o.Version)

	c.mu.RLock()
	if cached, ok := c.cache[cacheKey]; ok {
		c.mu.RUnlock()
		return cached, etag, nil
	}
	c.mu.RUnlock()

	payload := buildTypstPayload(o)
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, "", fmt.Errorf("marshal typst payload: %w", err)
	}

	runCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	cmd := exec.CommandContext(
		runCtx,
		c.typstBin,
		"compile",
		"--root", c.typstRoot,
		"--input", "payload="+string(payloadJSON),
		c.templatePath,
		"-",
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, "", fmt.Errorf("typst compile failed: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	pdfBytes := stdout.Bytes()
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		return nil, "", fmt.Errorf("typst output does not start with %%PDF- header")
	}

	c.mu.Lock()
	prefix := fmt.Sprintf("%d:", o.ID)
	for k := range c.cache {
		if strings.HasPrefix(k, prefix) {
			delete(c.cache, k)
		}
	}
	c.cache[cacheKey] = pdfBytes
	c.mu.Unlock()

	return pdfBytes, etag, nil
}

func buildTypstPayload(o *models.Order) typstPayload {
	var matched []typstItem
	var pendingNames []string

	for _, it := range o.Items {
		if it.Status == "matched" && it.UnitPriceKopecks != nil && it.LineTotalKopecks != nil {
			supName := it.ClientName
			if it.SupplierName != nil && *it.SupplierName != "" {
				supName = *it.SupplierName
			}
			sku := "—"
			if it.SupplierSKU != nil && *it.SupplierSKU != "" {
				sku = *it.SupplierSKU
			}
			eta := "Уточняется"
			if it.ShippingETA != nil && *it.ShippingETA != "" {
				eta = *it.ShippingETA
				if o.PaymentStatus == "paid" {
					eta = strings.TrimSuffix(eta, " после оплаты")
				}
			}
			matched = append(matched, typstItem{
				ID:               it.ID,
				SupplierName:     supName,
				SupplierSKU:      sku,
				Quantity:         it.Quantity,
				Unit:             it.Unit,
				UnitPriceKopecks: *it.UnitPriceKopecks,
				LineTotalKopecks: *it.LineTotalKopecks,
				ShippingETA:      eta,
			})
		} else {
			pendingNames = append(pendingNames, fmt.Sprintf("№%d %s (%d %s)", it.ID, it.ClientName, it.Quantity, it.Unit))
		}
	}

	invoiceNum := fmt.Sprintf("DEMO-%s-v%d", o.Number, o.Version)
	if o.Invoice != nil && o.Invoice.Number != "" {
		invoiceNum = o.Invoice.Number
	}

	subtitle := fmt.Sprintf("Предложение (%d из %d позиций)", len(matched), o.TotalCount)
	if len(matched) < o.TotalCount {
		subtitle = fmt.Sprintf("Предварительный счёт (%d из %d позиций)", len(matched), o.TotalCount)
	} else if o.PaymentStatus == "paid" {
		subtitle = fmt.Sprintf("Оплаченный счёт (%d из %d позиций)", len(matched), o.TotalCount)
	}

	payLabel := "ОЖИДАЕТ ОПЛАТЫ"
	if o.PaymentStatus == "paid" {
		payLabel = "ОПЛАЧЕНО"
	}

	summaryNote := fmt.Sprintf("В счёт включены все %d подобранных позиций заявки.", len(matched))
	if len(pendingNames) > 0 {
		summaryNote = fmt.Sprintf(
			"В предварительный счёт включены %d из %d подобранных позиций. Ожидают подбора и не включены в сумму: %s.",
			len(matched), o.TotalCount, strings.Join(pendingNames, "; "),
		)
	} else if o.PaymentStatus == "paid" {
		summaryNote = fmt.Sprintf("Оплата по счёту подтверждена. Все %d позиций переданы на комплектацию и отгрузку.", len(matched))
	}

	return typstPayload{
		InvoiceNumber:      invoiceNum,
		OrderNumber:        o.Number,
		InvoiceSubtitle:    subtitle,
		PaymentStatus:      o.PaymentStatus,
		PaymentStatusLabel: payLabel,
		TotalCount:         o.TotalCount,
		TotalKopecks:       o.TotalKopecks,
		Payer:              o.Payer,
		Items:              matched,
		SummaryNote:        summaryNote,
	}
}
