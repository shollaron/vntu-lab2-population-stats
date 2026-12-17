package analyzer

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"strings"
	"time"
)

const DefaultTemplatePath = "report.tmpl.html"

type SampleRowView struct {
	Position int
	Value    int
}

type CategoryRowView struct {
	Name  string
	Count int
}

type HTMLReportView struct {
	ReportTitle   string
	Variant       string
	SchemaVersion int
	Subject       string
	RunMode       string
	Source        string
	Unit          string
	CollectedAt   string
	GeneratedAt   string
	Count         int
	Min           PopulationSample
	Max           PopulationSample
	Sum           int
	Average       float64
	Categories    []CategoryRowView
	Duplicates    []DuplicateStat
	Samples       []SampleRowView
}

func BuildHTMLReportView(
	doc DatasetDocument,
	series PopulationSeries,
	report AnalysisReport,
	runMode string,
	generatedAt time.Time,
) (HTMLReportView, error) {
	if err := ValidateDatasetDocument(doc); err != nil {
		return HTMLReportView{}, err
	}
	mode := strings.TrimSpace(runMode)
	if mode != "online" && mode != "offline" {
		return HTMLReportView{}, fmt.Errorf("некоректний режим для звіту: %q", runMode)
	}

	rawSamples := series.Values()
	samples := make([]SampleRowView, len(rawSamples))
	for i, s := range rawSamples {
		samples[i] = SampleRowView{
			Position: i + 1,
			Value:    int(s),
		}
	}

	categories := make([]CategoryRowView, len(report.Categories))
	for i, cat := range report.Categories {
		categories[i] = CategoryRowView{
			Name:  cat.Name,
			Count: cat.Count,
		}
	}

	return HTMLReportView{
		ReportTitle:   fmt.Sprintf("Звіт аналізу населення: %s", series.Subject()),
		Variant:       doc.Variant,
		SchemaVersion: doc.SchemaVersion,
		Subject:       series.Subject(),
		RunMode:       mode,
		Source:        doc.Source,
		Unit:          doc.Unit,
		CollectedAt:   doc.CollectedAt,
		GeneratedAt:   generatedAt.UTC().Format(time.RFC3339),
		Count:         report.Count,
		Min:           report.Min,
		Max:           report.Max,
		Sum:           report.Sum,
		Average:       report.Average,
		Categories:    categories,
		Duplicates:    report.Duplicates,
		Samples:       samples,
	}, nil
}

func RenderHTMLReportTemplate(tmplSource string, view HTMLReportView) ([]byte, error) {
	if strings.TrimSpace(tmplSource) == "" {
		return nil, errors.New("HTML-шаблон не може бути порожнім")
	}

	tmpl, err := template.New("report").Option("missingkey=error").Parse(tmplSource)
	if err != nil {
		return nil, fmt.Errorf("розбір HTML-шаблону: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, view); err != nil {
		return nil, fmt.Errorf("виконання HTML-шаблону: %w", err)
	}

	return buf.Bytes(), nil
}
