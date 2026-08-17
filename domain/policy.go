package domain

import "time"

type WarrantyPolicy struct {
	ProductID    ProductID
	ValidFor     time.Duration
	LaborCovered bool
	PartsCovered bool
}
type Purchase struct {
	ProductID   ProductID
	CustomerID  CustomerID
	PurchasedAt time.Time
}
