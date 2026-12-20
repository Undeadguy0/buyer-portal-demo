package models

import "time"

type Payer struct {
	Name        string `json:"name"`
	INN         string `json:"inn"`
	KPP         string `json:"kpp"`
	Address     string `json:"address"`
	Email       string `json:"email"`
	IsFictional bool   `json:"isFictional"`
	Note        string `json:"note"`
}

type InvoiceMeta struct {
	Number        string `json:"number"`
	Filename      string `json:"filename"`
	URL           string `json:"url"`
	IsTraining    bool   `json:"isTraining"`
	IsPreliminary bool   `json:"isPreliminary"`
	Note          string `json:"note"`
}

type OrderItem struct {
	ID               int     `json:"id"`
	ClientName       string  `json:"clientName"`
	SupplierName     *string `json:"supplierName"`
	SupplierSKU      *string `json:"supplierSku"`
	Quantity         int     `json:"quantity"`
	Unit             string  `json:"unit"`
	UnitPriceKopecks *int64  `json:"unitPriceKopecks"`
	LineTotalKopecks *int64  `json:"lineTotalKopecks"`
	ShippingETA      *string `json:"shippingEta"`
	Status           string  `json:"status"`
}

type Order struct {
	ID               int64       `json:"-"`
	Number           string      `json:"number"`
	AccessToken      string      `json:"-"`
	ProcessingStatus string      `json:"processingStatus"`
	PaymentStatus    string      `json:"paymentStatus"`
	ProcessedCount   int         `json:"processedCount"`
	TotalCount       int         `json:"totalCount"`
	Currency         string      `json:"currency"`
	TotalKopecks     int64       `json:"totalKopecks"`
	Version          int         `json:"version"`
	UpdatedAt        time.Time   `json:"updatedAt"`
	Payer            Payer       `json:"payer"`
	Invoice          *InvoiceMeta `json:"invoice"`
	Items            []OrderItem `json:"items"`
	ProcessingNote   string      `json:"processingNote"`
}

type SeedOrder struct {
	Number         string      `json:"number"`
	PaymentStatus  string      `json:"paymentStatus"`
	Currency       string      `json:"currency"`
	Payer          Payer       `json:"payer"`
	Items          []OrderItem `json:"items"`
	ProcessingNote string      `json:"processingNote"`
}

type UpdateItemRequest struct {
	SupplierName     *string `json:"supplierName"`
	SupplierSKU      *string `json:"supplierSku"`
	UnitPriceKopecks *int64  `json:"unitPriceKopecks"`
	ShippingETA      *string `json:"shippingEta"`
	Status           string  `json:"status"`
}

type UpdatePaymentRequest struct {
	PaymentStatus string `json:"paymentStatus"`
}
