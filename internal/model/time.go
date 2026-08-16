package model

import (
	"fmt"
	"time"
)

const SQLiteTimeLayout = "2006-01-02 15:04:05"

func FormatTime(t time.Time) string {
	return t.UTC().Format(SQLiteTimeLayout)
}

func ParseTime(value string) (time.Time, error) {
	t, err := time.Parse(SQLiteTimeLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse time %q: %w", value, err)
	}
	return t.UTC(), nil
}
