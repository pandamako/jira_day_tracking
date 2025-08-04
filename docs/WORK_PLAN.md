# Jira Day Tracking - План работ

## Обзор проекта

Разработка Go CLI приложения для получения статистики времени из Jira Cloud API за указанный день по проекту.

## Этапы разработки

### Этап 1: Подготовка и настройка проекта
**Время: 1-2 дня**

#### 1.1 Инициализация проекта (2 часа) ✅
- [x] Создание структуры директорий
- [x] Инициализация Go модуля
- [x] Настройка go.mod с зависимостями
- [x] Создание базового README.md
- [x] Настройка .gitignore

**Зависимости**: Основные Go библиотеки
- `github.com/spf13/cobra` - CLI framework
- `github.com/olekukonko/tablewriter` - табличный вывод
- `github.com/stretchr/testify` - тестирование

#### 1.2 Документация (2 часа) ✅
- [x] Создание JIRA_API_SETUP.md
- [x] Создание USAGE.md с примерами
- [x] Создание .env.example
- [x] Обновление README.md

#### 1.3 Настройка среды разработки (1 час) ✅
- [x] Настройка Makefile
- [ ] Настройка линтеров (golangci-lint)
- [ ] Настройка pre-commit hooks

### Этап 2: Базовая архитектура ✅
**Время: 2-3 дня**

#### 2.1 Доменные модели (3 часа) ✅
- [x] pkg/types/domain.go - базовые типы данных
- [x] internal/jira/models.go - Jira API модели
- [x] Валидация структур данных
- [x] Unit тесты для моделей

#### 2.2 Конфигурация (1 час) ✅
- [x] internal/config/config.go
- [x] Валидация CLI параметров
- [x] Unit тесты для конфигурации

#### 2.3 CLI интерфейс (4 часа) ✅
- [x] cmd/main.go - базовая структура
- [x] Определение команд и флагов
- [x] Валидация входных параметров
- [x] Help и usage сообщения
- [x] Unit тесты CLI

### Этап 3: Jira API интеграция
**Время: 3-4 дня**

#### 3.1 HTTP клиент (5 часов) ✅
- [x] internal/jira/client.go
- [x] Basic Auth аутентификация
- [x] Обработка HTTP ошибок
- [x] Экспоненциальный backoff для rate limits (5 попыток)
- [x] Retry логика для временных ошибок
- [x] Unit тесты с mock HTTP

#### 3.2 Jira API методы (5 часов) ✅
- [x] GetUserInfo() - получение информации о пользователе и timezone
- [x] SearchIssues() - поиск задач
- [x] GetIssueWorklogs() - получение worklog
- [x] GetJiraConfiguration() - получение конфигурации Jira
- [x] Парсинг JSON ответов с кастомным JiraTime типом
- [x] Утилиты: ValidateProjectKey, ParseTimeSpent, FormatDuration
- [x] Пагинация: GetAllIssueWorklogs, SearchAllIssues
- [x] Unit тесты API методов

### Этап 4: Бизнес логика ✅
**Время: 2-3 дня**

#### 4.1 Основной сервис (6 часов) ✅
- [x] internal/jira/service.go
- [x] GetProjectTimeTracking() - основной метод
- [x] getUserTimezone() - получение timezone пользователя с fallback
- [x] convertDateToUserTimezone() - конвертация даты в timezone
- [x] Агрегация данных по пользователям
- [x] Фильтрация по дате с учетом timezone
- [x] Сортировка пользователей по email
- [x] Группировка по задачам
- [x] GetTimeTrackingSummary() и GetDetailedTimeTracking() методы
- [x] FilterUsersByEmailPattern() для фильтрации
- [x] Unit тесты сервиса с mock API

#### 4.2 Обработка данных (4 часа) ✅
- [x] internal/jira/data_processor.go
- [x] Форматирование времени в формат "8h 30m"
- [x] Обработка timezone конвертации
- [x] Расчет статистики (UserStatistics)
- [x] Обработка edge cases и валидация
- [x] Сообщения для пустых данных
- [x] Fallback к UTC при ошибке получения timezone
- [x] Фильтрация и сортировка пользователей
- [x] Группировка пользователей по времени
- [x] Sanitization данных пользователей
- [x] Comprehensive unit тесты

### Этап 5: Форматирование вывода ✅
**Время: 2-3 дня**

#### 5.1 Табличный формат (4 часа) ✅
- [x] internal/formatter/table.go
- [x] Краткий режим вывода
- [x] Детальный режим вывода
- [x] Настройка колонок таблицы
- [x] Unit тесты форматирования

#### 5.2 JSON формат (2 часа) ✅
- [x] internal/formatter/json.go
- [x] Структурированный JSON вывод
- [x] Pretty printing
- [x] Unit тесты JSON

#### 5.3 Интерфейс форматирования (2 часа) ✅
- [x] Общий интерфейс Formatter
- [x] Фабрика форматеров
- [x] Расширяемость для новых форматов

### Этап 6: Обработка ошибок и логирование ✅
**Время: 1-2 дня**

#### 6.1 Error handling (4 часа) ✅
- [x] Кастомные типы ошибок
- [x] Обработка API ошибок с конкретными сообщениями
- [x] Сообщения для отсутствующих проектов
- [x] Сообщения для отсутствующих данных
- [x] Обработка ошибок получения timezone (fallback к UTC)
- [x] Валидация входных данных
- [x] Graceful degradation

#### 6.2 Логирование (1 час) ✅
- [x] Простое логирование только ошибок
- [x] Вывод в stderr для ошибок
- [x] Вывод в stdout для результатов

### Этап 7: Тестирование
**Время: 2-3 дня**

#### 7.1 Unit тесты (4 часа)
- [ ] Покрытие всех модулей > 80%
- [ ] Тесты с mock объектами
- [ ] Table-driven тесты
- [ ] Benchmark тесты

#### 7.2 Integration тесты (4 часа)
- [ ] End-to-end тесты
- [ ] Тесты с реальным API
- [ ] Тесты timezone handling
- [ ] Тесты различных сценариев
- [ ] Performance тесты

#### 7.3 CLI тесты (2 часа)
- [ ] Тесты всех команд и флагов
- [ ] Тесты валидации
- [ ] Тесты вывода

### Этап 8: Integration тесты (перенесено с Этапа 3.3)
**Время: 4 часа**

#### 8.1 Integration тесты (4 часа)
- [ ] Тесты с реальным Jira API
- [ ] Mock сервер для тестов
- [ ] Тестовые данные и fixtures
- [ ] CI/CD интеграция

### Этап 9: Оптимизация и финализация
**Время: 1-2 дня**

#### 9.1 Производительность (2 часа)
- [ ] Профилирование приложения
- [ ] Оптимизация API вызовов
- [ ] Memory optimization

#### 9.2 Документация (2 часа)
- [ ] Финальное обновление README
- [ ] Примеры использования
- [ ] Troubleshooting guide
- [ ] API reference

#### 9.3 Packaging (2 часа)
- [ ] Build scripts
- [ ] Cross-compilation
- [ ] Release pipeline
- [ ] Installation guide

## Тестирование

### Unit тесты
```
tests/unit/
├── jira/
│   ├── client_test.go
│   ├── models_test.go
│   └── service_test.go
├── config/
│   └── config_test.go
├── formatter/
│   ├── table_test.go
│   └── json_test.go
└── cmd/
    └── main_test.go
```

### Integration тесты
```
tests/integration/
├── jira_api_test.go      # Тесты с реальным API
├── mock_server_test.go   # Тесты с mock сервером
└── e2e_test.go          # End-to-end тесты
```

### Тестовые данные
```
tests/fixtures/
├── jira_responses/
│   ├── search_response.json
│   ├── worklog_response.json
│   └── error_responses.json
└── expected_outputs/
    ├── table_output.txt
    └── json_output.json
```

## Риски и зависимости

### Технические риски
- **Jira API изменения**: Возможные изменения в API Jira Cloud
- **Rate limiting**: Ограничения на количество запросов
- **Timezone handling**: Корректная обработка timezone пользователя через API
- **API dependency**: Дополнительный API вызов для получения timezone

### Митигация рисков
- Версионирование API запросов
- Экспоненциальный backoff с 5 попытками
- Fallback к UTC при ошибке получения timezone
- Кеширование timezone для повторных вызовов

### Внешние зависимости
- Доступность Jira Cloud API
- Валидные API credentials
- Сетевое соединение
- Go runtime environment

## Критерии готовности

### Definition of Done
- [ ] Все функциональные требования реализованы
- [ ] Unit тесты покрывают >80% кода
- [ ] Integration тесты проходят
- [ ] Документация актуальна и полная
- [ ] Code review пройден
- [ ] Performance тесты в пределах нормы
- [ ] Безопасность проверена

### Критерии качества
- [ ] Код соответствует Go best practices
- [ ] Линтеры проходят без ошибок
- [ ] Обработка ошибок корректна
- [ ] Логирование информативно
- [ ] CLI UX интуитивен

## Временные оценки

| Этап | Время | Приоритет |
|------|-------|-----------|
| 1. Подготовка | 1-2 дня | Высокий |
| 2. Базовая архитектура | 2 дня | Высокий |
| 3. Jira API интеграция | 3 дня | Высокий |
| 4. Бизнес логика | 3 дня | Высокий |
| 5. Форматирование | 2-3 дня | Средний |
| 6. Ошибки и логи | 2 дня | Высокий |
| 7. Тестирование | 2-3 дня | Высокий |
| 8. Integration тесты | 4 часа | Средний |
| 9. Финализация | 1-2 дня | Низкий |

**Общее время: 16-20 дней** (без изменений)

## Команды для разработки

### Основные команды
```bash
# Запуск тестов
make test

# Запуск линтеров
make lint

# Сборка приложения
make build

# Запуск всех проверок
make ci

# Генерация документации
make docs
```

### Пример разработки
```bash
# 1. Создание feature branch
git checkout -b feature/jira-client

# 2. Разработка с TDD
go test ./internal/jira/...
go build ./cmd/...

# 3. Проверка качества
make lint
make test

# 4. Commit и push
git commit -m "feat: implement jira API client"
git push origin feature/jira-client
```
