package models

import (
	"time"
)

// RentalApplication 租赁申请模型
type RentalApplication struct {
	ID              int       `json:"id"`
	PropertyID      int       `json:"property_id"`
	TenantID        int       `json:"tenant_id"`
	LeaseTerm       int       `json:"lease_term"`
	MoveInDate      string    `json:"move_in_date"`
	Notes           string    `json:"notes"`
	Status          string    `json:"status"`
	DataHash        string    `json:"data_hash"`
	TransactionHash string    `json:"transaction_hash"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}