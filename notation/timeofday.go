package notation

import (
	"fmt"
	"unicode/utf8"

	temporal "github.com/faustbrian/go-temporal/v3"
	"github.com/faustbrian/go-temporal/v3/internal/diagnostic"
	"github.com/faustbrian/go-temporal/v3/timeofday"
)

// ParseDailyInterval decodes one complete ordinary, circular, collapsed, or
// full-day local-time interval.
func ParseDailyInterval(value string, format Format, limits temporal.Limits) (timeofday.Interval, error) {
	limits = limits.Resolve()
	if err := limits.Validate(); err != nil {
		return timeofday.Interval{}, err
	}
	if len(value) > limits.ParseBytes {
		cause := &temporal.LimitError{
			Field: "parse_bytes", Value: len(value), Max: limits.ParseBytes,
		}
		return timeofday.Interval{}, diagnostic.New(limits.ErrorBytes, temporal.ErrLimit.Error(), temporal.ErrLimit, cause)
	}
	if !utf8.ValidString(value) {
		return timeofday.Interval{}, diagnostic.New(limits.ErrorBytes, "temporal: parse error: syntax", temporal.ErrParse)
	}

	var startText, endText string
	var bounds temporal.Bounds
	var err error
	switch format {
	case ISO8601:
		startText, endText, err = splitExactly(value, '/')
		bounds = temporal.ClosedOpen
	case ISO80000:
		startText, endText, bounds, err = splitBounded(value, false)
	case Bourbaki:
		startText, endText, bounds, err = splitBounded(value, true)
	case FormatInvalid:
		fallthrough
	default:
		return timeofday.Interval{}, diagnostic.New(limits.ErrorBytes, temporal.ErrUnsupported.Error(), temporal.ErrUnsupported)
	}
	if err != nil {
		return timeofday.Interval{}, boundedParseError(limits, "interval syntax", err)
	}

	start, err := timeofday.Parse(startText, limits)
	if err != nil {
		return timeofday.Interval{}, boundedParseError(limits, "start time", err)
	}
	end, err := timeofday.Parse(endText, limits)
	if err != nil {
		return timeofday.Interval{}, boundedParseError(limits, "end time", err)
	}

	if start.Equal(timeofday.Midnight()) && end.IsEndBoundary() && bounds == temporal.Closed {
		return timeofday.FullDay(), nil
	}
	if start.Equal(end) {
		if bounds == temporal.Open {
			return timeofday.Collapsed(start), nil
		}
		return timeofday.Interval{}, boundedParseError(limits, "interval value", temporal.ErrInvalidTime)
	}
	if start.IsEndBoundary() && end.Equal(timeofday.Midnight()) {
		return timeofday.Interval{}, boundedParseError(limits, "interval value", temporal.ErrInvalidTime)
	}

	interval, _ := timeofday.Between(start, end, bounds)
	return interval, nil
}

// FormatDailyInterval emits declared local endpoints/kind through the selected
// bounds profile. ISO8601 rejects collapsed/full-day/non-ClosedOpen values. It
// does not revalidate a zero interval or enforce parse Precision; FormatBytes is
// checked after text assembly. Errors return empty text.
func FormatDailyInterval(interval timeofday.Interval, format Format, limits temporal.Limits) (string, error) {
	limits = limits.Resolve()
	if err := limits.Validate(); err != nil {
		return "", err
	}

	start := interval.Start().String()
	end := interval.End().String()
	var value string
	switch format {
	case ISO8601:
		if interval.Bounds() != temporal.ClosedOpen ||
			interval.Kind() == timeofday.CollapsedKind || interval.Kind() == timeofday.FullDayKind {
			return "", fmt.Errorf("%w: ISO 8601 start/end does not encode daily interval kind or bounds", temporal.ErrUnsupported)
		}
		value = start + "/" + end
	case ISO80000:
		left, right := isoBrackets(interval.Bounds())
		value = left + start + "," + end + right
	case Bourbaki:
		left, right := bourbakiBrackets(interval.Bounds())
		value = left + start + "," + end + right
	case FormatInvalid:
		fallthrough
	default:
		return "", temporal.ErrUnsupported
	}

	if len(value) > limits.FormatBytes {
		return "", &temporal.LimitError{
			Field: "format_bytes", Value: len(value), Max: limits.FormatBytes,
		}
	}
	return value, nil
}
