package domain
import (
	"errors"
	"strings"
)
type Room struct {
	ID       int
	HotelID     int
	Name     string
	Capacity  int
	PricePerNight int
	TotalRooms int
}
func (r Room) Validate() error {
	if r.ID <= 0{
		return errors.New("invalid")
	}
	if r.HotelID <= 0{
		return errors.New("invalid")
	}
	if r.Name == ""{
		return errors.New("invalid")
	}
	if r.Capacity <= 0{
		return errors.New("invalid")
	}
	if r.PricePerNight <= 0  {
		return errors.New("invalid")
	}
	if r.TotalRooms <= 0  {
		return errors.New("invalid")
	}
	return nil
}