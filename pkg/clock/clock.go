package clock

import "time"

type Clock struct{}

func (Clock) Now() time.Time             { return time.Now().UTC() }
func (Clock) DateKey(t time.Time) string { return t.UTC().Format("2006-01-02") }
func (Clock) Year(t time.Time) int       { return t.UTC().Year() }
func (Clock) Month(t time.Time) int      { return int(t.UTC().Month()) }
