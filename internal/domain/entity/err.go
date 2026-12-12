package entity

import "errors"

var (
	ErrBidLow                 = errors.New("bid amount is too low")
	ErrUnsupportedAuctionType = errors.New("unsupported auction type")
	ErrInvalidAuctionSettings = errors.New("invalid auction settings")

	ErrMinStepSmall = errors.New("min step must be greater than zero")

	ErrAuctionNotFound = errors.New("auction not found")
	ErrAccountNotFound = errors.New("account not found")

	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrUnauthenticated = errors.New("unauthenticated")

	ErrEmailEmpty = errors.New("email string empty")
	ErrEmailStringLow = errors.New("email string low")

	ErrPasswordStringLow = errors.New("password string low")
)
