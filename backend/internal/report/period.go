package report

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// DateRange represents a resolved business-timezone period and its UTC boundaries.
type DateRange struct {
	Period        string
	StartDate     time.Time // YYYY-MM-DD 00:00:00 in business timezone (for DATE columns)
	EndDate       time.Time // YYYY-MM-DD 00:00:00 in business timezone (for DATE columns)
	StartUTC      time.Time // Start of StartDate in UTC (for DATETIME(3) columns)
	EndUTC        time.Time // End of EndDate (23:59:59.999) in UTC
	PrevStartDate time.Time
	PrevEndDate   time.Time
	PrevStartUTC  time.Time
	PrevEndUTC    time.Time
}

// ResolvePeriod resolves a named period or custom YYYY-MM-DD range in the business's timezone.
func ResolvePeriod(period, startStr, endStr, timezone string, nowUTC time.Time) (DateRange, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	localNow := nowUTC.In(loc)
	today := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, loc)

	p := strings.ToLower(strings.TrimSpace(period))
	if p == "" {
		if startStr != "" || endStr != "" {
			p = "custom"
		} else {
			p = "this_month"
		}
	}

	var startLocal, endLocal time.Time

	switch p {
	case "today":
		startLocal = today
		endLocal = today
	case "yesterday":
		startLocal = today.AddDate(0, 0, -1)
		endLocal = startLocal
	case "last_7_days":
		startLocal = today.AddDate(0, 0, -6)
		endLocal = today
	case "last_30_days":
		startLocal = today.AddDate(0, 0, -29)
		endLocal = today
	case "this_month":
		startLocal = time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
		endLocal = today
	case "last_month":
		firstThis := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
		startLocal = firstThis.AddDate(0, -1, 0)
		endLocal = firstThis.AddDate(0, 0, -1)
	case "this_year":
		startLocal = time.Date(today.Year(), 1, 1, 0, 0, 0, 0, loc)
		endLocal = today
	case "custom":
		if strings.TrimSpace(startStr) == "" || strings.TrimSpace(endStr) == "" {
			return DateRange{}, fmt.Errorf("start_date and end_date are required for custom period")
		}
		s, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(startStr), loc)
		if err != nil {
			return DateRange{}, fmt.Errorf("invalid start_date (use YYYY-MM-DD)")
		}
		e, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(endStr), loc)
		if err != nil {
			return DateRange{}, fmt.Errorf("invalid end_date (use YYYY-MM-DD)")
		}
		if e.Before(s) {
			return DateRange{}, fmt.Errorf("end_date cannot be before start_date")
		}
		startLocal = s
		endLocal = e
	default:
		return DateRange{}, fmt.Errorf("unsupported period: %s", p)
	}

	days := int(endLocal.Sub(startLocal).Hours()/24) + 1
	prevEndLocal := startLocal.AddDate(0, 0, -1)
	prevStartLocal := prevEndLocal.AddDate(0, 0, -(days - 1))

	endMoment := func(d time.Time) time.Time {
		return d.Add(24*time.Hour - time.Millisecond).UTC()
	}

	return DateRange{
		Period:        p,
		StartDate:     time.Date(startLocal.Year(), startLocal.Month(), startLocal.Day(), 0, 0, 0, 0, time.UTC),
		EndDate:       time.Date(endLocal.Year(), endLocal.Month(), endLocal.Day(), 0, 0, 0, 0, time.UTC),
		StartUTC:      startLocal.UTC(),
		EndUTC:        endMoment(endLocal),
		PrevStartDate: time.Date(prevStartLocal.Year(), prevStartLocal.Month(), prevStartLocal.Day(), 0, 0, 0, 0, time.UTC),
		PrevEndDate:   time.Date(prevEndLocal.Year(), prevEndLocal.Month(), prevEndLocal.Day(), 0, 0, 0, 0, time.UTC),
		PrevStartUTC:  prevStartLocal.UTC(),
		PrevEndUTC:    endMoment(prevEndLocal),
	}, nil
}

// ComputePercentageChange calculates ((current - previous) / abs(previous)) * 100 safely (0 when previous == 0).
func ComputePercentageChange(current, previous int64) float64 {
	if previous == 0 {
		return 0
	}
	diff := decimal.NewFromInt(current - previous)
	prevAbs := decimal.NewFromInt(previous).Abs()
	pct, _ := diff.Div(prevAbs).Mul(decimal.NewFromInt(100)).Round(2).Float64()
	return pct
}
