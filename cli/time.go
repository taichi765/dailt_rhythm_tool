package main

import (
	"errors"
	"fmt"
)

const (
	// time format used in CSV files.
	csvTimeFormat = "060102"
	// time format used in UI.
	prettyTimeFormat = "2006/01/02"
)

type TimeOnly struct {
	hour   uint8
	minute uint8
}

func NewTimeOnly(hour, minute uint8) (TimeOnly, error) {
	if hour > 23 {
		return TimeOnly{}, errors.New("hour is out of range")
	}
	if minute > 59 {
		return TimeOnly{}, errors.New("minute is out of range")
	}

	return TimeOnly{
		hour:   hour,
		minute: minute,
	}, nil
}

func (td *TimeOnly) Format() string {
	return fmt.Sprintf("%02d:%02d", td.hour, td.minute)
}
