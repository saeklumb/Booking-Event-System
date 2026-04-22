package repository

import "errors"

var ErrAlreadyBooked = errors.New("already booked")
var ErrNotFound = errors.New("not found")
