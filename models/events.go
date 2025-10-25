package models

type PurchaseReplyType int8

const (
	ToursValidated PurchaseReplyType = iota
	ToursInvalid
	PaymentSucceeded
	PaymentFailed
	PurchaseCompleted
	PurchaseCancelled
)

type PurchaseReply struct {
	Type   PurchaseReplyType
	TourID string
	SagaID string
	UserID string
	Reason string
}

type CheckoutCommand struct {
	SagaID string          `json:"saga_id"`
	UserID string          `json:"user_id"`
	Total  float64         `json:"total"`
	Items  []CartItemEvent `json:"items"`
}

type CartItemEvent struct {
	TourID   string  `json:"tour_id"`
	TourName string  `json:"tour_name"`
	Price    float64 `json:"price"`
}
