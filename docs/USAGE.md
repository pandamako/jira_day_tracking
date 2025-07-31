# Jira Day Tracking - Примеры использования

Данный документ содержит практические примеры использования Jira Day Tracking CLI для различных сценариев.

## Базовые команды

### Справка по командам

```bash
# Общая справка
./jira-tracker --help

# Справка по параметрам
./jira-tracker -h
```

### Минимальный запуск

```bash
./jira-tracker \
  --api-key "ATATT3xFfGF0..." \
  --email "john@company.com" \
  --base-url "https://company.atlassian.net" \
  --project "BACKEND" \
  --date "2023-12-01"
```

## Сценарии использования

### 1. Ежедневные отчеты

#### Отчет за вчерашний день
```bash
# Используя относительную дату (будет реализовано позже)
./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "yesterday"

# Пока используем конкретную дату
./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "2023-12-01"
```

#### Отчет за сегодня
```bash
./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "$(date +%Y-%m-%d)"
```

### 2. Командные отчеты

#### Отчет по проекту с деталями
```bash
./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "2023-12-01" \
  --detailed
```

#### Сравнение разных проектов
```bash
# Frontend проект
./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "FRONTEND" \
  --date "2023-12-01"

# Backend проект  
./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "2023-12-01"
```

### 3. Экспорт данных

#### JSON формат для обработки
```bash
./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "2023-12-01" \
  --format json > backend-time-2023-12-01.json
```

#### Детальный JSON отчет
```bash
./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "2023-12-01" \
  --format json \
  --detailed > detailed-backend-time-2023-12-01.json
```

## Автоматизация

### 1. Использование переменных окружения

Создайте файл `.env`:
```env
JIRA_API_KEY=ATATT3xFfGF0T...
JIRA_EMAIL=john@company.com  
JIRA_BASE_URL=https://company.atlassian.net
DEFAULT_PROJECT=BACKEND
```

Загрузите переменные:
```bash
# В bash/zsh
source .env

# Или экспортируйте вручную
export JIRA_API_KEY="ATATT3xFfGF0T..."
export JIRA_EMAIL="john@company.com"
export JIRA_BASE_URL="https://company.atlassian.net"
```

Упрощенные команды:
```bash
./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "2023-12-01"
```

### 2. Bash скрипты

#### Ежедневный отчет
```bash
#!/bin/bash
# daily-report.sh

set -e

# Конфигурация
source .env
PROJECT=${1:-"BACKEND"}
DATE=${2:-$(date +%Y-%m-%d)}

echo "Generating daily report for $PROJECT on $DATE..."

./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "$PROJECT" \
  --date "$DATE" \
  --detailed

echo "Report completed!"
```

Использование:
```bash
chmod +x daily-report.sh

# Отчет за сегодня по BACKEND
./daily-report.sh

# Отчет за сегодня по FRONTEND  
./daily-report.sh FRONTEND

# Отчет за конкретную дату
./daily-report.sh BACKEND 2023-12-01
```

#### Недельный отчет
```bash
#!/bin/bash
# weekly-report.sh

set -e

source .env
PROJECT=${1:-"BACKEND"}
START_DATE=${2:-$(date -d "last monday" +%Y-%m-%d)}

echo "Weekly report for $PROJECT starting from $START_DATE"

for i in {0..6}; do
    DATE=$(date -d "$START_DATE + $i days" +%Y-%m-%d)
    DAY_NAME=$(date -d "$DATE" +%A)
    
    echo "=== $DAY_NAME, $DATE ==="
    
    ./jira-tracker \
      --api-key "$JIRA_API_KEY" \
      --email "$JIRA_EMAIL" \
      --base-url "$JIRA_BASE_URL" \
      --project "$PROJECT" \
      --date "$DATE" || echo "No data for $DATE"
    
    echo ""
done
```

### 3. Обработка JSON вывода

#### Извлечение общего времени
```bash
./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "2023-12-01" \
  --format json | jq -r '.totalTime'
```

#### Топ-3 пользователя по времени
```bash
./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "2023-12-01" \
  --format json | \
  jq -r '.users | sort_by(.totalSeconds) | reverse | .[0:3] | .[] | "\(.userName): \(.totalTime)"'
```

#### Сохранение в CSV
```bash
#!/bin/bash
# json-to-csv.sh

JSON_OUTPUT=$(./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "2023-12-01" \
  --format json)

echo "User,Email,Total Time,Total Seconds" > report.csv

echo "$JSON_OUTPUT" | jq -r '.users[] | "\(.userName),\(.email),\(.totalTime),\(.totalSeconds)"' >> report.csv

echo "CSV report saved to report.csv"
```

## Мониторинг и алерты

### 1. Проверка активности команды

```bash
#!/bin/bash
# team-activity-check.sh

set -e

source .env
PROJECT="BACKEND"
DATE=$(date +%Y-%m-%d)
MIN_HOURS=6

echo "Checking team activity for $PROJECT on $DATE..."

OUTPUT=$(./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "$PROJECT" \
  --date "$DATE" \
  --format json)

TOTAL_SECONDS=$(echo "$OUTPUT" | jq -r '.totalSeconds // 0')
TOTAL_HOURS=$(echo "scale=1; $TOTAL_SECONDS / 3600" | bc -l)

if (( $(echo "$TOTAL_HOURS < $MIN_HOURS" | bc -l) )); then
    echo "⚠️  Low activity detected: ${TOTAL_HOURS}h (minimum: ${MIN_HOURS}h)"
    exit 1
else
    echo "✅ Normal activity: ${TOTAL_HOURS}h"
fi
```

### 2. Slack уведомления

```bash
#!/bin/bash
# slack-daily-report.sh

set -e

source .env
SLACK_WEBHOOK_URL="https://hooks.slack.com/services/YOUR/SLACK/WEBHOOK"
PROJECT="BACKEND"
DATE=$(date +%Y-%m-%d)

# Получение отчета
REPORT=$(./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "$PROJECT" \
  --date "$DATE" 2>/dev/null || echo "No data available")

# Отправка в Slack
curl -X POST -H 'Content-type: application/json' \
  --data "{\"text\":\"📊 Daily Time Report for $PROJECT on $DATE\n\`\`\`\n$REPORT\n\`\`\`\"}" \
  "$SLACK_WEBHOOK_URL"
```

## Примеры вывода

### Краткий режим
```
Project: BACKEND | Date: 2023-12-01 | Total Issues: 8

USER                    EMAIL                   TOTAL TIME
alice.smith@company.com alice.smith@company.com  6h 45m
bob.johnson@company.com bob.johnson@company.com  8h 15m
john.doe@company.com   john.doe@company.com     7h 30m

TOTAL PROJECT TIME: 22h 30m
```

### Детальный режим
```
Project: BACKEND | Date: 2023-12-01 | Total Issues: 8

=== alice.smith@company.com - Total: 6h 45m ===
BACKEND-123  Fix authentication bug     2h 15m
BACKEND-124  Update documentation       4h 30m

=== bob.johnson@company.com - Total: 8h 15m ===
BACKEND-125  Database optimization      3h 30m
BACKEND-126  API endpoint refactor      4h 45m

=== john.doe@company.com - Total: 7h 30m ===
BACKEND-127  Code review                5h 15m
BACKEND-128  Bug fixing                 2h 15m

TOTAL PROJECT TIME: 22h 30m
```

### JSON формат
```json
{
  "project": "BACKEND",
  "date": "2023-12-01",
  "totalTime": "22h 30m",
  "totalSeconds": 81000,
  "totalIssues": 8,
  "users": [
    {
      "userName": "Alice Smith",
      "email": "alice.smith@company.com",
      "totalTime": "6h 45m",
      "totalSeconds": 24300,
      "issues": [
        {
          "key": "BACKEND-123",
          "summary": "Fix authentication bug",
          "time": "2h 15m",
          "seconds": 8100
        }
      ]
    }
  ]
}
```

## Troubleshooting примеры

### Отладка подключения
```bash
# Проверка доступности API
curl -u "$JIRA_EMAIL:$JIRA_API_KEY" \
  "$JIRA_BASE_URL/rest/api/3/myself"

# Проверка доступа к проекту  
curl -u "$JIRA_EMAIL:$JIRA_API_KEY" \
  "$JIRA_BASE_URL/rest/api/3/project/BACKEND"
```

### Verbose режим (будет реализован)
```bash
# Для отладки используйте strace или аналогичные инструменты
strace -e trace=network ./jira-tracker \
  --api-key "$JIRA_API_KEY" \
  --email "$JIRA_EMAIL" \
  --base-url "$JIRA_BASE_URL" \
  --project "BACKEND" \
  --date "2023-12-01"
```

## Полезные алиасы

Добавьте в `.bashrc` или `.zshrc`:

```bash
# Алиас для быстрого запуска
alias jira-time='./jira-tracker --api-key "$JIRA_API_KEY" --email "$JIRA_EMAIL" --base-url "$JIRA_BASE_URL"'

# Отчет за сегодня
alias jira-today='jira-time --project "BACKEND" --date "$(date +%Y-%m-%d)"'

# Детальный отчет за вчера
alias jira-yesterday='jira-time --project "BACKEND" --date "$(date -d yesterday +%Y-%m-%d)" --detailed'

# JSON отчет
alias jira-json='jira-time --format json'
```

Использование:
```bash
# Быстрые команды
jira-today
jira-yesterday
jira-time --project "FRONTEND" --date "2023-12-01"
jira-json --project "BACKEND" --date "2023-12-01"
```
