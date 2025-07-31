# Jira Day Tracking - Стратегия тестирования

## Обзор

Данный документ описывает стратегию тестирования для CLI приложения получения статистики времени из Jira Cloud. Стратегия включает различные уровни тестирования, инструменты и подходы для обеспечения качества кода. Приложение использует формат времени "8h 30m", сортировку по email и обработку ошибок с retry логикой.

## Пирамида тестирования

```
    /\
   /  \     E2E Tests (5%)
  /____\
 /      \   Integration Tests (15%)  
/________\
\        /  Unit Tests (80%)
 \______/
```

## Типы тестов

### 1. Unit Tests (80% покрытия)

**Цель**: Тестирование отдельных компонентов в изоляции

**Покрытие**:
- Все публичные методы и функции
- Бизнес-логика и алгоритмы
- Обработка ошибок
- Edge cases и граничные условия

**Инструменты**:
- `testing` (стандартная библиотека Go)
- `github.com/stretchr/testify/assert`
- `github.com/stretchr/testify/mock`
- `github.com/stretchr/testify/suite`

**Структура**:
```
tests/unit/
├── jira/
│   ├── client_test.go        # HTTP клиент тесты
│   ├── models_test.go        # Валидация моделей
│   ├── service_test.go       # Бизнес-логика
│   ├── timezone_test.go      # Тесты timezone handling
│   └── mocks/
│       ├── client_mock.go
│       └── service_mock.go
├── config/
│   └── config_test.go        # Конфигурация
├── formatter/
│   ├── table_test.go         # Табличное форматирование
│   └── json_test.go          # JSON форматирование
└── cmd/
    └── cli_test.go           # CLI логика
```

**Пример unit теста**:
```go
func TestJiraClient_SearchIssues(t *testing.T) {
    tests := []struct {
        name           string
        project        string
        date          string
        mockResponse   string
        mockStatusCode int
        expectedIssues int
        expectError    bool
    }{
        {
            name:           "successful search",
            project:        "TEST",
            date:          "2023-12-01",
            mockResponse:   `{"issues":[{"key":"TEST-1"}],"total":1}`,
            mockStatusCode: 200,
            expectedIssues: 1,
            expectError:    false,
        },
        {
            name:           "API error",
            project:        "TEST",
            date:          "2023-12-01",
            mockStatusCode: 401,
            expectError:    true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

### 2. Integration Tests (15% покрытия)

**Цель**: Тестирование взаимодействия между компонентами

**Покрытие**:
- Jira API интеграция
- Полный flow обработки данных
- Взаимодействие с внешними сервисами

**Структура**:
```
tests/integration/
├── jira_api_test.go          # Реальный Jira API
├── mock_server_test.go       # Mock HTTP сервер
├── timezone_integration_test.go  # Тесты timezone через API
├── data_flow_test.go         # Полный поток данных
└── fixtures/
    ├── jira_responses/
    │   ├── search_success.json
    │   ├── worklog_success.json
    │   └── error_responses.json
    └── expected_outputs/
        ├── table_output.txt
        └── json_output.json
```

**Mock HTTP сервер для тестов**:
```go
func setupMockJiraServer(t *testing.T) *httptest.Server {
    return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        switch {
        case strings.Contains(r.URL.Path, "/myself"):
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusOK)
            json.NewEncoder(w).Encode(mockUserInfoResponse)
        case strings.Contains(r.URL.Path, "/search"):
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusOK)
            json.NewEncoder(w).Encode(mockSearchResponse)
        case strings.Contains(r.URL.Path, "/worklog"):
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusOK)
            json.NewEncoder(w).Encode(mockWorklogResponse)
        default:
            w.WriteHeader(http.StatusNotFound)
        }
    }))
}
```

### 3. E2E Tests (5% покрытия)

**Цель**: Тестирование полного сценария использования

**Покрытие**:
- Основные пользовательские сценарии
- CLI команды и их вывод
- Интеграция всех компонентов

**Структура**:
```
tests/e2e/
├── cli_test.go               # E2E CLI тесты
├── scenarios_test.go         # Пользовательские сценарии
└── helpers/
    ├── cli_runner.go         # Помощники для запуска CLI
    └── output_matcher.go     # Сравнение вывода
```

**Пример E2E теста**:
```go
func TestE2E_BasicTimeTracking(t *testing.T) {
    // Запуск CLI команды
    cmd := exec.Command("./jira-tracker",
        "--api-key", testAPIKey,
        "--email", testEmail,
        "--project", "TEST",
        "--date", "2023-12-01",
        "--base-url", mockServer.URL,
    )
    
    output, err := cmd.CombinedOutput()
    require.NoError(t, err)
    
    // Проверка вывода
    assert.Contains(t, string(output), "Project: TEST")
    assert.Contains(t, string(output), "Date: 2023-12-01")
    assert.Contains(t, string(output), "TOTAL PROJECT TIME:")
}
```

## Тестовые сценарии

### Функциональные тесты

#### 1. Успешные сценарии
- [ ] Получение данных для проекта с несколькими пользователями
- [ ] Краткий режим вывода (сортировка по email)
- [ ] Детальный режим вывода (--detailed)
- [ ] JSON формат вывода
- [ ] Форматирование времени в "8h 30m"
- [ ] Автоматическое определение timezone пользователя
- [ ] Конвертация даты в timezone пользователя
- [ ] Проект без worklogs - сообщение "No time logged"
- [ ] Дата без данных - соответствующее сообщение

#### 2. Граничные случаи
- [ ] Очень большой проект (100+ задач)
- [ ] Проект с одной задачей
- [ ] Пользователь с одним worklog
- [ ] Worklog продолжительностью 0 секунд
- [ ] Многочасовые worklogs (24+ часа)

#### 3. Ошибочные сценарии
- [ ] Неверный API ключ - сообщение "Invalid credentials"
- [ ] Несуществующий проект - сообщение "Project not found or access denied"
- [ ] Неверный формат даты - валидация входных данных
- [ ] Недоступный Jira instance - сообщение "Unable to connect"
- [ ] Rate limit exceeded - 5 экспоненциальных повторов, затем сообщение
- [ ] Ошибка получения timezone - fallback к UTC с warning
- [ ] Сетевые ошибки - соответствующие сообщения

### Тесты производительности

#### Benchmark тесты
```go
func BenchmarkJiraService_GetProjectTimeTracking(b *testing.B) {
    service := setupTestService()
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := service.GetProjectTimeTracking("TEST", "2023-12-01")
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

#### Нагрузочные тесты
- [ ] Обработка проектов среднего размера
- [ ] Memory usage при обработке данных
- [ ] Время отклика для обычных проектов
- [ ] Производительность retry логики

### Тесты безопасности

#### Валидация входных данных
- [ ] Валидация CLI параметров
- [ ] Проверка формата даты
- [ ] Валидация project key
- [ ] Credential exposure в выводе

#### Обработка секретов
- [ ] API ключи не логируются в ошибках
- [ ] Credentials не сохраняются
- [ ] Secure передача через Basic Auth

## Инструменты и библиотеки

### Основные инструменты
```go
// go.mod testing dependencies
require (
    github.com/stretchr/testify v1.8.4
    github.com/golang/mock v1.6.0
    github.com/jarcoal/httpmock v1.3.1
)
```

### Дополнительные инструменты
- **Coverage**: `go test -cover`
- **Race detection**: `go test -race`
- **Benchmarks**: `go test -bench=.`
- **Error logging**: Только stderr для ошибок

## Мocks и Test Doubles

### HTTP Client Mock
```go
type MockHTTPClient struct {
    mock.Mock
}

func (m *MockHTTPClient) Do(req *http.Request) (*http.Response, error) {
    args := m.Called(req)
    return args.Get(0).(*http.Response), args.Error(1)
}
```

### Jira Service Mock
```go
type MockJiraService struct {
    mock.Mock
}

func (m *MockJiraService) GetProjectTimeTracking(project, date string) ([]UserTimeEntry, error) {
    args := m.Called(project, date)
    return args.Get(0).([]UserTimeEntry), args.Error(1)
}
```

## Тестовые данные (Fixtures)

### Структура тестовых данных
```
tests/fixtures/
├── jira_responses/
│   ├── myself_success.json       # Успешный ответ /myself с timezone
│   ├── myself_no_timezone.json   # Ответ /myself без timezone
│   ├── search_empty.json         # Пустой результат поиска
│   ├── search_single.json        # Один результат
│   ├── search_multiple.json      # Множественные результаты
│   ├── worklog_empty.json        # Пустой worklog
│   ├── worklog_single.json       # Один worklog
│   ├── worklog_multiple.json     # Множественные worklogs
│   └── errors/
│       ├── 401_unauthorized.json
│       ├── 403_access_denied.json
│       ├── 404_not_found.json
│       ├── 429_rate_limit.json
│       └── 500_server_error.json
└── expected_outputs/
    ├── table_empty.txt           # "No time logged" сообщение
    ├── table_single_user.txt     # Один пользователь (формат "8h 30m")
    ├── table_multiple_users.txt  # Сортировка по email
    ├── table_detailed.txt        # Детальный режим
    ├── json_empty.json
    ├── json_multiple_users.json
    └── error_messages.txt        # Сообщения об ошибках
```

## Continuous Integration

### GitHub Actions пример
```yaml
name: Tests
on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    - uses: actions/setup-go@v3
      with:
        go-version: 1.21
    
    - name: Unit Tests
      run: |
        go test -v -race -coverprofile=coverage.out ./...
        go tool cover -html=coverage.out -o coverage.html
    
    - name: Integration Tests (Retry Logic)
      run: go test -v -tags=integration ./tests/integration/...
    
    - name: E2E Tests (Error Messages)
      run: |
        go build -o jira-tracker ./cmd/
        go test -v -tags=e2e ./tests/e2e/...
    
    - name: Upload Coverage
      uses: codecov/codecov-action@v3
      with:
        file: ./coverage.out
```

## Команды для запуска тестов

### Локальная разработка
```bash
# Все unit тесты
make test-unit

# Integration тесты
make test-integration

# E2E тесты (требует настроенного окружения)
# E2E тесты (требует настроенного окружения)
make test-e2e

# Все тесты
make test

# Тесты с покрытием
make test-coverage

# Benchmark тесты
make test-bench

# Тесты retry логики
make test-retry

# Тесты timezone handling
make test-timezone

# Тесты сообщений об ошибках
make test-errors
```

### Makefile пример
```makefile
.PHONY: test test-unit test-integration test-e2e test-coverage

test: test-unit test-integration

test-unit:
	go test -v -race ./internal/... ./pkg/... ./cmd/...

test-integration:
	go test -v -tags=integration ./tests/integration/...

test-e2e:
	go build -o bin/jira-tracker ./cmd/
	go test -v -tags=e2e ./tests/e2e/...

test-coverage:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	go tool cover -func=coverage.out

test-bench:
	go test -v -bench=. -benchmem ./...

test-retry:
	go test -v -run="TestRetry" ./...

test-timezone:
	go test -v -run="TestTimezone" ./...

test-errors:
	go test -v -run="TestError" ./...
```

## Критерии качества

### Покрытие кода
- **Минимальное покрытие**: 80%
- **Целевое покрытие**: 90%
- **Критический код**: 95%

### Метрики качества
- [ ] Все тесты проходят
- [ ] Покрытие кода > 80%
- [ ] Нет race conditions
- [ ] Performance в пределах нормы
- [ ] Нет memory leaks

### Code Review чеклист
- [ ] Тесты покрывают новую функциональность
- [ ] Тесты читаемы и понятны
- [ ] Используются подходящие test doubles
- [ ] Тестовые данные реалистичны
- [ ] Обработка ошибок протестирована
- [ ] Retry логика работает корректно
- [ ] Timezone handling протестирован
- [ ] Fallback к UTC при ошибке получения timezone
- [ ] Сообщения об ошибках информативны
- [ ] Форматирование времени "8h 30m" протестировано
- [ ] Сортировка по email работает