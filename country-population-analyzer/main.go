package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/shollaron/vntu-lab2-population-stats/analyzer"
)

const (
	appName          = "country-population-analyzer"
	appVersion       = "0.4.0"
	defaultOfflineIn = "dataset.json"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printHelp(stderr)
		return 2
	}

	switch args[0] {
	case "help", "-h", "--help":
		printHelp(stdout)
		return 0
	case "version", "-v", "--version":
		fmt.Fprintf(stdout, "%s version %s\n", appName, appVersion)
		return 0
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	case "migrate-unit":
		return runMigrateUnit(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "невідома підкоманда: %q\n\n", args[0])
		printHelp(stderr)
		return 2
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, `%s — аналізатор вибірок чисельності населення (онлайн та офлайн режими)

Використання:
  %s help
  %s version
  %s analyze [прапорці]
  %s migrate-unit --input <шлях> --output <шлях>

Режим online (типовий, якщо --mode не вказано):
  Генерує вибірку з %d..%d значень у межах %d..%d для --subject.
  Прапорці:
    --mode online        режим генерації (типовий)
    --subject <текст>    обов'язкова непорожня назва предмета аналізу
    --count <число>      обов'язкова кількість значень (%d..%d)
    --seed <число>       необов'язковий seed для генератора
    --save <шлях>        зберегти первинний набір у новий JSON-файл (перезапис заборонено)
    --report <шлях>      зберегти HTML-звіт у новий файл (перезапис заборонено)

Режим offline:
  Читає збережений JSON-набір із диска (типово %s від поточного каталогу) і рахує статистику заново.
  Генератор у цьому режимі не викликається.
  Прапорці:
    --mode offline       режим читання з JSON-файлу
    --input <шлях>       шлях до вхідного JSON (типово %s)
    --report <шлях>      зберегти HTML-звіт у новий файл (перезапис заборонено)

Команда migrate-unit:
  Читає та перевіряє наявний JSON-набір, замінює "unit": "осіб" на "unit": "тис. осіб",
  зберігає всі значення, порядок, повтори та метадані і записує новий файл через WriteNewFileExclusive.
  Прапорці:
    --input <шлях>       обов'язковий шлях до вхідного JSON-файлу
    --output <шлях>      обов'язковий шлях до нового вихідного JSON-файлу

Зауваження щодо безпеки й файлів:
  - Наявні файли ніколи не перезаписуються (створюються з забороною заміни).
  - Батьківські каталоги автоматично не створюються.
  - Порожні шляхи, зайві позиційні аргументи та несумісні прапорці відхиляються (код 2).
`,
		appName, appName, appName, appName, appName,
		analyzer.MinCount, analyzer.MaxCount, analyzer.MinPopulation, analyzer.MaxPopulation,
		analyzer.MinCount, analyzer.MaxCount,
		defaultOfflineIn, defaultOfflineIn,
	)
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	mode := fs.String("mode", "online", "режим роботи: online або offline")
	subject := fs.String("subject", "", "назва країни або регіону")
	count := fs.Int("count", 0, "кількість значень у вибірці")
	seed := fs.Int64("seed", 0, "seed генератора")
	hasSeed := false
	savePath := fs.String("save", "", "шлях до нового JSON-файлу")
	inputPath := fs.String("input", defaultOfflineIn, "шлях до вхідного JSON-файлу для offline")
	reportPath := fs.String("report", "", "шлях до нового HTML-звіту")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "помилка CLI: зайві позиційні аргументи не підтримуються")
		return 2
	}

	visited := map[string]bool{}
	fs.Visit(func(f *flag.Flag) {
		visited[f.Name] = true
	})
	hasSeed = visited["seed"]

	if visited["save"] && strings.TrimSpace(*savePath) == "" {
		fmt.Fprintln(stderr, "помилка CLI: шлях --save не може бути порожнім")
		return 2
	}
	if visited["input"] && strings.TrimSpace(*inputPath) == "" {
		fmt.Fprintln(stderr, "помилка CLI: шлях --input не може бути порожнім")
		return 2
	}
	if visited["report"] && strings.TrimSpace(*reportPath) == "" {
		fmt.Fprintln(stderr, "помилка CLI: шлях --report не може бути порожнім")
		return 2
	}
	if visited["save"] && visited["report"] {
		if err := analyzer.EnsureDistinctOutputPaths(*savePath, *reportPath); err != nil {
			fmt.Fprintf(stderr, "помилка CLI: %v\n", err)
			return 2
		}
	}

	var currentMode string
	if !visited["mode"] {
		currentMode = "online"
	} else {
		currentMode = strings.TrimSpace(*mode)
	}

	var (
		series analyzer.PopulationSeries
		doc    analyzer.DatasetDocument
		err    error
	)

	now := time.Now()

	switch currentMode {
	case "online":
		if visited["input"] {
			fmt.Fprintln(stderr, "помилка CLI: прапорець --input заборонено в режимі online")
			return 2
		}
		if !visited["subject"] {
			fmt.Fprintln(stderr, "помилка CLI: прапорець --subject є обов'язковим у режимі online")
			return 2
		}
		if !visited["count"] {
			fmt.Fprintln(stderr, "помилка CLI: прапорець --count є обов'язковим у режимі online")
			return 2
		}

		values, genErr := generateSampleValues(*count, *seed, hasSeed)
		if genErr != nil {
			fmt.Fprintf(stderr, "помилка генератора: %v\n", genErr)
			return 1
		}

		series, err = analyzer.NewPopulationSeries(*subject, values)
		if err != nil {
			fmt.Fprintf(stderr, "помилка даних: %v\n", err)
			return 1
		}

		var seedPtr *int64
		if hasSeed {
			v := *seed
			seedPtr = &v
		}
		doc = analyzer.BuildDatasetDocument(series, now, seedPtr)

	case "offline":
		for _, forbidden := range []string{"count", "subject", "seed", "save"} {
			if visited[forbidden] {
				fmt.Fprintf(stderr, "помилка CLI: прапорець --%s заборонено в режимі offline\n", forbidden)
				return 2
			}
		}

		raw, readErr := analyzer.ReadFileLimited(*inputPath)
		if readErr != nil {
			fmt.Fprintf(stderr, "помилка читання: %v\n", readErr)
			return 1
		}

		doc, err = analyzer.ParseDatasetJSON(strings.NewReader(string(raw)))
		if err != nil {
			fmt.Fprintf(stderr, "помилка даних: %v\n", err)
			return 1
		}

		series, err = doc.ToSeries()
		if err != nil {
			fmt.Fprintf(stderr, "помилка даних: %v\n", err)
			return 1
		}

	default:
		fmt.Fprintf(stderr, "помилка CLI: невідомий режим %q (очікується online або offline)\n", *mode)
		return 2
	}

	report := series.Analyze()

	var jsonBytes []byte
	if visited["save"] {
		jsonBytes, err = analyzer.MarshalDatasetJSON(doc)
		if err != nil {
			fmt.Fprintf(stderr, "помилка даних: %v\n", err)
			return 1
		}
	}

	var htmlBytes []byte
	if visited["report"] {
		tmplBytes, tmplErr := analyzer.ReadFileLimited(analyzer.DefaultTemplatePath)
		if tmplErr != nil {
			fmt.Fprintf(stderr, "помилка шаблону: %v\n", tmplErr)
			return 1
		}

		view, viewErr := analyzer.BuildHTMLReportView(doc, series, report, currentMode, now)
		if viewErr != nil {
			fmt.Fprintf(stderr, "помилка шаблону: %v\n", viewErr)
			return 1
		}

		htmlBytes, err = analyzer.RenderHTMLReportTemplate(string(tmplBytes), view)
		if err != nil {
			fmt.Fprintf(stderr, "помилка шаблону: %v\n", err)
			return 1
		}
	}

	printAnalysis(stdout, series.Subject(), report)

	if visited["save"] {
		if writeErr := analyzer.WriteNewFileExclusive(*savePath, jsonBytes); writeErr != nil {
			fmt.Fprintf(stderr, "помилка запису: %v\n", writeErr)
			return 1
		}
		fmt.Fprintf(stdout, "JSON збережено: %s\n", *savePath)
	}

	if visited["report"] {
		if writeErr := analyzer.WriteNewFileExclusive(*reportPath, htmlBytes); writeErr != nil {
			if visited["save"] {
				fmt.Fprintf(stderr, "помилка запису: JSON вже збережено у %q, але не вдалося створити HTML-звіт: %v\n", *savePath, writeErr)
			} else {
				fmt.Fprintf(stderr, "помилка запису: %v\n", writeErr)
			}
			return 1
		}
		fmt.Fprintf(stdout, "HTML-звіт створено: %s\n", *reportPath)
	}

	return 0
}

func runMigrateUnit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("migrate-unit", flag.ContinueOnError)
	fs.SetOutput(stderr)

	inputPath := fs.String("input", "", "шлях до вхідного JSON-файлу")
	outputPath := fs.String("output", "", "шлях до нового вихідного JSON-файлу")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "помилка CLI: зайві позиційні аргументи не підтримуються")
		return 2
	}

	inClean := strings.TrimSpace(*inputPath)
	outClean := strings.TrimSpace(*outputPath)
	if inClean == "" {
		fmt.Fprintln(stderr, "помилка CLI: прапорець --input є обов'язковим і не може бути порожнім")
		return 2
	}
	if outClean == "" {
		fmt.Fprintln(stderr, "помилка CLI: прапорець --output є обов'язковим і не може бути порожнім")
		return 2
	}

	raw, readErr := analyzer.ReadFileLimited(inClean)
	if readErr != nil {
		fmt.Fprintf(stderr, "помилка читання: %v\n", readErr)
		return 1
	}

	doc, err := analyzer.ParseDatasetJSON(strings.NewReader(string(raw)))
	if err != nil {
		fmt.Fprintf(stderr, "помилка даних: %v\n", err)
		return 1
	}

	if _, seriesErr := doc.ToSeries(); seriesErr != nil {
		fmt.Fprintf(stderr, "помилка даних: %v\n", seriesErr)
		return 1
	}

	if strings.TrimSpace(doc.Unit) == "осіб" {
		doc.Unit = "тис. осіб"
	}

	jsonBytes, err := analyzer.MarshalDatasetJSON(doc)
	if err != nil {
		fmt.Fprintf(stderr, "помилка даних: %v\n", err)
		return 1
	}

	if writeErr := analyzer.WriteNewFileExclusive(outClean, jsonBytes); writeErr != nil {
		fmt.Fprintf(stderr, "помилка запису: %v\n", writeErr)
		return 1
	}

	fmt.Fprintf(stdout, "Оновлений JSON збережено: %s\n", outClean)
	return 0
}

func generateSampleValues(count int, seed int64, hasSeed bool) ([]int, error) {
	if count < analyzer.MinCount || count > analyzer.MaxCount {
		return nil, fmt.Errorf("кількість значень має бути в межах [%d..%d], отримано %d", analyzer.MinCount, analyzer.MaxCount, count)
	}

	var rng *rand.Rand
	if hasSeed {
		rng = rand.New(rand.NewSource(seed))
	} else {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	span := analyzer.MaxPopulation - analyzer.MinPopulation + 1
	values := make([]int, count)
	for i := 0; i < count; i++ {
		values[i] = analyzer.MinPopulation + rng.Intn(span)
	}
	return values, nil
}

func printAnalysis(w io.Writer, subject string, report analyzer.AnalysisReport) {
	fmt.Fprintf(w, "Subject: %s\n", subject)
	fmt.Fprintf(w, "Count: %d\n", report.Count)
	fmt.Fprintf(w, "Min: %d\n", report.Min)
	fmt.Fprintf(w, "Max: %d\n", report.Max)
	fmt.Fprintf(w, "Sum: %d\n", report.Sum)
	fmt.Fprintf(w, "Average: %.2f\n", report.Average)
	fmt.Fprintln(w, "Categories:")
	for _, cat := range report.Categories {
		fmt.Fprintf(w, "  - %s: %d\n", cat.Name, cat.Count)
	}
	fmt.Fprintln(w, "Duplicates:")
	if len(report.Duplicates) == 0 {
		fmt.Fprintln(w, "  none")
		return
	}
	for _, dup := range report.Duplicates {
		fmt.Fprintf(w, "  - %d: %d\n", dup.Value, dup.Count)
	}
}
