// Package timeperiod provides TimePeriod comparing different time periods.
// Same concept as https://docs.oracle.com/javase/8/docs/api/java/time/Period.html.
package timeperiod

import (
	"errors"
	"time"
)

// ErrEndTimeBeforeStartTime is returned when the end time is before the start time.
var ErrEndTimeBeforeStartTime = errors.New("end time before start time")

var (
	_ TimePeriod = new(startTimeEndTimePeriod)

	// Infinite time period constant.
	//nolint:gochecknoglobals // global to improve readability.
	Infinite TimePeriod = startTimeEndTimePeriod{}
)

type (
	// TimePeriod represents a half-open interval [start, end).
	// A nil start or end represents an unbounded endpoint.
	// Equal start and end times represent an empty period.
	TimePeriod interface {
		// StartTime returns a copy of the start time, or nil if unbounded.
		StartTime() *time.Time
		// EndTime returns a copy of the end time, or nil if unbounded.
		EndTime() *time.Time

		// Duration returns the duration, or the maximum [time.Duration] for an unbounded
		// period. A finite duration may also saturate at the maximum, as in [time.Time.Sub].
		Duration() time.Duration
		// Overlaps returns the intersection and whether it is nonempty.
		// The returned period is only meaningful when the boolean is true.
		Overlaps(other TimePeriod) (TimePeriod, bool)
	}

	//go:structinit
	startTimeEndTimePeriod struct {
		startTime *time.Time
		endTime   *time.Time
	}
)

// Must Create a new time period based on a start time, and an end time
// Panics if end time is before the start time.
func Must(startTime, endTime *time.Time) TimePeriod {
	period, err := New(startTime, endTime)
	if err != nil {
		panic(err)
	}

	return period
}

// New Creates a new TimePeriod based on copies of the start and end times.
// Returns either the time period of an error if the end time is before the start time.
func New(startTime, endTime *time.Time) (TimePeriod, error) {
	if (startTime != nil && endTime != nil) && endTime.Before(*startTime) {
		return startTimeEndTimePeriod{}, ErrEndTimeBeforeStartTime
	}

	return startTimeEndTimePeriod{
		startTime: copyTime(startTime),
		endTime:   copyTime(endTime),
	}, nil
}

// Duration returns the duration, or the maximum [time.Duration] if unbounded.
// Finite durations exceeding the maximum also saturate at that value.
func (tp startTimeEndTimePeriod) Duration() time.Duration {
	if tp.startTime == nil || tp.endTime == nil {
		return 1<<63 - 1
	}

	return tp.endTime.Sub(*tp.startTime)
}

// EndTime Returns the end time of this period.
func (tp startTimeEndTimePeriod) EndTime() *time.Time {
	return copyTime(tp.endTime)
}

// Overlaps returns the intersection and whether it is nonempty.
// The returned period is only meaningful when the boolean is true.
func (tp startTimeEndTimePeriod) Overlaps(other TimePeriod) (TimePeriod, bool) {
	if tp.doesIntersect(other) {
		return tp.intersect(other), true
	}

	return startTimeEndTimePeriod{}, false
}

func (tp startTimeEndTimePeriod) StartTime() *time.Time {
	return copyTime(tp.startTime)
}

func (tp startTimeEndTimePeriod) doesIntersect(comparePeriod TimePeriod) bool {
	if tp.startTime != nil && tp.endTime != nil && tp.startTime.Equal(*tp.endTime) {
		return false
	}

	otherStart, otherEnd := comparePeriod.StartTime(), comparePeriod.EndTime()
	if otherStart != nil && otherEnd != nil && otherStart.Equal(*otherEnd) {
		return false
	}

	// Condition 1: tp.start < comparePeriod.end
	// True if comparePeriod.end is nil (infinity) or tp.start is nil (-infinity)
	if otherEnd != nil && tp.startTime != nil {
		if !tp.startTime.Before(*otherEnd) {
			return false
		}
	}

	// Condition 2: comparePeriod.start < tp.end
	// True if tp.end is nil (infinity) or comparePeriod.start is nil (-infinity)
	if tp.endTime != nil && otherStart != nil {
		if !otherStart.Before(*tp.endTime) {
			return false
		}
	}

	return true
}

func (tp startTimeEndTimePeriod) intersect(comparePeriod TimePeriod) TimePeriod {
	start := comparePeriod.StartTime()
	switch {
	case tp.startTime == nil:
		start = comparePeriod.StartTime()
	case comparePeriod.StartTime() == nil:
		start = tp.startTime
	case tp.startTime.After(*comparePeriod.StartTime()):
		start = tp.startTime
	}

	end := comparePeriod.EndTime()
	switch {
	case tp.endTime == nil:
		end = comparePeriod.EndTime()
	case comparePeriod.EndTime() == nil:
		end = tp.endTime
	case tp.endTime.Before(*comparePeriod.EndTime()):
		end = tp.endTime
	}

	return startTimeEndTimePeriod{
		startTime: copyTime(start),
		endTime:   copyTime(end),
	}
}

func copyTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}

	value := *t

	return &value
}
