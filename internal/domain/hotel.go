package domain
import (
	"errors"
	"strings"
)
type Hotel struct {
	ID       int
	Name     string
	City     string
	Address  string
	Stars    int
	IsActive bool
}
func (h Hotel) Validate() error {
	if h.ID <= 0{
		return errors.New("invalid")
	}
	if h.Name == ""{
		return errors.New("invalid")
	}
	if h.City == ""{
		return errors.New("invalid")
	}
	if h.Address == ""{
		return errors.New("invalid")
	}
	if h.Stars <= 0 || h.Stars > 5 {
		return errors.New("invalid")
	}
	return nil
}