# Jira Day Tracking

Go CLI приложение для получения статистики времени, залогированного через Time Tracking в Jira Cloud за конкретный день по указанному проекту.

## Описание

Приложение подключается к Jira Cloud API и выводит суммарную статистику по времени для всех пользователей проекта за указанную дату. Поддерживает два режима вывода: краткий (по умолчанию) и детальный.

### Основные возможности

- ✅ Получение данных из Jira Cloud API
- ✅ Автоматическое определение timezone пользователя
- ✅ Суммарная статистика по всем пользователям проекта
- ✅ Детальный режим с разбивкой по задачам
- ✅ Форматирование времени в читаемом виде (8h 30m)
- ✅ Сортировка пользователей по email
- ✅ Обработка ошибок с retry логикой
- ✅ JSON и табличный вывод

## Установка

```bash
# Клонирование репозитория
git clone https://github.com/your-org/jira-day-tracking.git
cd jira-day-tracking

# Сборка приложения
go build -o jira-tracker ./cmd/

# Или установка
go install ./cmd/
```

## Использование

### Основные параметры

```bash
./jira-tracker \
  --api-key YOUR_API_TOKEN \
  --email your-email@company.com \
  --project PROJECT_KEY \
  --date 2023-12-01 \
  --base-url https://your-company.atlassian.net
```

### Параметры командной строки

| Параметр | Короткий | Описание | Обязательный |
|----------|----------|----------|--------------|
| `--api-key` | `-k` | Jira API Token | ✅ |
| `--email` | `-e` | Email для аутентификации | ✅ |
| `--project` | `-p` | Ключ проекта | ✅ |
| `--date` | `-d` | Дата в формате YYYY-MM-DD | ✅ |
| `--base-url` | `-u` | Base URL Jira instance | ✅ |
| `--detailed` | | Детальный вывод по задачам | ❌ |
| `--format` | `-f` | Формат вывода (table, json) | ❌ |

### Примеры использования

#### Краткий отчет
```bash
./jira-tracker \
  --api-key aTb4C8d2E... \
  --email john@company.com \
  --project BACKEND \
  --date 2023-12-01 \
  --base-url https://company.atlassian.net
```

**Вывод:**
```
Project: BACKEND | Date: 2023-12-01 | Total Issues: 8

USER                    EMAIL                   TOTAL TIME
Alice Smith            alice.smith@company.com  6h 45m
Bob Johnson            bob.johnson@company.com  8h 15m
John Doe               john.doe@company.com     7h 30m

TOTAL PROJECT TIME: 22h 30m
```

#### Детальный отчет
```bash
./jira-tracker \
  --api-key aTb4C8d2E... \
  --email john@company.com \
  --project BACKEND \
  --date 2023-12-01 \
  --base-url https://company.atlassian.net \
  --detailed
```

**Вывод:**
```
Project: BACKEND | Date: 2023-12-01 | Total Issues: 8

=== Alice Smith (alice.smith@company.com) - Total: 6h 45m ===
BACKEND-123  Fix authentication bug     2h 15m
BACKEND-124  Update documentation       4h 30m

=== Bob Johnson (bob.johnson@company.com) - Total: 8h 15m ===
BACKEND-125  Database optimization      3h 30m
BACKEND-126  API endpoint refactor      4h 45m

=== John Doe (john.doe@company.com) - Total: 7h 30m ===
BACKEND-127  Code review                5h 15m
BACKEND-128  Bug fixing                 2h 15m

TOTAL PROJECT TIME: 22h 30m
```

#### JSON формат
```bash
./jira-tracker \
  --api-key aTb4C8d2E... \
  --email john@company.com \
  --project BACKEND \
  --date 2023-12-01 \
  --base-url https://company.atlassian.net \
  --format json
```

## Настройка Jira API

### Получение API Token

1. Перейдите на https://id.atlassian.com/manage-profile/security/api-tokens
2. Войдите в свой аккаунт Atlassian
3. Нажмите "Create API token"
4. Введите описание токена (например: "CLI Time Tracking Tool")
5. Скопируйте токен (он больше не будет показан!)

### Определение Base URL

Ваш Base URL имеет формат: `https://your-domain.atlassian.net`

### Тестирование доступа

```bash
curl -u your-email@company.com:your-api-token \
  https://your-domain.atlassian.net/rest/api/3/myself
```

Подробная инструкция: [docs/JIRA_API_SETUP.md](docs/JIRA_API_SETUP.md)

## Особенности

### Timezone Handling

Приложение автоматически определяет временную зону пользователя через Jira API и корректно обрабатывает даты. При ошибке получения timezone используется UTC с предупреждением.

### Retry Logic

При превышении лимитов API (HTTP 429) выполняется 5 экспоненциальных повторов с интервалами: 1s, 2s, 4s, 8s, 16s.

### Обработка ошибок

- **Проект не найден**: "Error: Project 'PROJECT' not found or access denied"
- **Нет данных**: "No time logged for project 'PROJECT' on 2023-12-01"  
- **Неверные credentials**: "Error: Invalid credentials. Please check your API key and email"
- **Rate limit**: "Error: Jira API rate limit exceeded. Please try again later"

## Разработка

### Требования

- Go 1.21+
- Access к Jira Cloud instance
- Валидный API token

### Сборка из исходников

```bash
# Клонирование
git clone https://github.com/your-org/jira-day-tracking.git
cd jira-day-tracking

# Установка зависимостей
go mod tidy

# Запуск тестов
make test

# Сборка
make build
```

### Команды разработки

```bash
# Все тесты
make test

# Unit тесты
make test-unit

# Integration тесты
make test-integration

# Линтеры
make lint

# Покрытие кода
make test-coverage

# Сборка для всех платформ
make build-all
```

## Архитектура

```
├── cmd/                    # CLI приложение
├── internal/
│   ├── jira/              # Jira API клиент и бизнес-логика
│   ├── config/            # Конфигурация
│   └── formatter/         # Форматирование вывода
├── pkg/
│   └── types/             # Общие типы данных
├── tests/                 # Тесты
└── docs/                  # Документация
```

Подробная документация:
- [Архитектура](docs/ARCHITECTURE.md)
- [План работ](docs/WORK_PLAN.md)
- [Стратегия тестирования](docs/TESTING_STRATEGY.md)
- [Timezone Handling](docs/TIMEZONE_HANDLING.md)

## Безопасность

⚠️ **Важно:**
- Никогда не размещайте API токен в коде
- Используйте переменные окружения для хранения токенов
- Регулярно обновляйте токены
- Удаляйте неиспользуемые токены

## Лицензия

MIT License - подробности в файле [LICENSE](LICENSE)

## Поддержка

- 📖 Документация: [docs/](docs/)
- 🐛 Issues: [GitHub Issues](https://github.com/your-org/jira-day-tracking/issues)
- 💬 Discussions: [GitHub Discussions](https://github.com/your-org/jira-day-tracking/discussions)

## Roadmap

- [ ] Поддержка date ranges (--from --to)
- [ ] Export в CSV/Excel
- [ ] Кеширование для ускорения повторных запросов
- [ ] Поддержка teams/groups фильтрации
- [ ] Web UI версия
- [ ] Docker container