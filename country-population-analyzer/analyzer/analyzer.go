package analyzer

import (
	"errors"
	"fmt"
	"strings"
)

const (
	MinCount = 5
	MaxCount = 100

	MinPopulation = 500
	MaxPopulation = 100000

	MaxSubjectLen = 100
)

// PopulationSample описує чисельність населення у тис. осіб.
type PopulationSample int

// CategoryCount зберігає назву вікової/чисельної категорії та кількість елементів у ній.
type CategoryCount struct {
	Name  string
	Count int
}

// DuplicateStat зберігає повторюване значення населення та кількість його появ.
type DuplicateStat struct {
	Value PopulationSample
	Count int
}

// PopulationSeries зберігає перевірений набір значень населення для певної країни/регіону.
type PopulationSeries struct {
	subject string
	values  []PopulationSample
}

// AnalysisReport містить підсумкові результати статистичного аналізу.
type AnalysisReport struct {
	Subject    string
	Count      int
	Min        PopulationSample
	Max        PopulationSample
	Sum        int
	Average    float64
	Categories []CategoryCount
	Duplicates []DuplicateStat
}

// NewPopulationSeries перевіряє інваріанти вхідних даних та створює PopulationSeries.
func NewPopulationSeries(subject string, raw []int) (PopulationSeries, error) {
	trimmed := strings.TrimSpace(subject)
	if trimmed == "" {
		return PopulationSeries{}, errors.New("subject must not be empty")
	}
	if len([]rune(trimmed)) > MaxSubjectLen {
		return PopulationSeries{}, fmt.Errorf("subject length exceeds %d characters", MaxSubjectLen)
	}
	if len(raw) < MinCount || len(raw) > MaxCount {
		return PopulationSeries{}, fmt.Errorf("count %d is out of allowed range [%d..%d]", len(raw), MinCount, MaxCount)
	}

	samples := make([]PopulationSample, len(raw))
	for i, v := range raw {
		if v < MinPopulation || v > MaxPopulation {
			return PopulationSeries{}, fmt.Errorf("value %d at index %d is out of range [%d..%d]", v, i, MinPopulation, MaxPopulation)
		}
		samples[i] = PopulationSample(v)
	}

	return PopulationSeries{
		subject: trimmed,
		values:  samples,
	}, nil
}

// Subject повертає очищену назву країни/суб'єкта аналізу.
func (s PopulationSeries) Subject() string {
	return s.subject
}

// Values повертає копію зрізу значень, щоб зовнішній код не міг порушити інваріанти.
func (s PopulationSeries) Values() []PopulationSample {
	cp := make([]PopulationSample, len(s.values))
	copy(cp, s.values)
	return cp
}

// Analyze виконує обчислення статистики, розподіл за категоріями та пошук повторів.
func (s PopulationSeries) Analyze() AnalysisReport {
	minVal := s.values[0]
	maxVal := s.values[0]
	sum := 0

	var small, medium, large, veryLarge int
	freq := make(map[PopulationSample]int, len(s.values))
	order := make([]PopulationSample, 0, len(s.values))

	for _, v := range s.values {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
		sum += int(v)

		switch {
		case v <= 5000:
			small++
		case v <= 25000:
			medium++
		case v <= 60000:
			large++
		default:
			veryLarge++
		}

		if freq[v] == 0 {
			order = append(order, v)
		}
		freq[v]++
	}

	categories := []CategoryCount{
		{Name: "Мала (<= 5000)", Count: small},
		{Name: "Середня (5001-25000)", Count: medium},
		{Name: "Велика (25001-60000)", Count: large},
		{Name: "Дуже велика (> 60000)", Count: veryLarge},
	}

	duplicates := make([]DuplicateStat, 0)
	for _, v := range order {
		if freq[v] > 1 {
			duplicates = append(duplicates, DuplicateStat{
				Value: v,
				Count: freq[v],
			})
		}
	}

	return AnalysisReport{
		Subject:    s.subject,
		Count:      len(s.values),
		Min:        minVal,
		Max:        maxVal,
		Sum:        sum,
		Average:    float64(sum) / float64(len(s.values)),
		Categories: categories,
		Duplicates: duplicates,
	}
}
