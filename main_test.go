package main

import (
	"reflect"
	"testing"
)

func TestSampleValuesPreservesFullRange(t *testing.T) {
	values := []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	got := sampleValues(values, 4)
	want := []float64{0, 3, 6, 9}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sampleValues() = %v, want %v", got, want)
	}
}

func TestSampleValuesLeavesShortSeriesUnchanged(t *testing.T) {
	values := []float64{1, 2}

	got := sampleValues(values, 4)
	if !reflect.DeepEqual(got, values) {
		t.Fatalf("sampleValues() = %v, want %v", got, values)
	}
}

func TestSampleValuesKeepsAtLeastTwoEndpoints(t *testing.T) {
	values := []float64{1, 2, 3, 4}

	got := sampleValues(values, 1)
	want := []float64{1, 4}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sampleValues() = %v, want %v", got, want)
	}
}
