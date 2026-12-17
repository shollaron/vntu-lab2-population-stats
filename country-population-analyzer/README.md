# Country Population Analyzer

CLI-утиліта на Go для аналізу вибірок чисельності населення країн або регіонів у діапазоні `500..100000` (кількість значень у вибірці: `5..100`)[cite: 16, 17]. Проєкт розвиває наскрізну роботу попередніх лабораторних робіт: додає режими `online` та `offline`, збереження первинних даних у JSON із повторним перерахунком статистики та формування самодостатнього HTML-звіту через `html/template`[cite: 15, 16, 18].

## Структура проєкту

```text
country-population-analyzer/
├── go.mod
├── main.go
├── report.tmpl.html
├── README.md
└── analyzer/
    ├── analyzer.go
    ├── analyzer_test.go
    ├── dataset_io.go
    ├── html_report.go
    └── lab4_test.go
```

## Режими роботи та CLI-контракт

Підкоманди: `help`, `version`, `analyze`[cite: 16].

### Режим `online` (типовий, якщо `--mode` не вказано)

Генерує вибірку значень, виконує аналіз і за потреби зберігає JSON та/або HTML-звіт[cite: 16]:

```powershell
go run . analyze --count 10 --subject "Вінниця" --seed 42
go run . analyze --mode online --count 10 --subject "Вінниця" --seed 42 --save dataset.json
go run . analyze --mode online --count 10 --subject "Вінниця" --seed 42 --report report-online.html
go run . analyze --mode online --count 10 --subject "Вінниця" --seed 42 --save dataset.json --report report-online.html
```

Дозволені прапорці в `online`:
- `--mode online` — режим генерації (типовий)[cite: 16]
- `--subject <назва>` — обов'язкова непорожня назва предмета аналізу[cite: 16]
- `--count <число>` — обов'язкова кількість значень (`5..100`)[cite: 16]
- `--seed <число>` — необов'язковий seed генератора[cite: 16]
- `--save <шлях>` — шлях до нового JSON-файлу (перезапис наявного файлу заборонено)[cite: 16]
- `--report <шлях>` — шлях до нового HTML-файлу (перезапис наявного файлу заборонено)[cite: 16]

Прапорець `--input` у режимі `online` заборонений (повертається код виходу `2`)[cite: 16].

### Режим `offline`

Читає збережений JSON-набір (типово `dataset.json` від поточного робочого каталогу) **без виклику генератора**, заново перевіряє дані, повторно обчислює статистику і за потреби формує HTML-звіт[cite: 15, 16, 17]:

```powershell
go run . analyze --mode offline
go run . analyze --mode offline --input dataset.json --report report-offline.html
```

Дозволені прапорці в `offline`:
- `--mode offline` — режим завантаження з JSON-файлу[cite: 16]
- `--input <шлях>` — шлях до вхідного JSON-файлу (типово `dataset.json`)[cite: 16]
- `--report <шлях>` — шлях до нового HTML-файлу[cite: 16]

Прапорці `--count`, `--subject`, `--seed` і `--save` у режимі `offline` заборонені (код `2`)[cite: 16].

## JSON-контракт (`dataset.json`)

У JSON зберігаються **первинні дані** та метадані отримання (а не готові похідні показники)[cite: 17]:

- `schema_version` (`int`) — версія схеми (`1`)[cite: 17]
- `variant` (`string`) — ідентифікатор варіанта (`"country-population-analyzer"`)[cite: 17]
- `subject` (`string`) — непорожня назва предмета аналізу[cite: 17]
- `unit` (`string`) — одиниці вимірювання (`"осіб"`)[cite: 17]
- `source` (`string`) — походження набору (`"generator"`; зберігається без змін і в `offline`)[cite: 17]
- `collected_at` (`string`) — час отримання набору у форматі RFC 3339 із часовим поясом (не змінюється при офлайн-аналізі і не замінює час створення звіту)[cite: 17]
- `seed` (`*int64`, опціонально) — значення `seed`, якщо його було передано[cite: 17]
- `values` (`[]int`) — первинні значення у вихідному порядку зі збереженням повторів[cite: 17]

Правила читання та валідації JSON:
- ліміт читання `1 МіБ` (`1048576` байтів) із перевіркою фактично прочитаних байтів[cite: 17];
- сувора перевірка полів (`DisallowUnknownFields`), один JSON-документ у потоці (після нього — лише пробіли)[cite: 17];
- перевірка схеми, варіанта, непорожнього `subject`/`unit`, формату RFC 3339 для `collected_at`, кількості `5..100` та діапазону значень `500..100000`[cite: 17].

## HTML-звіт і безпека файлів

- Шаблон `report.tmpl.html` рендериться через стандартний `html/template` з опцією `missingkey=error` та вбудованим CSS (`<style>`) — звіт можна відкрити локально без мережі й сервера[cite: 18, 20].
- Недовірені текстові поля автоматично екрануються контекстно (не перетворюються на `template.HTML` і не виконуються як розмітка чи скрипт)[cite: 18, 19].
- Наявні файли не перезаписуються: створення виконується через `os.O_CREATE | os.O_EXCL` після повної підготовки даних/буфера в пам'яті; батьківські каталоги автоматично не створюються[cite: 17, 20].
- Якщо одночасно задано `--save` і `--report`, заборонено збіг шляхів, а запис виконується спочатку в JSON, потім у HTML (якщо JSON записано, а HTML не вдалося — повертається код `1` із явним повідомленням про вже створений JSON)[cite: 17].

## Команди перевірки та збірки

```powershell
gofmt -l .
go test -v ./...
go vet ./...
go build -o analyzer.exe .
.\analyzer.exe analyze --mode offline --input dataset.json
$LASTEXITCODE
```
