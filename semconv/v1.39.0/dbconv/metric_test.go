// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package dbconv // import "go.opentelemetry.io/otel/semconv/v1.39.0/dbconv"

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

func TestClientConnectionTimeoutsAddIncludesPoolNameWithoutExtraAttributes(t *testing.T) {
	counter := &spyInt64Counter{}
	meter := &spyMeter{counter: counter}

	timeouts, err := NewClientConnectionTimeouts(meter)
	if err != nil {
		t.Fatalf("NewClientConnectionTimeouts() error = %v", err)
	}

	timeouts.Add(context.Background(), 1, "pool-a")
	if len(counter.calls) != 1 {
		t.Fatalf("counter calls = %d, want 1", len(counter.calls))
	}
	call := counter.calls[0]

	if call.incr != 1 {
		t.Fatalf("counter incr = %d, want 1", call.incr)
	}
	assertAddAttrString(t, call.opts, "db.client.connection.pool.name", "pool-a")
}

func TestClientConnectionTimeoutsAddIncludesPoolNameWithExtraAttributes(t *testing.T) {
	counter := &spyInt64Counter{}
	meter := &spyMeter{counter: counter}

	timeouts, err := NewClientConnectionTimeouts(meter)
	if err != nil {
		t.Fatalf("NewClientConnectionTimeouts() error = %v", err)
	}

	timeouts.Add(context.Background(), 1, "pool-b", attribute.String("custom.attr", "value"))
	if len(counter.calls) != 1 {
		t.Fatalf("counter calls = %d, want 1", len(counter.calls))
	}
	call := counter.calls[0]

	assertAddAttrString(t, call.opts, "db.client.connection.pool.name", "pool-b")
	assertAddAttrString(t, call.opts, "custom.attr", "value")
}

func TestClientConnectionUseTimeRecordIncludesPoolNameWithoutExtraAttributes(t *testing.T) {
	histogram := &spyFloat64Histogram{}
	meter := &spyMeter{histogram: histogram}

	useTime, err := NewClientConnectionUseTime(meter)
	if err != nil {
		t.Fatalf("NewClientConnectionUseTime() error = %v", err)
	}

	useTime.Record(context.Background(), 3.5, "pool-c")
	if len(histogram.calls) != 1 {
		t.Fatalf("histogram calls = %d, want 1", len(histogram.calls))
	}
	call := histogram.calls[0]

	if call.value != 3.5 {
		t.Fatalf("record value = %v, want 3.5", call.value)
	}
	assertRecordAttrString(t, call.opts, "db.client.connection.pool.name", "pool-c")
}

func assertAddAttrString(t *testing.T, opts []metric.AddOption, key, want string) {
	t.Helper()
	assertAttrString(t, metric.NewAddConfig(opts).Attributes(), key, want)
}

func assertRecordAttrString(t *testing.T, opts []metric.RecordOption, key, want string) {
	t.Helper()
	assertAttrString(t, metric.NewRecordConfig(opts).Attributes(), key, want)
}

func assertAttrString(t *testing.T, attrs attribute.Set, key, want string) {
	t.Helper()

	value, ok := attrs.Value(attribute.Key(key))
	if !ok {
		t.Fatalf("missing attribute %q", key)
	}
	got := value.AsString()
	if got != want {
		t.Fatalf("attribute %q value = %q, want %q", key, got, want)
	}
}

type spyMeter struct {
	metric.Meter
	counter   *spyInt64Counter
	histogram *spyFloat64Histogram
}

func (m *spyMeter) Int64Counter(string, ...metric.Int64CounterOption) (metric.Int64Counter, error) {
	return m.counter, nil
}

func (m *spyMeter) Float64Histogram(string, ...metric.Float64HistogramOption) (metric.Float64Histogram, error) {
	return m.histogram, nil
}

type addCall struct {
	incr int64
	opts []metric.AddOption
}

type spyInt64Counter struct {
	metric.Int64Counter
	calls []addCall
}

func (c *spyInt64Counter) Add(_ context.Context, incr int64, opts ...metric.AddOption) {
	call := addCall{
		incr: incr,
		opts: append([]metric.AddOption(nil), opts...),
	}
	c.calls = append(c.calls, call)
}

func (*spyInt64Counter) Enabled(context.Context) bool { return true }

type recordCall struct {
	value float64
	opts  []metric.RecordOption
}

type spyFloat64Histogram struct {
	metric.Float64Histogram
	calls []recordCall
}

func (h *spyFloat64Histogram) Record(_ context.Context, value float64, opts ...metric.RecordOption) {
	call := recordCall{
		value: value,
		opts:  append([]metric.RecordOption(nil), opts...),
	}
	h.calls = append(h.calls, call)
}

func (*spyFloat64Histogram) Enabled(context.Context) bool { return true }
