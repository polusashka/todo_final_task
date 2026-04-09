package api

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const dateLayout = "20060102"

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	parseError := errors.New("Ошибка преобразования")
	maxDaysError := errors.New("Превышен лимит для правила типа d")
	paramError := errors.New("Некорректные параметры для указанного правила")
	data := strings.Split(repeat, " ")
	repeatType := data[0]
	date, err := time.Parse(dateLayout, dstart)
	if err != nil {
		return "", parseError
	}
	switch repeatType {
	case "d":
		if len(data) != 2 {
			return "", paramError
		}
		interval, err := strconv.Atoi(data[1])
		if err != nil {
			return "", parseError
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
		return "", maxDaysError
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
			return "", paramError
		}
		return "", nil
	case "m":
		if len(data) != 2 {
			return "", paramError
		}
		return "", nil
	case "":
		return "", nil
	default:
		return "", paramError
	}
}
