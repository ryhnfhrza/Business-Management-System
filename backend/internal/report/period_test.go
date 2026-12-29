package report

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolvePeriod_TimezoneAndNamedPeriods(t *testing.T) {
	// 2026-12-15 20:00:00 UTC == 2026-12-16 03:00:00 Asia/Jakarta (UTC+7)
	nowUTC := time.Date(2026, 12, 15, 20, 0, 0, 0, time.UTC)

	drToday, err := ResolvePeriod("today", "", "", "Asia/Jakarta", nowUTC)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-16", drToday.StartDate.Format("2006-01-02"))
	assert.Equal(t, "2026-12-16", drToday.EndDate.Format("2006-01-02"))
	// 2026-12-16 00:00:00 +07:00 == 2026-12-15 17:00:00 UTC
	assert.Equal(t, time.Date(2026, 12, 15, 17, 0, 0, 0, time.UTC), drToday.StartUTC)

	drYesterday, err := ResolvePeriod("yesterday", "", "", "Asia/Jakarta", nowUTC)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-15", drYesterday.StartDate.Format("2006-01-02"))
	assert.Equal(t, "2026-12-15", drYesterday.EndDate.Format("2006-01-02"))

	drLast7, err := ResolvePeriod("last_7_days", "", "", "Asia/Jakarta", nowUTC)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-10", drLast7.StartDate.Format("2006-01-02"))
	assert.Equal(t, "2026-12-16", drLast7.EndDate.Format("2006-01-02"))

	drThisMonth, err := ResolvePeriod("this_month", "", "", "Asia/Jakarta", nowUTC)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-01", drThisMonth.StartDate.Format("2006-01-02"))
	assert.Equal(t, "2026-12-16", drThisMonth.EndDate.Format("2006-01-02"))

	drLastMonth, err := ResolvePeriod("last_month", "", "", "Asia/Jakarta", nowUTC)
	require.NoError(t, err)
	assert.Equal(t, "2026-11-01", drLastMonth.StartDate.Format("2006-01-02"))
	assert.Equal(t, "2026-11-30", drLastMonth.EndDate.Format("2006-01-02"))

	drThisYear, err := ResolvePeriod("this_year", "", "", "Asia/Jakarta", nowUTC)
	require.NoError(t, err)
	assert.Equal(t, "2026-01-01", drThisYear.StartDate.Format("2006-01-02"))
	assert.Equal(t, "2026-12-16", drThisYear.EndDate.Format("2006-01-02"))
}

func TestResolvePeriod_CustomAndErrors(t *testing.T) {
	nowUTC := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

	drCustom, err := ResolvePeriod("custom", "2026-12-01", "2026-12-10", "Asia/Jakarta", nowUTC)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-01", drCustom.StartDate.Format("2006-01-02"))
	assert.Equal(t, "2026-12-10", drCustom.EndDate.Format("2006-01-02"))
	assert.Equal(t, "2026-11-21", drCustom.PrevStartDate.Format("2006-01-02"))
	assert.Equal(t, "2026-11-30", drCustom.PrevEndDate.Format("2006-01-02"))

	_, err = ResolvePeriod("custom", "2026-12-10", "2026-12-01", "Asia/Jakarta", nowUTC)
	assert.Error(t, err)

	_, err = ResolvePeriod("invalid_period", "", "", "Asia/Jakarta", nowUTC)
	assert.Error(t, err)
}

func TestComputePercentageChange(t *testing.T) {
	assert.Equal(t, 0.0, ComputePercentageChange(0, 0))
	assert.Equal(t, 0.0, ComputePercentageChange(50000, 0))
	assert.Equal(t, 0.0, ComputePercentageChange(-50000, 0))
	assert.Equal(t, 50.0, ComputePercentageChange(150000, 100000))
	assert.Equal(t, -25.0, ComputePercentageChange(75000, 100000))
}

func TestSanitizeCSVCell(t *testing.T) {
	assert.Equal(t, "'=SUM(A1)", SanitizeCSVCell("=SUM(A1)"))
	assert.Equal(t, "'+1+2", SanitizeCSVCell("+1+2"))
	assert.Equal(t, "'-100", SanitizeCSVCell("-100"))
	assert.Equal(t, "'@cmd", SanitizeCSVCell("@cmd"))
	assert.Equal(t, "'\tcmd", SanitizeCSVCell("\tcmd"))
	assert.Equal(t, "'\rcmd", SanitizeCSVCell("\rcmd"))
	assert.Equal(t, "Kopi Susu", SanitizeCSVCell("Kopi Susu"))
	assert.Equal(t, "125000", SanitizeCSVCell("125000"))
	assert.Equal(t, "", SanitizeCSVCell(""))
}

func TestResolvePeriod_Today_UTCCrossMidnight_AsiaJakarta(t *testing.T) {
	// 2026-12-29 17:17:00 UTC == 2026-12-30 00:17:00 Asia/Jakarta (UTC+7)
	nowUTC := time.Date(2026, 12, 29, 17, 17, 0, 0, time.UTC)

	dr, err := ResolvePeriod("today", "", "", "Asia/Jakarta", nowUTC)
	require.NoError(t, err)
	assert.Equal(t, "2026-12-30", dr.StartDate.Format("2006-01-02"))
	assert.Equal(t, "2026-12-30", dr.EndDate.Format("2006-01-02"))
	assert.Equal(t, time.Date(2026, 12, 29, 17, 0, 0, 0, time.UTC), dr.StartUTC)
	assert.Equal(t, time.Date(2026, 12, 30, 16, 59, 59, int(999*time.Millisecond), time.UTC), dr.EndUTC)
}
