package api

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const dateLayout = "20060102"

var (
	ErrParse   = errors.New("parse error")
	ErrMaxDays = errors.New("limit exceeded for 'd' rule type")
	ErrParam   = errors.New("invalid parameters for the specified rule")
)

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	data := strings.Split(repeat, " ")
	repeatType := data[0]
	date, err := time.Parse(dateLayout, dstart)
	if err != nil {
		return "", ErrParse
	}
	switch repeatType {
	case "d":
		if len(data) != 2 {
			return "", ErrParam
		}
		interval, err := strconv.Atoi(data[1])
		if err != nil {
			return "", ErrParse
		}
		if interval <= 400 {
			for {
				date = date.AddDate(0, 0, interval)
				if afterNow(date, now) {
					break
				}
			}
			return date.Format(dateLayout), nil
		}
		return "", ErrMaxDays
	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateLayout), nil
	case "w":
		if len(data) != 2 {
			return "", ErrParam
		}
		return "", nil
	case "m":
		if len(data) != 2 {
			return "", ErrParam
		}
		return "", nil
	case "":
		return "", nil
	default:
		return "", ErrParam
	}
}
