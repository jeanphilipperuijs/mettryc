package mettryc

import (
	"context"
	"fmt"
	"math"
	"time"

	promapi "github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

const queryStep = time.Minute

type metricSeries struct {
	title      string
	values     []float64
	timestamps []time.Time
}

func sampleIndices(length, maxPoints int) []int {
	if length <= maxPoints {
		indices := make([]int, length)
		for i := range indices {
			indices[i] = i
		}
		return indices
	}
	if maxPoints < 2 {
		maxPoints = 2
	}

	indices := make([]int, maxPoints)
	for i := range indices {
		indices[i] = i * (length - 1) / (maxPoints - 1)
	}
	return indices
}

func sampleValues(values []float64, maxPoints int) []float64 {
	indices := sampleIndices(len(values), maxPoints)
	sampled := make([]float64, len(indices))
	for i, index := range indices {
		sampled[i] = values[index]
	}
	return sampled
}

func sampleMetricSeries(series metricSeries, maxPoints int) metricSeries {
	indices := sampleIndices(len(series.values), maxPoints)
	sampled := metricSeries{
		title:      series.title,
		values:     make([]float64, len(indices)),
		timestamps: make([]time.Time, 0, len(indices)),
	}
	for i, index := range indices {
		sampled.values[i] = series.values[index]
		if index < len(series.timestamps) {
			sampled.timestamps = append(sampled.timestamps, series.timestamps[index])
		}
	}
	return sampled
}

func fetchHistoryByFriendlyName(url, query string, metricLabel model.LabelName, hours int) (map[string]metricSeries, []string, error) {
	client, err := promapi.NewClient(promapi.Config{Address: url})
	if err != nil {
		return nil, nil, err
	}

	api := v1.NewAPI(client)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	end := time.Now()
	r := v1.Range{
		Start: end.Add(-time.Duration(hours) * time.Hour),
		End:   end,
		Step:  queryStep,
	}

	result, warnings, err := api.QueryRange(ctx, query, r)
	if err != nil {
		return nil, nil, err
	}
	matrix, ok := result.(model.Matrix)
	if !ok {
		return nil, nil, fmt.Errorf("unexpected result type: %T", result)
	}

	seriesByKey := make(map[string]metricSeries, len(matrix))
	for _, series := range matrix {
		key := series.Metric.String()
		title := string(series.Metric[metricLabel])
		if title == "" {
			title = key
		}

		values := make([]float64, 0, len(series.Values))
		timestamps := make([]time.Time, 0, len(series.Values))
		for _, sample := range series.Values {
			value := float64(sample.Value)
			if !math.IsNaN(value) && !math.IsInf(value, 0) {
				values = append(values, value)
				timestamps = append(timestamps, sample.Timestamp.Time())
			}
		}
		if len(values) == 0 {
			continue
		}
		if len(values) == 1 {
			values = append(values, values[0])
			timestamps = append(timestamps, timestamps[0])
		}
		seriesByKey[key] = metricSeries{title: title, values: values, timestamps: timestamps}
	}

	warningMessages := make([]string, len(warnings))
	for i, warning := range warnings {
		warningMessages[i] = string(warning)
	}
	return seriesByKey, warningMessages, nil
}
