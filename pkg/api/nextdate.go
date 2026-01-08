package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	if repeat == "" {
		return "", errors.New("Пустое правило повторения")
	}

	startDate, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", errors.New("Некорректная дата начала")
	}

	parts := strings.Split(repeat, " ")
	if len(parts) < 1 {
		return "", errors.New("Неверный формат правила repeat")
	}

	ruleType := parts[0]

	switch ruleType {
	case "d":
		return dRule(now, startDate, parts)
	case "y":
		return yRule(now, startDate)
	default:
		return "", errors.New("Неверный формат правила repeat")
	}
}

func dRule(now, startDate time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("Неправильный формат для правила d")
	}

	days, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", errors.New("Некорректное количество дней")
	}

	if days < 1 || days > 400 {
		return "", errors.New("Количество дней должно быть от 1 до 400")
	}

	date := startDate

	for {
		date = date.AddDate(0, 0, days)
		if afterNow(date, now) {
			break
		}
	}

	return date.Format(DateFormat), nil
}

func yRule(now, startDate time.Time) (string, error) {
	date := startDate

	for {
		date = date.AddDate(1, 0, 0)
		if afterNow(date, now) {
			break
		}
	}

	return date.Format(DateFormat), nil
}

func afterNow(date, now time.Time) bool {
	return date.Format(DateFormat) > now.Format(DateFormat)
}

func NextDateHandler(w http.ResponseWriter, r *http.Request) {

	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeatStr := r.FormValue("repeat")

	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, "Некорректный формат параметра now", http.StatusBadRequest)
			return
		}
	}

	if dateStr == "" {
		http.Error(w, "Отсутствует параметр date", http.StatusBadRequest)
		return
	}

	if repeatStr == "" {
		http.Error(w, "Отсутствует параметр repeat", http.StatusBadRequest)
		return
	}

	date, err := NextDate(now, dateStr, repeatStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(date))
}
