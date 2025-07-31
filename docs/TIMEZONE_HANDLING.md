# Timezone Handling - Детальная документация

## Обзор

Данный документ описывает стратегию обработки временных зон в Jira Day Tracking приложении. Поскольку Jira может работать с пользователями из разных временных зон, корректная обработка времени критически важна для точного отчета.

## Проблема

- Пользователи Jira могут находиться в разных временных зонах
- Worklog времена в API могут возвращаться в UTC или локальном времени
- Входная дата от пользователя указывается в локальном формате
- Необходимо корректно фильтровать worklogs по указанной дате

## Стратегия решения

### 1. Автоматическое определение timezone пользователя

**API Endpoint**: `/rest/api/3/myself`

**Пример ответа**:
```json
{
  "self": "https://your-domain.atlassian.net/rest/api/3/user?accountId=123456",
  "accountId": "123456:abcd-efgh",
  "emailAddress": "user@company.com",
  "displayName": "John Doe",
  "timeZone": "Europe/Moscow",
  "locale": "en_US"
}
```

### 2. Алгоритм обработки времени

```
1. Получить timezone пользователя через /rest/api/3/myself
2. Конвертировать входную дату в начало и конец дня в timezone пользователя
3. Конвертировать границы дня в UTC для JQL запроса
4. Выполнить поиск задач с UTC временными границами
5. Для каждого worklog проверить, попадает ли время в указанный день пользователя
```

### 3. Пример конвертации

**Входные данные**:
- Дата: `2023-12-01`
- Timezone пользователя: `Europe/Moscow` (UTC+3)

**Конвертация**:
```
Начало дня в Moscow: 2023-12-01 00:00:00 +03:00
Конец дня в Moscow:   2023-12-01 23:59:59 +03:00

В UTC:
Начало: 2023-11-30 21:00:00 UTC
Конец:  2023-12-01 20:59:59 UTC
```

**JQL запрос**:
```
project="PROJECT" AND updated >= "2023-11-30 21:00" AND updated <= "2023-12-01 21:00"
```

## Реализация

### 1. Структуры данных

```go
type UserInfo struct {
    AccountID    string `json:"accountId"`
    EmailAddress string `json:"emailAddress"`
    DisplayName  string `json:"displayName"`
    TimeZone     string `json:"timeZone"`
    Locale       string `json:"locale"`
}

type TimezoneHandler struct {
    userTimezone *time.Location
    fallbackUTC  bool
}
```

### 2. Основные методы

```go
// Получение информации о пользователе
func (c *Client) GetUserInfo() (*UserInfo, error)

// Инициализация timezone handler
func NewTimezoneHandler(timezone string) (*TimezoneHandler, error)

// Конвертация даты в границы дня в timezone пользователя
func (th *TimezoneHandler) GetDayBounds(date string) (start, end time.Time, error)

// Проверка, попадает ли worklog в указанный день
func (th *TimezoneHandler) IsWorklogInDay(worklogTime time.Time, date string) bool

// Форматирование времени для JQL
func (th *TimezoneHandler) FormatForJQL(t time.Time) string
```

### 3. Обработка ошибок

```go
// Fallback к UTC при ошибке
func (c *Client) GetUserTimezoneWithFallback() string {
    userInfo, err := c.GetUserInfo()
    if err != nil {
        log.Printf("Warning: Could not determine user timezone, using UTC: %v", err)
        return "UTC"
    }
    
    if userInfo.TimeZone == "" {
        log.Printf("Warning: User timezone not set, using UTC")
        return "UTC"
    }
    
    // Валидация timezone
    _, err = time.LoadLocation(userInfo.TimeZone)
    if err != nil {
        log.Printf("Warning: Invalid timezone '%s', using UTC: %v", userInfo.TimeZone, err)
        return "UTC"
    }
    
    return userInfo.TimeZone
}
```

## Возможные сценарии

### 1. Успешное определение timezone

```
Input: --date 2023-12-01
User timezone: Europe/Moscow

1. API call: GET /rest/api/3/myself
2. Extract timezone: "Europe/Moscow"
3. Convert date bounds: 
   Start: 2023-11-30 21:00:00 UTC
   End: 2023-12-01 20:59:59 UTC
4. JQL: project="PROJ" AND updated >= "2023-11-30 21:00" AND updated <= "2023-12-01 21:00"
5. Filter worklogs by Moscow timezone day bounds
```

### 2. Ошибка получения timezone

```
Input: --date 2023-12-01
Error: 401 Unauthorized on /rest/api/3/myself

1. Log warning: "Could not determine user timezone, using UTC"
2. Use UTC timezone
3. Convert date bounds in UTC:
   Start: 2023-12-01 00:00:00 UTC
   End: 2023-12-01 23:59:59 UTC
4. Continue with UTC processing
```

### 3. Некорректный timezone в профиле

```
Input: --date 2023-12-01
User timezone: "Invalid/Timezone"

1. API call successful
2. Validation fails: time.LoadLocation("Invalid/Timezone") returns error
3. Log warning: "Invalid timezone 'Invalid/Timezone', using UTC"
4. Fallback to UTC processing
```

## Тестирование

### Unit тесты

```go
func TestTimezoneHandler_GetDayBounds(t *testing.T) {
    tests := []struct {
        name     string
        timezone string
        date     string
        wantStart string
        wantEnd   string
    }{
        {
            name:     "Moscow timezone",
            timezone: "Europe/Moscow",
            date:     "2023-12-01",
            wantStart: "2023-11-30T21:00:00Z",
            wantEnd:   "2023-12-01T20:59:59Z",
        },
        {
            name:     "UTC timezone",
            timezone: "UTC",
            date:     "2023-12-01", 
            wantStart: "2023-12-01T00:00:00Z",
            wantEnd:   "2023-12-01T23:59:59Z",
        },
    }
}

func TestClient_GetUserTimezoneWithFallback(t *testing.T) {
    tests := []struct {
        name          string
        mockResponse  string
        mockError     error
        expectedTZ    string
        expectWarning bool
    }{
        {
            name: "successful timezone",
            mockResponse: `{"timeZone": "Europe/Moscow"}`,
            expectedTZ: "Europe/Moscow",
        },
        {
            name: "API error fallback",
            mockError: errors.New("API error"),
            expectedTZ: "UTC",
            expectWarning: true,
        },
    }
}
```

### Integration тесты

```go
func TestTimezoneIntegration(t *testing.T) {
    // Test with real Jira API
    client := NewClient(testConfig)
    
    // Test timezone detection
    userInfo, err := client.GetUserInfo()
    require.NoError(t, err)
    assert.NotEmpty(t, userInfo.TimeZone)
    
    // Test timezone conversion
    handler, err := NewTimezoneHandler(userInfo.TimeZone)
    require.NoError(t, err)
    
    start, end, err := handler.GetDayBounds("2023-12-01")
    require.NoError(t, err)
    
    // Verify bounds are correct for timezone
    assert.True(t, start.Before(end))
    assert.Equal(t, 24*time.Hour-time.Second, end.Sub(start))
}
```

## Производительность

### Оптимизация

1. **Единственный вызов**: Timezone определяется один раз в начале выполнения
2. **Кеширование**: Location объект кешируется для повторного использования
3. **Batch processing**: Все worklogs обрабатываются с одним timezone handler

### Метрики

- Дополнительное время на API вызов: ~200-500ms
- Memory overhead: ~1KB для timezone data
- CPU overhead: Minimal для timezone conversion

## Особенности Jira API

### Worklog времена

Jira API возвращает worklog времена в формате:
```json
{
  "started": "2023-12-01T10:30:00.000+0300",
  "timeSpentSeconds": 7200
}
```

Время уже содержит timezone offset, поэтому:
1. Парсим время с timezone информацией
2. Конвертируем в timezone пользователя для проверки дня
3. Сравниваем с границами дня

### JQL особенности

JQL принимает время в различных форматах:
- `"2023-12-01"` - начало дня в instance timezone
- `"2023-12-01 10:30"` - конкретное время в instance timezone  
- `"2023-12-01T10:30:00.000Z"` - UTC время

Мы используем UTC формат для точности.

## Отладка

### Логирование

```go
// Debug информация при включенном debug режиме
log.Printf("User timezone: %s", userTimezone)
log.Printf("Input date: %s", inputDate)
log.Printf("Day bounds UTC: %s - %s", startUTC, endUTC)
log.Printf("JQL query: %s", jqlQuery)
log.Printf("Found %d worklogs for filtering", len(worklogs))
```

### Troubleshooting

**Проблема**: Не найдены worklogs, хотя они есть в Jira UI

**Решение**:
1. Проверить timezone пользователя в Jira профиле
2. Сравнить время worklog в API ответе
3. Проверить границы дня в логах
4. Убедиться в корректности JQL запроса

**Проблема**: Найдены лишние worklogs из соседних дней

**Решение**:
1. Проверить точность границ дня
2. Убедиться в корректной конвертации timezone
3. Проверить фильтрацию worklog по дню

## Заключение

Данная стратегия обеспечивает:
- Автоматическое определение timezone пользователя
- Корректную фильтрацию worklogs по дню
- Graceful fallback к UTC при ошибках
- Минимальный performance overhead
- Полное тестовое покрытие