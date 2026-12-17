package market

import (
	"errors"
	"fmt"
	"time"
)

// dateLayout is the YYYY-MM-DD format of query dates and of MarketData.Date.
const dateLayout = "2006-01-02"

// MarketDataQuery is a value object for market data query parameters.
// It has no identity and is immutable after creation. StartDate and EndDate are
// calendar days (encoded as UTC midnights; the instant itself means nothing): the
// providers map them to the market's clock, so the query carries no timezone.
type MarketDataQuery struct {
	Symbol    Symbol
	StartDate time.Time
	EndDate   time.Time
	Interval  Interval
}

// NewMarketDataQuery creates a validated query for the window of days calendar
// days ending at endDate ("" = today).
func NewMarketDataQuery(symbolStr, endDate, intervalStr string, days int) (MarketDataQuery, error) {
	symbol, err := NewSymbol(symbolStr)
	if err != nil {
		return MarketDataQuery{}, fmt.Errorf("invalid symbol: %w", err)
	}

	interval, err := NewInterval(intervalStr)
	if err != nil {
		return MarketDataQuery{}, fmt.Errorf("invalid interval: %w", err)
	}

	// Today is the UTC date, independent of the process timezone. UTC and Vietnam
	// (UTC+7) share the calendar date from 07:00 to 24:00 Vietnam time, which holds
	// every trading session (09:00-15:00); they differ only from 00:00 to 07:00,
	// while the market is closed and no new bar can exist.
	now := time.Now()
	today := now.UTC().Format(dateLayout)
	end, err := parseEndDate(endDate, today)
	if err != nil {
		return MarketDataQuery{}, fmt.Errorf("invalid date range: %w", err)
	}

	start := daysBefore(end, days)
	return MarketDataQuery{Symbol: symbol, StartDate: start, EndDate: end, Interval: interval}, nil
}

// ExtendBack returns a copy of the query that starts days calendar days earlier
// (end unchanged), e.g. to fetch the chart's warm-up in the same provider call.
func (q MarketDataQuery) ExtendBack(days int) MarketDataQuery {
	q.StartDate = daysBefore(q.StartDate, days)
	return q
}

// marketHistoryStart returns the earliest date any Vietnamese listing can have
// bars (HOSE's first trading session, 2000-07-28).
func marketHistoryStart() time.Time {
	return time.Date(2000, time.July, 28, 0, 0, 0, 0, time.UTC)
}

// IsEmpty reports whether the window holds no day: it ends before the market
// opened, so its start (never earlier than the market start) is after its end.
func (q MarketDataQuery) IsEmpty() bool {
	return q.StartDate.After(q.EndDate)
}

// parseEndDate parses endDate (YYYY-MM-DD; "" = today) and rejects a day after
// today. Both are calendar dates, compared as strings.
func parseEndDate(endDate, today string) (time.Time, error) {
	if endDate == "" {
		endDate = today
	}

	end, err := time.Parse(dateLayout, endDate)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid end_date format '%s': must be YYYY-MM-DD", endDate)
	}

	// time.Parse accepts only zero-padded YYYY-MM-DD, so the strings compare like dates.
	if endDate > today {
		return time.Time{}, errors.New("end_date cannot be in the future")
	}
	return end, nil
}

// daysBefore returns the date days calendar days before t, never earlier than
// marketHistoryStart: nothing trades earlier.
func daysBefore(t time.Time, days int) time.Time {
	start := t.AddDate(0, 0, -days)
	marketStart := marketHistoryStart()
	if start.Before(marketStart) {
		return marketStart
	}
	return start
}
