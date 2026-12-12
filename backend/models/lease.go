package models

import (
	"time"
)

// Lease 租赁合约模型
type Lease struct {
	ID              int       `json:"id"`
	ApplicationID   int       `json:"application_id"`
	PropertyID      int       `json:"property_id"`
	TenantID        int       `json:"tenant_id"`
	RentAmount      float64   `json:"rent_amount"`
	DepositAmount   float64   `json:"deposit_amount"`
	LeaseTerm       int       `json:"lease_term"`
	StartDate       string    `json:"start_date"`
	EndDate         string    `json:"end_date"`
	Status          string    `json:"status"`
	TransactionHash string    `json:"transaction_hash"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
