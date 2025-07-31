# Получение API токена Jira Cloud

Это руководство поможет вам настроить доступ к Jira Cloud API для использования с приложением Jira Day Tracking.

## Предварительные требования

- Активный аккаунт Atlassian
- Доступ к Jira Cloud instance вашей организации
- Права на просмотр проектов и worklog данных

## Шаг 1: Создание API токена

### 1.1 Переход к настройкам безопасности

1. Откройте браузер и перейдите на: https://id.atlassian.com/manage-profile/security/api-tokens
2. Войдите в свой аккаунт Atlassian (используйте тот же email, который используется в Jira)

### 1.2 Создание нового токена

1. Нажмите кнопку **"Create API token"**
2. В поле **"Label"** введите описательное название:
   - Пример: `"Jira Day Tracking CLI Tool"`
   - Пример: `"Time Report Generator"`
3. Нажмите **"Create"**

### 1.3 Сохранение токена

⚠️ **ВАЖНО**: Токен будет показан только один раз!

1. **Немедленно скопируйте** сгенерированный токен
2. Сохраните его в безопасном месте (менеджер паролей, зашифрованный файл)
3. Токен имеет формат: `ATATT3xFfGF0T...` (начинается с ATATT)

## Шаг 2: Определение Base URL

Ваш Jira Cloud Base URL имеет следующий формат:

```
https://your-company.atlassian.net
```

**Примеры:**
- `https://acme-corp.atlassian.net`
- `https://mycompany.atlassian.net`  
- `https://startup-xyz.atlassian.net`

**Как найти свой Base URL:**
1. Войдите в Jira через браузер
2. Посмотрите на адресную строку
3. Base URL - это часть до `/jira/` или `/browse/`

## Шаг 3: Проверка доступа

### 3.1 Тестирование через curl

Проверьте, что API токен работает:

```bash
curl -u your-email@company.com:your_api_token \
  -H "Accept: application/json" \
  https://your-company.atlassian.net/rest/api/3/myself
```

**Ожидаемый результат:**
```json
{
  "self": "https://your-company.atlassian.net/rest/api/3/user?accountId=...",
  "accountId": "123456:abcd-efgh-ijkl",
  "emailAddress": "your-email@company.com",
  "displayName": "Ваше Имя",
  "timeZone": "Europe/Moscow"
}
```

### 3.2 Проверка доступа к проекту

Проверьте доступ к конкретному проекту:

```bash
curl -u your-email@company.com:your_api_token \
  -H "Accept: application/json" \
  "https://your-company.atlassian.net/rest/api/3/search?jql=project=YOUR_PROJECT_KEY&maxResults=1"
```

## Шаг 4: Настройка приложения

### 4.1 Использование переменных окружения

Создайте файл `.env` в корне проекта:

```bash
cp .env.example .env
```

Заполните переменные:

```env
JIRA_BASE_URL=https://your-company.atlassian.net
JIRA_API_KEY=ATATT3xFfGF0T...ваш_токен
JIRA_EMAIL=your-email@company.com
DEFAULT_PROJECT=YOUR_PROJECT_KEY
```

### 4.2 Использование через CLI параметры

Альтернативно, передавайте параметры напрямую:

```bash
./jira-tracker \
  --api-key "ATATT3xFfGF0T...ваш_токен" \
  --email "your-email@company.com" \
  --base-url "https://your-company.atlassian.net" \
  --project "YOUR_PROJECT_KEY" \
  --date "2023-12-01"
```

## Шаг 5: Первый запуск

### 5.1 Проверка подключения

```bash
# Проверка помощи
./jira-tracker --help

# Тестовый запуск
./jira-tracker \
  --api-key "ваш_токен" \
  --email "ваш_email" \
  --base-url "ваш_base_url" \
  --project "TEST" \
  --date "2023-12-01"
```

### 5.2 Ожидаемые результаты

**При успешном подключении:**
```
Project: TEST | Date: 2023-12-01 | Total Issues: 3

USER                    EMAIL                   TOTAL TIME
John Doe               john.doe@company.com     8h 30m
Jane Smith             jane.smith@company.com   6h 15m

TOTAL PROJECT TIME: 14h 45m
```

**При отсутствии данных:**
```
No time logged for project 'TEST' on 2023-12-01
```

## Безопасность

### Рекомендации

✅ **Что НУЖНО делать:**
- Используйте уникальные описательные названия для токенов
- Сохраняйте токены в менеджере паролей
- Регулярно ротируйте токены (каждые 3-6 месяцев)
- Используйте переменные окружения вместо хардкода
- Удаляйте неиспользуемые токены

❌ **Что НЕ НУЖНО делать:**
- Не сохраняйте токены в коде или конфигурационных файлах
- Не передавайте токены через незащищенные каналы
- Не используйте один токен для разных приложений
- Не коммитьте `.env` файл в git

### Права доступа

API токен наследует права вашего пользователя в Jira. Убедитесь, что у вас есть:

- **Право просмотра проектов** - для поиска задач
- **Право просмотра worklog** - для получения временных данных
- **Право на проект** - доступ к конкретным проектам

## Troubleshooting

### Частые ошибки

#### 401 Unauthorized
```
Error: Invalid credentials. Please check your API key and email
```

**Причины:**
- Неверный API токен
- Неверный email (используйте email от аккаунта Atlassian)
- Токен истек или был отозван

**Решение:**
- Проверьте токен в Atlassian Account Settings
- Убедитесь, что используете правильный email
- Создайте новый токен

#### 403 Forbidden
```
Error: Project 'PROJECT' not found or access denied
```

**Причины:**
- Нет доступа к проекту
- Проект не существует
- Неверный project key

**Решение:**
- Проверьте права доступа к проекту в Jira
- Убедитесь в правильности написания project key
- Обратитесь к администратору Jira

#### Network errors
```
Error: Unable to connect to Jira instance
```

**Причины:**
- Неверный Base URL
- Проблемы с сетью
- Jira instance недоступен

**Решение:**
- Проверьте Base URL в браузере
- Проверьте подключение к интернету
- Попробуйте позже

### Проверка настроек

#### Валидация Base URL
```bash
# Должен вернуть HTML страницу Jira
curl https://your-company.atlassian.net
```

#### Проверка прав на проект
```bash
# Должен вернуть информацию о проекте
curl -u email:token \
  "https://your-company.atlassian.net/rest/api/3/project/YOUR_PROJECT_KEY"
```

#### Проверка worklog доступа
```bash
# Поиск задач с worklog
curl -u email:token \
  "https://your-company.atlassian.net/rest/api/3/search?jql=project=YOUR_PROJECT AND worklogDate >= startOfDay()"
```

## Дополнительные ресурсы

- [Atlassian API Tokens Documentation](https://support.atlassian.com/atlassian-account/docs/manage-api-tokens-for-your-atlassian-account/)
- [Jira Cloud REST API Documentation](https://developer.atlassian.com/cloud/jira/platform/rest/v3/)
- [JQL Reference](https://support.atlassian.com/jira-software-cloud/docs/what-is-advanced-searching-in-jira-cloud/)

## Поддержка

Если у вас остались вопросы:

1. Проверьте [FAQ в README](../README.md)
2. Изучите [примеры использования](../README.md#использование)
3. Создайте [GitHub Issue](https://github.com/your-org/jira-day-tracking/issues)