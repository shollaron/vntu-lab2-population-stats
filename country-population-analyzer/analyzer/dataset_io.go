package analyzer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	SchemaVersion     = 1
	VariantID         = "country-population-analyzer"
	SourceGenerator   = "generator"
	DefaultUnit       = "осіб"
	MaxJSONInputBytes = 1 << 20 // 1 MiB
)

type DatasetDocument struct {
	SchemaVersion int    `json:"schema_version"`
	Variant       string `json:"variant"`
	Subject       string `json:"subject"`
	Unit          string `json:"unit"`
	Source        string `json:"source"`
	CollectedAt   string `json:"collected_at"`
	Seed          *int64 `json:"seed,omitempty"`
	Values        []int  `json:"values"`
}

func BuildDatasetDocument(series PopulationSeries, collectedAt time.Time, seed *int64) DatasetDocument {
	var seedCopy *int64
	if seed != nil {
		v := *seed
		seedCopy = &v
	}

	rawSamples := series.Values()
	values := make([]int, len(rawSamples))
	for i, sample := range rawSamples {
		values[i] = int(sample)
	}

	return DatasetDocument{
		SchemaVersion: SchemaVersion,
		Variant:       VariantID,
		Subject:       series.Subject(),
		Unit:          DefaultUnit,
		Source:        SourceGenerator,
		CollectedAt:   collectedAt.UTC().Format(time.RFC3339),
		Seed:          seedCopy,
		Values:        values,
	}
}

func MarshalDatasetJSON(doc DatasetDocument) ([]byte, error) {
	if err := ValidateDatasetDocument(doc); err != nil {
		return nil, err
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("серіалізація JSON: %w", err)
	}
	return append(raw, '\n'), nil
}

func ParseDatasetJSON(r io.Reader) (DatasetDocument, error) {
	var doc DatasetDocument
	if r == nil {
		return doc, errors.New("порожній потік читання")
	}

	raw, err := io.ReadAll(io.LimitReader(r, MaxJSONInputBytes+1))
	if err != nil {
		return doc, fmt.Errorf("читання JSON: %w", err)
	}
	if len(raw) > MaxJSONInputBytes {
		return doc, errors.New("файл перевищує ліміт 1 МіБ")
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&doc); err != nil {
		return doc, fmt.Errorf("декодування JSON: %w", err)
	}

	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return doc, errors.New("після JSON-документа дозволено лише пробіли")
	}

	if err := ValidateDatasetDocument(doc); err != nil {
		return doc, err
	}

	return doc, nil
}

func ValidateDatasetDocument(doc DatasetDocument) error {
	if doc.SchemaVersion != SchemaVersion {
		return fmt.Errorf("непідтримувана версія схеми: %d", doc.SchemaVersion)
	}
	if strings.TrimSpace(doc.Variant) != VariantID {
		return fmt.Errorf("невідповідний варіант: %q", doc.Variant)
	}
	if strings.TrimSpace(doc.Subject) == "" {
		return errors.New("поле subject не може бути порожнім")
	}
	if strings.TrimSpace(doc.Unit) == "" {
		return errors.New("поле unit не може бути порожнім")
	}
	if doc.Source != SourceGenerator {
		return fmt.Errorf("некоректне походження даних: %q", doc.Source)
	}
	if _, err := time.Parse(time.RFC3339, doc.CollectedAt); err != nil {
		return fmt.Errorf("некоректний формат часу collected_at (очікується RFC 3339): %w", err)
	}
	if len(doc.Values) < MinCount || len(doc.Values) > MaxCount {
		return fmt.Errorf("кількість значень має бути в межах [%d..%d], отримано %d", MinCount, MaxCount, len(doc.Values))
	}
	for i, v := range doc.Values {
		if v < MinPopulation || v > MaxPopulation {
			return fmt.Errorf("значення на позиції %d (%d) поза межами [%d..%d]", i+1, v, MinPopulation, MaxPopulation)
		}
	}
	return nil
}

func (doc DatasetDocument) ToSeries() (PopulationSeries, error) {
	if err := ValidateDatasetDocument(doc); err != nil {
		return PopulationSeries{}, err
	}
	return NewPopulationSeries(doc.Subject, doc.Values)
}

func WriteNewFileExclusive(path string, data []byte) error {
	cleanPath := strings.TrimSpace(path)
	if cleanPath == "" {
		return errors.New("шлях до файлу не може бути порожнім")
	}

	f, err := os.OpenFile(cleanPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("створення файлу %q: %w", cleanPath, err)
	}

	n, writeErr := f.Write(data)
	if writeErr == nil && n != len(data) {
		writeErr = io.ErrShortWrite
	}

	closeErr := f.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		removeErr := os.Remove(cleanPath)
		if removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return fmt.Errorf("запис у %q не вдався (%w) і не вдалося видалити неповний файл: %v", cleanPath, err, removeErr)
		}
		return fmt.Errorf("запис у %q не вдався: %w", cleanPath, err)
	}

	return nil
}

func ReadFileLimited(path string) ([]byte, error) {
	cleanPath := strings.TrimSpace(path)
	if cleanPath == "" {
		return nil, errors.New("шлях до файлу не може бути порожнім")
	}

	info, err := os.Stat(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("відкриття %q: %w", cleanPath, err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("шлях %q є каталогом, а не файлом", cleanPath)
	}

	f, err := os.Open(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("відкриття %q: %w", cleanPath, err)
	}

	raw, readErr := io.ReadAll(io.LimitReader(f, MaxJSONInputBytes+1))
	closeErr := f.Close()
	if err := errors.Join(readErr, closeErr); err != nil {
		return nil, fmt.Errorf("читання %q: %w", cleanPath, err)
	}
	if len(raw) > MaxJSONInputBytes {
		return nil, fmt.Errorf("файл %q перевищує ліміт 1 МіБ", cleanPath)
	}

	return raw, nil
}

func EnsureDistinctOutputPaths(savePath, reportPath string) error {
	s := strings.TrimSpace(savePath)
	r := strings.TrimSpace(reportPath)
	if s == "" || r == "" {
		return nil
	}
	if filepath.Clean(s) == filepath.Clean(r) {
		return errors.New("шляхи --save та --report не можуть збігатися")
	}
	return nil
}
