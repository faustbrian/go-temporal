package temporalwire

import (
	"bytes"
	"encoding/json"
	"unicode/utf8"

	temporal "github.com/faustbrian/go-temporal/v3"
	"github.com/faustbrian/go-temporal/v3/dateperiod"
	"github.com/faustbrian/go-temporal/v3/instant"
	"github.com/faustbrian/go-temporal/v3/internal/diagnostic"
	"github.com/faustbrian/go-temporal/v3/notation"
	"github.com/faustbrian/go-temporal/v3/timeofday"
)

// CollectionDocument is a caller-owned wire envelope for one interval set.
// Factories produce normalized ISO 80000 elements; arbitrary struct values are
// validated separately. Accessors and MarshalCollection borrow Values during
// the call, so callers must prevent concurrent mutation.
type CollectionDocument struct {
	// Version must equal Version1.
	Version string `json:"version" yaml:"version" toml:"version"`
	// Kind selects one of the three set kinds.
	Kind Kind `json:"kind" yaml:"kind" toml:"kind"`
	// Values is element notation, parsed and normalized by the typed accessor.
	Values []string `json:"values" yaml:"values" toml:"values"`
}

// FromInstantSet constructs a versioned normalized instant-set document.
func FromInstantSet(set instant.Set, limits temporal.Limits) (CollectionDocument, error) {
	if err := admitCollectionCount(set.Len(), limits); err != nil {
		return CollectionDocument{}, err
	}
	values := make([]string, 0, set.Len())
	for _, period := range set.Periods() {
		encoded, err := notation.FormatInstant(period, notation.ISO80000, limits)
		if err != nil {
			return CollectionDocument{}, err
		}
		values = append(values, encoded)
	}
	return newCollection(KindInstantSet, values, limits)
}

// FromDateSet constructs a versioned normalized civil-date-set document.
func FromDateSet(set dateperiod.Set, limits temporal.Limits) (CollectionDocument, error) {
	if err := admitCollectionCount(set.Len(), limits); err != nil {
		return CollectionDocument{}, err
	}
	values := make([]string, 0, set.Len())
	for _, period := range set.Periods() {
		encoded, err := notation.FormatDate(period, notation.ISO80000, limits)
		if err != nil {
			return CollectionDocument{}, err
		}
		values = append(values, encoded)
	}
	return newCollection(KindDateSet, values, limits)
}

// FromDailySet constructs a versioned normalized daily-set document.
func FromDailySet(set timeofday.IntervalSet, limits temporal.Limits) (CollectionDocument, error) {
	if err := admitCollectionCount(set.Len(), limits); err != nil {
		return CollectionDocument{}, err
	}
	values := make([]string, 0, set.Len())
	for _, interval := range set.Intervals() {
		encoded, err := notation.FormatDailyInterval(interval, notation.ISO80000, limits)
		if err != nil {
			return CollectionDocument{}, err
		}
		values = append(values, encoded)
	}
	return newCollection(KindDailySet, values, limits)
}

func newCollection(kind Kind, values []string, limits temporal.Limits) (CollectionDocument, error) {
	// From*Set callers admit the immutable source count before copying or formatting.
	document := CollectionDocument{Version: Version1, Kind: kind, Values: append([]string(nil), values...)}
	if err := document.validate(limits); err != nil {
		return CollectionDocument{}, err
	}
	return document, nil
}

func admitCollectionCount(count int, limits temporal.Limits) error {
	limits = limits.Resolve()
	if err := limits.Validate(); err != nil {
		return err
	}
	if count > limits.InputPeriods {
		return &temporal.LimitError{Field: "input_periods", Value: count, Max: limits.InputPeriods}
	}
	return nil
}

// InstantSet decodes and normalizes an instant-set document.
func (d CollectionDocument) InstantSet(limits temporal.Limits) (instant.Set, error) {
	limits = limits.Resolve()
	if err := limits.Validate(); err != nil {
		return instant.Set{}, err
	}
	if err := d.expect(KindInstantSet); err != nil {
		return instant.Set{}, boundedWireError(limits, "collection document kind", err)
	}
	if len(d.Values) > limits.InputPeriods {
		cause := &temporal.LimitError{Field: "input_periods", Value: len(d.Values), Max: limits.InputPeriods}
		return instant.Set{}, boundedWireError(limits, "collection document size", cause)
	}
	periods := make([]instant.Period, 0, len(d.Values))
	for _, value := range d.Values {
		period, err := notation.ParseInstant(value, notation.ISO80000, limits)
		if err != nil {
			return instant.Set{}, err
		}
		periods = append(periods, period)
	}
	set, err := instant.NewSet(limits, periods...)
	if err != nil {
		return instant.Set{}, boundedWireError(limits, "collection document value", err)
	}
	return set, nil
}

// DateSet decodes and normalizes a civil-date-set document.
func (d CollectionDocument) DateSet(limits temporal.Limits) (dateperiod.Set, error) {
	limits = limits.Resolve()
	if err := limits.Validate(); err != nil {
		return dateperiod.Set{}, err
	}
	if err := d.expect(KindDateSet); err != nil {
		return dateperiod.Set{}, boundedWireError(limits, "collection document kind", err)
	}
	if len(d.Values) > limits.InputPeriods {
		cause := &temporal.LimitError{Field: "input_periods", Value: len(d.Values), Max: limits.InputPeriods}
		return dateperiod.Set{}, boundedWireError(limits, "collection document size", cause)
	}
	periods := make([]dateperiod.Period, 0, len(d.Values))
	for _, value := range d.Values {
		period, err := notation.ParseDate(value, notation.ISO80000, limits)
		if err != nil {
			return dateperiod.Set{}, err
		}
		periods = append(periods, period)
	}
	set, err := dateperiod.NewSet(limits, periods...)
	if err != nil {
		return dateperiod.Set{}, boundedWireError(limits, "collection document value", err)
	}
	return set, nil
}

// DailySet decodes and normalizes a daily interval-set document.
func (d CollectionDocument) DailySet(limits temporal.Limits) (timeofday.IntervalSet, error) {
	limits = limits.Resolve()
	if err := limits.Validate(); err != nil {
		return timeofday.IntervalSet{}, err
	}
	if err := d.expect(KindDailySet); err != nil {
		return timeofday.IntervalSet{}, boundedWireError(limits, "collection document kind", err)
	}
	if len(d.Values) > limits.InputPeriods {
		cause := &temporal.LimitError{Field: "input_periods", Value: len(d.Values), Max: limits.InputPeriods}
		return timeofday.IntervalSet{}, boundedWireError(limits, "collection document size", cause)
	}
	intervals := make([]timeofday.Interval, 0, len(d.Values))
	for _, value := range d.Values {
		interval, err := notation.ParseDailyInterval(value, notation.ISO80000, limits)
		if err != nil {
			return timeofday.IntervalSet{}, err
		}
		intervals = append(intervals, interval)
	}
	set, err := timeofday.NewIntervalSet(limits, intervals...)
	if err != nil {
		return timeofday.IntervalSet{}, boundedWireError(limits, "collection document value", err)
	}
	return set, nil
}

func (d CollectionDocument) expect(kind Kind) error {
	if d.Version != Version1 || d.Kind != kind {
		return temporal.ErrUnsupported
	}
	return nil
}

func (d CollectionDocument) validate(limits temporal.Limits) error {
	limits = limits.Resolve()
	if err := limits.Validate(); err != nil {
		return err
	}
	if len(d.Values) > limits.InputPeriods {
		return &temporal.LimitError{Field: "input_periods", Value: len(d.Values), Max: limits.InputPeriods}
	}
	switch d.Kind {
	case KindInstantSet:
		_, err := d.InstantSet(limits)
		return err
	case KindDateSet:
		_, err := d.DateSet(limits)
		return err
	case KindDailySet:
		_, err := d.DailySet(limits)
		return err
	case KindInstantPeriod, KindDatePeriod, KindDailyInterval, KindTime, KindDuration:
	}
	return temporal.ErrUnsupported
}

// MarshalCollection returns deterministic JSON for a valid collection.
func MarshalCollection(document CollectionDocument, limits temporal.Limits) ([]byte, error) {
	limits = limits.Resolve()
	if err := document.validate(limits); err != nil {
		return nil, err
	}
	// Preserve the released empty-collection representation without copying
	// the caller's slice: both nil and nonnil empty values encode as null.
	if len(document.Values) == 0 {
		document.Values = nil
	}
	if size, exceeds := collectionDocumentSize(document, limits.FormatBytes); exceeds {
		return nil, &temporal.LimitError{Field: "format_bytes", Value: size, Max: limits.FormatBytes}
	}
	payload, _ := json.Marshal(document)
	return payload, nil
}

func collectionDocumentSize(document CollectionDocument, maximum int) (int, bool) {
	size := len(`{"version":`) + jsonStringSize(document.Version) +
		len(`,"kind":`) + jsonStringSize(string(document.Kind)) + len(`,"values":`)
	if document.Values == nil {
		return boundedJSONSize(size+len(`null}`), maximum)
	}
	size += len(`[]}`)
	for index, value := range document.Values {
		if index > 0 {
			size++
		}
		size += jsonStringSize(value)
		if size > maximum {
			return size, true
		}
	}
	return boundedJSONSize(size, maximum)
}

// UnmarshalCollection strictly decodes exactly one collection document.
func UnmarshalCollection(payload []byte, limits temporal.Limits) (CollectionDocument, error) {
	limits = limits.Resolve()
	if err := limits.Validate(); err != nil {
		return CollectionDocument{}, err
	}
	if len(payload) > limits.ParseBytes {
		cause := &temporal.LimitError{Field: "parse_bytes", Value: len(payload), Max: limits.ParseBytes}
		return CollectionDocument{}, diagnostic.New(limits.ErrorBytes, temporal.ErrLimit.Error(), temporal.ErrLimit, cause)
	}
	if !utf8.Valid(payload) {
		return CollectionDocument{}, diagnostic.New(limits.ErrorBytes, "temporal: parse error: collection document syntax", temporal.ErrParse)
	}
	if err := validateJSONStructure(payload, limits.ParserDepth); err != nil {
		return CollectionDocument{}, boundedWireError(limits, "collection document syntax", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	var document CollectionDocument
	if err := decoder.Decode(&document); err != nil {
		return CollectionDocument{}, diagnostic.New(limits.ErrorBytes, "temporal: parse error: collection document syntax", temporal.ErrParse)
	}
	if err := document.validate(limits); err != nil {
		return CollectionDocument{}, boundedWireError(limits, "collection document value", err)
	}
	document.Values = append([]string(nil), document.Values...)
	return document, nil
}
