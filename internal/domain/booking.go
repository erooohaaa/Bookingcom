package domain

import "time"

type BookingStatus string

const (
	BookingNew            BookingStatus = "NEW"
	BookingHeld           BookingStatus = "HELD"
	BookingPaymentPending BookingStatus = "PAYMENT_PENDING"
	BookingConfirmed      BookingStatus = "CONFIRMED"
	BookingCancelled      BookingStatus = "CANCELLED"
	BookingExpired        BookingStatus = "EXPIRED"
	BookingCompleted      BookingStatus = "COMPLETED"
	BookingRejected       BookingStatus = "REJECTED"
)

type Booking struct {
	ID         int
	UserID     int
	RoomID     int
	Quantity   int
	CheckIn    time.Time
	CheckOut   time.Time
	TotalPrice int64
	Status     BookingStatus
	CreatedAt  time.Time
}