# 🕐GoTime Plus(+)

[![CI](https://github.com/manuelarte/gotimeplus/actions/workflows/ci.yml/badge.svg)](https://github.com/manuelarte/gotimeplus/actions/workflows/ci.yml)
![coverage](https://raw.githubusercontent.com/manuelarte/gotimeplus/badges/.badges/main/coverage.svg)
![version](https://img.shields.io/github/v/release/manuelarte/gotimeplus)

GoTime Plus is a Go library that adds some missing functionality to the standard `time.Time` Go package.

- 🕐[GoTime Plus(+)](#gotime-plus)
  - ⬇️[How to use it](#how-to-use-it)
  - 🚀[Features](#features)
    - [LocalDate](#localdate)
    - [LocalTime](#localtime)
    - [LocalDateTime](#localdatetime)
    - [YearMonth](#yearmonth)
    - [TimePeriod](#timeperiod)
  - [Parsing and formatting](#parsing-and-formatting)
  - 📂[Examples](#examples)

## ⬇️How to use it

```bash
go get github.com/manuelarte/gotimeplus@latest
```

## 🚀Features

GoTime Plus contains the following features:

### LocalDate

Same concept as java [LocalDate][javaLocalDate], this struct represents a date, often viewed as year-month-day.
This struct does not represent a time or time-zone. Instead, it is a description of the date, as used for birthdays.
It cannot represent a `time.Time` without additional information such a time-zone.

e.g.:

```go
goBirthdate := localdate.New(2009, time.November, 10)
```

### LocalTime

Same concept as java [LocalTime][javaLocalTime]. This struct represents a time without a time-zone, such as 10:15:30.
This struct does not represent a time or time-zone. Instead, it is a description of the local time, as seen on a wall clock.
It cannot represent a `time.Time` without additional information such as date and a time-zone.

e.g.:

```go
lunchTime := localtime.New(12, 0, 0, 0)
```

### LocalDateTime

Same concept as java [LocalDateTime][javaLocalDateTime]. This struct represents a date-time, such as 2007-12-03T10:15:30.
This struct does not represent a time-zone. Instead, it is a description of the date plus a time.
It cannot represent a `time.Time` without additional information such as a time-zone.

e.g.:

```go
newYear2025 := localdatetime.New(2025, time.January, 1, 0, 0, 0, 0)
```

`LocalDate`, `LocalTime`, and `LocalDateTime` retain out-of-range fields instead
of rejecting them. Conversion to `time.Time` and comparisons normalize those
fields as `time.Date` does. For example, a `LocalTime` of 25:00 converts to
01:00 on the day after the supplied date; its `Hour` getter still returns 25.
`LocalTime` comparisons use a fixed reference date, so 25:00 is after 01:00.

### YearMonth

`yearmonth.New` also retains out-of-range months. Comparisons use the stored
fields, whereas `AddMonths` and `AddYears` normalize the resulting year and month.

### TimePeriod

Create a `TimePeriod` instance by specifying a start time and an end time:

> tp, err := timeperiod.New(startTime, endTime)

- `startTime`: The beginning of the time period. Use `nil` for no lower limit.
- `endTime`: The end of the time period. Use `nil` for no upper limit.

Returns:

- `tp`: The resulting `TimePeriod`.
- `err`: An error if the inputs are invalid.

> [!NOTE]
> The `TimePeriod` is built based on the overlapping period between the two dates.

```text
Input Times
start time ____|________...
end time   _________|___...
Resulting Time Period
tp         ____|‾‾‾‾|___...
```

> [!WARNING]
> Passing `nil` to `startTime` or `endTime` indicates an unbounded period on that side.

The period copies its endpoints on construction. Its getters return copies, so
changing an input or returned `time.Time` does not change the period.

`Duration` returns the maximum `time.Duration` for an unbounded period. As with
`time.Time.Sub`, a sufficiently long finite period also saturates at that value,
so use the endpoint getters to distinguish it from an unbounded period.

Periods are half-open: the start is included and the end is excluded. Touching
periods do not overlap. Equal endpoints define an empty period with zero
duration, which overlaps nothing. When `Overlaps` returns `false`, its period
result should be ignored.

---

The struct also provides a function `Overlaps`. This method checks whether two time periods overlap.
If so, returns the overlapping period, e.g.:

```text
Input Time Periods
tp1 ____|‾‾‾‾‾‾‾‾‾‾‾‾‾‾...
tp2 _________|‾‾‾‾‾‾|__...
Resulting Overlap
tp  ____|‾‾‾‾|_________...
```

## Parsing and formatting

The local types provide `Parse` functions and `String` methods:

| Type | Format | Example |
|---|---|---|
| `localdate` | `YYYY-MM-DD` | `2024-02-29` |
| `localtime` | `HH:MM:SS[.fraction]` | `12:34:56.123` |
| `localdatetime` | `YYYY-MM-DDTHH:MM:SS[.fraction]` | `2024-02-29T12:34:56` |
| `yearmonth` | `YYYY-MM` | `2024-02` |

Parsing requires valid fields, four-digit years (`0000` through `9999`), and
at most nine fractional digits. `String` preserves out-of-range fields;
it does not normalize or validate them.

## 📂Examples

Refer to the [examples](./examples) directory and the `Parse` examples in each
local package for usage examples.

[javaLocalDate]: https://docs.oracle.com/javase/8/docs/api/java/time/LocalDate.html
[javaLocalTime]: https://docs.oracle.com/javase/8/docs/api/java/time/LocalTime.html
[javaLocalDateTime]: https://docs.oracle.com/javase/8/docs/api/java/time/LocalDateTime.html
