package models

import (
	"time"
)

// Property 房源模型
type Property struct {
	ID                int        `json:"id"`
	LandlordID        int        `json:"landlord_id"`
	BlockchainAddress string     `json:"blockchain_address"`
	Title             string     `json:"title"`
	Area              string     `json:"area"`
	Address           string     `json:"address"`
	Description       string     `json:"description"`
	HouseType         string     `json:"house_type"`
	AreaSize          float64    `json:"area_size"`
	Direction         string     `json:"direction"`
	Decoration        string     `json:"decoration"`
	Rent              float64    `json:"rent"`
	Deposit           float64    `json:"deposit"`
	AirConditioner    bool       `json:"air_conditioner"`
	Refrigerator      bool       `json:"refrigerator"`
	Washer            bool       `json:"washer"`
	TV                bool       `json:"tv"`
	Wifi              bool       `json:"wifi"`
	Parking           bool       `json:"parking"`
	Gas               bool       `json:"gas"`
	WaterHeater       bool       `json:"water_heater"`
	Images            string     `json:"images"`
	DataHash          string     `json:"data_hash"`
	TransactionHash   string     `json:"transaction_hash"`
	Status            string     `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DeletedAt         *time.Time `json:"deleted_at,omitempty"`
}
