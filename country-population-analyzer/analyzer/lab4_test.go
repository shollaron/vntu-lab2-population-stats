package analyzer

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func validTestDoc(t *testing.T, values []int) DatasetDocument {
	t.Helper()
	seed := int64(42)
	collected := time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC)
	return DatasetDocument{
		SchemaVersion: SchemaVersion,
		Variant:       VariantID,
		Subject:       "Вінниця",
		Unit:          DefaultUnit,
		Source:        SourceGenerator,
		CollectedAt:   collected.Format(time.RFC3339),
		Seed:          &seed,
		Values:        values,
	}
}

func TestDatasetJSON_RoundTripAndReanalysis(t *testing.T) {
	values := []int{1000, 15000, 15000, 40000, 80000}
	doc := validTestDoc(t, values)

	raw, err := MarshalDatasetJSON(doc)
	if err != nil {
		t.Fatalf("MarshalDatasetJSON failed: %v", err)
	}

	parsed, err := ParseDatasetJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ParseDatasetJSON failed: %v", err)
	}

	seriesFromJSON, err := parsed.ToSeries()
	if err != nil {
		t.Fatalf("ToSeries failed: %v", err)
	}

	directSeries, err := NewPopulationSeries(doc.Subject, values)
	if err != nil {
		t.Fatalf("NewPopulationSeries failed: %v", err)
	}

	r1 := directSeries.Analyze()
	r2 := seriesFromJSON.Analyze()

	if r1.Count != r2.Count || r1.Min != r2.Min || r1.Max != r2.Max || r1.Sum != r2.Sum || r1.Average != r2.Average {
		t.Fatalf("reanalysis mismatch: direct=%+v, fromJSON=%+v", r1, r2)
	}
	if len(r2.Duplicates) != 1 || r2.Duplicates[0].Value != 15000 || r2.Duplicates[0].Count != 2 {
		t.Fatalf("unexpected duplicates after reanalysis: %+v", r2.Duplicates)
	}
}

func TestDatasetJSON_ValidationAndLimits(t *testing.T) {
	base := validTestDoc(t, []int{1000, 2000, 3000, 4000, 5000})
	validJSON, err := MarshalDatasetJSON(base)
	if err != nil {
		t.Fatalf("MarshalDatasetJSON failed: %v", err)
	}

	t.Run("invalid JSON inputs", func(t *testing.T) {
		cases := map[string]string{
			"empty":           "",
			"broken":          "{",
			"unknown_field":   `{"schema_version":1,"variant":"country-population-analyzer","subject":"Вінниця","unit":"осіб","source":"generator","collected_at":"2026-12-17T15:00:00Z","values":[1000,2000,3000,4000,5000],"extra":1}`,
			"second_document": string(validJSON) + "\n" + string(validJSON),
			"bad_schema":      strings.Replace(string(validJSON), `"schema_version": 1`, `"schema_version": 2`, 1),
			"bad_variant":     strings.Replace(string(validJSON), `"country-population-analyzer"`, `"other-variant"`, 1),
			"empty_subject":   strings.Replace(string(validJSON), `"Вінниця"`, `""`, 1),
			"bad_time":        strings.Replace(string(validJSON), `"2026-12-17T15:00:00Z"`, `"not-a-timestamp"`, 1),
			"too_small_value": strings.Replace(string(validJSON), `1000`, `499`, 1),
		}

		for name, payload := range cases {
			t.Run(name, func(t *testing.T) {
				if _, err := ParseDatasetJSON(strings.NewReader(payload)); err == nil {
					t.Fatalf("expected error for case %q, got nil", name)
				}
			})
		}
	})

	t.Run("exceeds 1 MiB limit", func(t *testing.T) {
		oversized := strings.Repeat(" ", MaxJSONInputBytes+10)
		if _, err := ParseDatasetJSON(strings.NewReader(oversized)); err == nil {
			t.Fatal("expected error for input exceeding 1 MiB, got nil")
		}
	})

	t.Run("count boundaries 4, 5, 100, 101", func(t *testing.T) {
		makeVals := func(n int) []int {
			out := make([]int, n)
			for i := range out {
				out[i] = 5000 + i*10
			}
			return out
		}

		if _, err := NewPopulationSeries("Вінниця", makeVals(4)); err == nil {
			t.Fatal("expected error for count=4")
		}
		if _, err := NewPopulationSeries("Вінниця", makeVals(5)); err != nil {
			t.Fatalf("unexpected error for count=5: %v", err)
		}
		if _, err := NewPopulationSeries("Вінниця", makeVals(100)); err != nil {
			t.Fatalf("unexpected error for count=100: %v", err)
		}
		if _, err := NewPopulationSeries("Вінниця", makeVals(101)); err == nil {
			t.Fatal("expected error for count=101")
		}
	})
}

func TestWriteNewFileExclusive_NoOverwriteAndCleanup(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "out.json")

	initial := []byte("original-content")
	if err := WriteNewFileExclusive(target, initial); err != nil {
		t.Fatalf("initial WriteNewFileExclusive failed: %v", err)
	}

	if err := WriteNewFileExclusive(target, []byte("new-content")); err == nil {
		t.Fatal("expected error when overwriting existing file, got nil")
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(got) != string(initial) {
		t.Fatalf("existing file was modified: got %q, want %q", string(got), string(initial))
	}

	missingParent := filepath.Join(dir, "no-such-dir", "out.json")
	if err := WriteNewFileExclusive(missingParent, []byte("data")); err == nil {
		t.Fatal("expected error when parent directory does not exist, got nil")
	}
}

func TestHTMLReport_EscapingAndZeroCategories(t *testing.T) {
	tmplPath := filepath.Join("..", DefaultTemplatePath)
	tmplBytes, err := os.ReadFile(tmplPath)
	if err != nil {
		t.Fatalf("failed to read template %q: %v", tmplPath, err)
	}

	maliciousSubject := `<script>document.title='НЕБЕЗПЕЧНО'</script> <b>Тест</b> & "дані"`
	values := []int{8000, 12000, 30000, 70000, 8000}
	series, err := NewPopulationSeries(maliciousSubject, values)
	if err != nil {
		t.Fatalf("NewPopulationSeries failed: %v", err)
	}

	doc := BuildDatasetDocument(series, time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC), nil)
	report := series.Analyze()
	view, err := BuildHTMLReportView(doc, series, report, "online", time.Date(2026, 12, 17, 15, 5, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("BuildHTMLReportView failed: %v", err)
	}

	htmlBytes, err := RenderHTMLReportTemplate(string(tmplBytes), view)
	if err != nil {
		t.Fatalf("RenderHTMLReportTemplate failed: %v", err)
	}

	htmlStr := string(htmlBytes)
	if strings.Contains(htmlStr, "<script>document.title='НЕБЕЗПЕЧНО'</script>") {
		t.Fatal("unescaped script tag appeared in rendered HTML")
	}
	if !strings.Contains(htmlStr, "&lt;script&gt;document.title=&#39;НЕБЕЗПЕЧНО&#39;&lt;/script&gt;") {
		t.Fatal("expected HTML-escaped script text in rendered output")
	}
	if !strings.Contains(htmlStr, "Мала (&lt;= 5000)") {
		t.Fatal("expected zero-count category to be present and escaped in HTML")
	}
}
