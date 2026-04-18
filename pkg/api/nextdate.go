package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func afterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()

	t1 := time.Date(y1, m1, d1, 0, 0, 0, 0, time.Local)
	t2 := time.Date(y2, m2, d2, 0, 0, 0, 0, time.Local)

	return t1.After(t2)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("empty repeat")
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}

	rules := strings.Split(repeat, " ")
	if len(rules) == 0 {
		return "", errors.New("invalid repeat format")
	}

	switch rules[0] {
	case "d":
		if len(rules) != 2 {
			return "", errors.New("invalid repeat format")
		}

		interval, err := strconv.Atoi(rules[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", errors.New("invalid repeat format")
		}

		date = date.AddDate(0, 0, interval)
		for !afterNow(date, now) {
			date = date.AddDate(0, 0, interval)
		}
		return date.Format(dateFormat), nil

	case "y":
		if len(rules) != 1 {
			return "", errors.New("invalid repeat format")
		}

		date = date.AddDate(1, 0, 0)
		for !afterNow(date, now) {
			date = date.AddDate(1, 0, 0)
		}
		return date.Format(dateFormat), nil

	case "w":
		if len(rules) != 2 {
			return "", errors.New("invalid repeat format")
		}

		var week [8]bool
		items := strings.Split(rules[1], ",")
		for _, s := range items {
			v, err := strconv.Atoi(s)
			if err != nil || v < 1 || v > 7 {
				return "", errors.New("invalid repeat format")
			}
			week[v] = true
		}

		date = date.AddDate(0, 0, 1)
		for {
			wd := int(date.Weekday())
			if wd == 0 {
				wd = 7
			}
			if afterNow(date, now) && week[wd] {
				return date.Format(dateFormat), nil
			}
			date = date.AddDate(0, 0, 1)
		}

	case "m":
		if len(rules) < 2 || len(rules) > 3 {
			return "", errors.New("invalid repeat format")
		}

		var day [32]bool
		var month [13]bool

		for i := 1; i <= 12; i++ {
			month[i] = true
		}

		dayItems := strings.Split(rules[1], ",")
		hasMinus1 := false
		hasMinus2 := false

		for _, s := range dayItems {
			v, err := strconv.Atoi(s)
			if err != nil {
				return "", errors.New("invalid repeat format")
			}
			if v >= 1 && v <= 31 {
				day[v] = true
			} else if v == -1 {
				hasMinus1 = true
			} else if v == -2 {
				hasMinus2 = true
			} else {
				return "", errors.New("invalid repeat format")
			}
		}

		if len(rules) == 3 {
			for i := 1; i <= 12; i++ {
				month[i] = false
			}

			monthItems := strings.Split(rules[2], ",")
			for _, s := range monthItems {
				v, err := strconv.Atoi(s)
				if err != nil || v < 1 || v > 12 {
					return "", errors.New("invalid repeat format")
				}
				month[v] = true
			}
		}

		date = date.AddDate(0, 0, 1)
		for {
			if afterNow(date, now) {
				d := date.Day()
				m := int(date.Month())

				if month[m] {
					lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()

					if day[d] ||
						(hasMinus1 && d == lastDay) ||
						(hasMinus2 && d == lastDay-1) {
						return date.Format(dateFormat), nil
					}
				}
			}
			date = date.AddDate(0, 0, 1)
		}

	default:
		return "", errors.New("unsupported repeat format")
	}
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var (
		now time.Time
		err error
	)

	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(next))
}
