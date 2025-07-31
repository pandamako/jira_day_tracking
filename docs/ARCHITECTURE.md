# Jira Day Tracking - Архитектура системы

## Обзор

Go CLI приложение для получения данных о времени, залогированном через Time Tracking в Jira Cloud за конкретный день по указанному проекту. Приложение выводит суммарную статистику по всем пользователям с возможностью детального просмотра по задачам. Результаты сортируются по email пользователей, время отображается в формате "8h 30m".

## Основные требования

- **Входные параметры**: API ключ, email, проект, дата, base URL
- **Вывод**: Статистика по времени для всех пользователей проекта
- **Режимы**: Краткий (по умолчанию) и детальный (с флагом --detailed)
- **Форматы**: Table (по умолчанию) и JSON

## Архитектура системы

### Структура проекта

```
jira_day_tracking/
├── cmd/
│   └── main.go                 # Точка входа, CLI интерфейс
├── internal/
│   ├── jira/
│   │   ├── client.go          # HTTP клиент для Jira API
│   │   ├── models.go          # Структуры данных Jira
│   │   └── service.go         # Бизнес-логика получения данных
│   ├── config/
│   │   └── config.go          # Конфигурация приложения
│   └── formatter/
│       ├── table.go           # Табличное форматирование
│       └── json.go            # JSON форматирование
├── pkg/
│   └── types/
│       └── domain.go          # Доменные типы данных
├── tests/
│   ├── unit/                  # Unit тесты
│   ├── integration/           # Integration тесты
│   └── fixtures/              # Тестовые данные
├── docs/
│   ├── ARCHITECTURE.md        # Данный файл
│   ├── WORK_PLAN.md          # План работ
│   ├── JIRA_API_SETUP.md     # Настройка API
│   └── USAGE.md              # Примеры использования
├── go.mod
├── go.sum
├── .env.example
├── Makefile
└── README.md
```

## Компоненты системы

### 1. CLI Interface (cmd/main.go)

**Ответственность**: Парсинг аргументов командной строки, валидация входных данных, координация работы компонентов.

**Параметры**:
- `--api-key, -k`: Jira API Token (обязательный)
- `--email, -e`: Email для аутентификации (обязательный)
- `--project, -p`: Ключ проекта (обязательный)
- `--date, -d`: Дата в формате YYYY-MM-DD (обязательный)
- `--base-url, -u`: Base URL Jira instance (обязательный)
- `--detailed`: Детальный вывод по задачам (опциональный)
- `--format, -f`: Формат вывода - table/json (по умолчанию: table)

### 2. Jira Client (internal/jira/client.go)

**Ответственность**: Взаимодействие с Jira REST API.

**Основные методы**:
- `GetUserInfo()`: Получение информации о пользователе (включая timezone)
- `SearchIssues(project, date)`: Поиск задач проекта за дату
- `GetWorklog(issueKey)`: Получение worklog для задачи
- `makeRequest(endpoint)`: Базовый HTTP запрос с аутентификацией и retry логикой

**Аутентификация**: Basic Auth (email + API token)
**Retry логика**: Экспоненциальный backoff для rate limits и серверных ошибок
**Timezone handling**: Автоматическое определение timezone пользователя через API

### 3. Business Logic (internal/jira/service.go)

**Ответственность**: Бизнес-логика обработки данных.

**Основные методы**:
- `GetProjectTimeTracking(project, date)`: Основной метод получения данных
- `getUserTimezone()`: Получение timezone пользователя
- `convertDateToUserTimezone()`: Конвертация даты в timezone пользователя
- `aggregateUserTime()`: Агрегация времени по пользователям
- `filterWorklogsByDate()`: Фильтрация worklog по дате с учетом timezone
- `sortUsersByEmail()`: Сортировка пользователей по email
- `formatTime()`: Форматирование времени в формат "8h 30m"

### 4. Data Models (internal/jira/models.go)

**Основные структуры**:

```go
type JiraConfig struct {
    BaseURL  string
    APIKey   string
    Email    string
    Timezone string  // Автоматически определяется через API
}

type UserTimeEntry struct {
    UserName     string
    Email        string
    TotalSeconds int
    TotalTime    string      // Формат: "8h 30m"
    Issues       []IssueTime // Только для детального режима
}

type ProjectSummary struct {
    Project     string
    Date        string
    Users       []UserTimeEntry  // Отсортированы по Email
    TotalTime   string          // Формат: "8h 30m"
    TotalIssues int
}
```

### 5. Output Formatters (internal/formatter/)

**table.go**: Табличный вывод с использованием tablewriter
**json.go**: JSON вывод для программной обработки

## Алгоритм работы

1. **Инициализация**
   - Парсинг CLI параметров
   - Валидация входных данных
   - Создание Jira клиента

2. **Определение timezone**
   - Получение информации о пользователе через `/rest/api/3/myself`
   - Извлечение timezone пользователя
   - Конвертация входной даты в timezone пользователя

3. **Получение данных**
   - Поиск задач проекта, обновленных в указанную дату
   - Для каждой задачи получение worklog
   - Фильтрация worklog по указанной дате с учетом timezone

4. **Обработка данных**
   - Агрегация времени по пользователям
   - Сортировка пользователей по email
   - Форматирование времени в "8h 30m"
   - Группировка по задачам (для детального режима)
   - Расчет общей статистики

5. **Вывод результатов**
   - Форматирование согласно выбранному режиму
   - Вывод в консоль или сообщения об ошибках

## Используемые Jira API endpoints

- `/rest/api/3/myself`: Получение информации о текущем пользователе (timezone)
- `/rest/api/3/search`: Поиск задач с JQL запросом
- `/rest/api/3/issue/{issueKey}/worklog`: Получение worklog задачи

## JQL запрос

```
project="{PROJECT}" AND updated >= "{DATE}" AND updated < "{DATE+1}"
```

## Примеры вывода

### Краткий режим (по умолчанию)
```
Project: BACKEND | Date: 2023-12-01 | Total Issues: 15

USER                    EMAIL                   TOTAL TIME
John Doe               john.doe@company.com     8h 30m
Jane Smith             jane.smith@company.com   6h 15m  
Bob Johnson            bob.johnson@company.com  7h 45m

TOTAL PROJECT TIME: 22h 30m
```

### Детальный режим (--detailed)
```
Project: BACKEND | Date: 2023-12-01 | Total Issues: 15

=== John Doe (john.doe@company.com) - Total: 8h 30m ===
BACKEND-123  Fix authentication bug     2h 15m
BACKEND-124  Update documentation       1h 45m  
BACKEND-125  Code review                4h 30m

=== Jane Smith (jane.smith@company.com) - Total: 6h 15m ===
BACKEND-126  Database optimization      3h 30m
BACKEND-127  API endpoint refactor      2h 45m

TOTAL PROJECT TIME: 22h 30m
```

## Обработка ошибок

### Сообщения об ошибках
- **Нет доступа/проект не существует**: "Error: Project '{project}' not found or access denied"
- **Нет worklogs за дату**: "No time logged for project '{project}' on {date}"
- **Rate limit**: Выполняется 5 экспоненциальных повторов, затем "Error: Jira API rate limit exceeded. Please try again later"
- **Ошибка получения timezone**: "Warning: Could not determine user timezone, using UTC"
- **API ошибки**: HTTP статус коды с описательными сообщениями
- **Валидация данных**: Проверка формата даты, обязательных параметров
- **Аутентификация**: "Error: Invalid credentials. Please check your API key and email"
- **Сетевые ошибки**: "Error: Unable to connect to Jira instance"

### Retry логика
- **Rate limiting (429)**: Экспоненциальный backoff - 1s, 2s, 4s, 8s, 16s
- **Временные ошибки (5xx)**: Аналогичная retry логика
- **Другие ошибки**: Немедленный выход с сообщением

## Безопасность

- API токен передается через Basic Auth
- Нет хранения credentials в коде
- Поддержка переменных окружения
- Валидация входных параметров

## Производительность

- **Rate Limiting**: Экспоненциальный backoff при превышении лимитов
- **Таймауты**: HTTP таймауты 30 секунд
- **Sequential processing**: Последовательная обработка запросов worklog
- **Ограничения**: Приложение оптимизировано для проектов среднего размера

## Расширяемость

- Модульная архитектура для добавления новых форматов вывода
- Интерфейсы для замены Jira клиента
- Конфигурируемые параметры
- Поддержка плагинов форматирования

## Зависимости

- `github.com/spf13/cobra`: CLI framework
- `github.com/olekukonko/tablewriter`: Табличный вывод
- Стандартные библиотеки Go для HTTP, JSON, time

## Логирование

- **Уровень**: Только ошибки
- **Вывод**: Stderr для ошибок, Stdout для результатов
- **Формат**: Простые текстовые сообщения