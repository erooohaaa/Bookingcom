package domain

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

type Role string

const (
	RoleGuest   Role = "guest"
	RolePartner Role = "partner"
	RoleAdmin   Role = "admin"
)

type User struct {
	ID           int
	Name         string
	Email        string
	PasswordHash string
	Role         Role
	CreatedAt    time.Time
}

func (u User) Validate() error {
	if strings.TrimSpace(u.Name) == "" {
		return errors.New("user name is required")
	}

	address, err := mail.ParseAddress(u.Email)
	if err != nil || address.Address != u.Email {
		return errors.New("invalid email")
	}

	if u.PasswordHash == "" {
		return errors.New("password hash is required")
	}

	switch u.Role {
	case RoleGuest, RolePartner, RoleAdmin:
	default:
		return errors.New("invalid user role")
	}

	return nil
}