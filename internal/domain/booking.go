package domain

import (
	"errors"
	"fmt"
	"time"
)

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

func (b Booking) Validate() error {
	if b.UserID <= 0 {
		return errors.New("invalid user ID")
	}

	if b.RoomID <= 0 {
		return errors.New("invalid room ID")
	}

	if b.Quantity <= 0 {
		return errors.New("invalid room quantity")
	}

	if b.CheckIn.IsZero() || b.CheckOut.IsZero() {
		return errors.New("booking dates are required")
	}

	if !b.CheckOut.After(b.CheckIn) {
		return errors.New("invalid booking dates")
	}

	if b.TotalPrice <= 0 {
		return errors.New("invalid total price")
	}

	return nil
}

func (b *Booking) ChangeStatus(next BookingStatus) error {
	var allowed bool

	switch b.Status {
	case BookingNew:
		allowed = next == BookingHeld ||
			next == BookingRejected

	case BookingHeld:
		allowed = next == BookingPaymentPending ||
			next == BookingExpired ||
			next == BookingCancelled

	case BookingPaymentPending:
		allowed = next == BookingHeld ||
			next == BookingConfirmed ||
			next == BookingExpired

	case BookingConfirmed:
		allowed = next == BookingCancelled ||
			next == BookingCompleted
	}

	if !allowed {
		return fmt.Errorf(
			"invalid status transition: %s -> %s",
			b.Status, next,
		)
	}

	b.Status = next

	return nil
}