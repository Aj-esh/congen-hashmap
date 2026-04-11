package models

import "time"

type Warehouse struct {
	ID			uint 		`gorm:"primarykey" json:"id"`
	Code 		string 		`json: "code"`
	Addr 		string 		`json: "addr"`
	Contact 	string 		`json: "contact"`
	IsActive 	bool 		`json: "is_active"`
	CreatedAt 	time.Time 	`json: "created_at"`
	UpdatedAt 	time.Time 	`json: "updated_at"`
}

type User struct {
	ID 			uint 		`gorm:"primarykey" json:"id"`
	Username 	string 		`gorm:"uniqueIndex" json: "username"`
	Pwdhash 	string 		`json: "-"`
	Role 		string 		`json: "role"`
	IsActive 	bool 		`json: "is_active"`
	CreatedAt	time.Time 	`json: "created_at"`
	UpdatedAt	time.Time 	`json: "updated_at"`
}

type Locations struct {
	ID 			uint 		`gorm:"primarykey" json:"id"`
	WarehouseID uint 		`json: "warehouse_id"`
	Warecode 	string 		`gorm:"uniqueIndex" json: "warecode"`
	Floor 		uint 		`json: "floor"`
	Quater 		uint 		`json: "quater"`
	Aisle 		uint 		`json: "aisle"`
	Shelf 		uint 		`json: "shelf"`
	Rack 		uint 		`json: "rack"`
	IsActive 	bool 		`json: "is_active"`
	CreatedAt 	time.Time 	`json: "created_at"`
	UpdatedAt 	time.Time 	`json: "updated_at"`
}

type Product struct {
	ID 				uint 		`gorm:"primarykey" json:"id"`
	SkuCode 		string 		`json: "sku_code"`
	Category		string 		`json: "category"`
	Shelflife 		uint 		`json: "shelflife"`
	MinThreshold 	uint 		`json: "min_threshold"`
	Hazardous 		bool 		`json: "hazardous"`
	IsActive 		bool 		`json: "is_active"`
	CreatedAt 		time.Time 	`json: "created_at"`
	UpdatedAt 		time.Time 	`json: "updated_at"`
}

type Inventory struct {
	ID 			uint 		`gorm:"primarykey" json:"id"`
	PID 		uint 		`gorm:"column:pid"  json: "pid"`
	LocID 		uint 		`gorm:"column:locid" json: "lid"`
	BatchNo 	string 		`gorm:"column:batchn" json: "batch_no"`
	Quantity 	uint 		`gorm:"column:quantity" json: "quantity"`
	MfgDate 	time.Time 	`gorm:"column:mfg_date" json: "manufacture_date"`
	ExpiryDate 	time.Time 	`gorm:"column:expiry" json: "expiry_date"`
	CreatedAt 	time.Time 	`gorm:"column:created_at"  json: "created_at"`
	UpdatedAt 	time.Time 	`gorm:"column:updated_at" json: "updated_at"`
}

type Transaction struct {
	ID 			uint 		`gorm:"primarykey" json:"id"`
	Ttype 		string 		`json: "transaction_type"`
	PID 		uint 		`gorm:"column:pid"  json: "pid"`
	LocID 		uint 		`gorm:"column:locid" json: "lid"`
	BatchNo 	string 		`gorm:"column:batchn" json: "batch_no"`
	Qchange 	uint 		`gorm:"column:qchange" json: "quantity_change"`
	ReferenceID string 		`gorm:"column:reference_id" json: "reference_id"`
	UserID 		uint 		`gorm:"column:user_id" json: "user_id"`
	CreatedAt 	time.Time 	`gorm:"column:created_at"  json: "created_at"`
	UpdatedAt 	time.Time 	`gorm:"column:updated_at" json: "updated_at"`
}