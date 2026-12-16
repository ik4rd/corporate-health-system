![Wellora](.github/assets/wellora.png)

<p align="center">
  <a href="#запуск"><strong>Запуск</strong></a> &nbsp;·&nbsp;
  <a href="#команды">Команды</a> &nbsp;·&nbsp;
  <a href="docs/calculations.md">Расчёты</a> &nbsp;·&nbsp;
  <a href="docs/final-report.md">Отчёт</a>
</p>

**Wellora** помогает компании оценить риск, помочь решить сколько мест стоит оплатить в программе профилактики диабета 2-го типа и дать сотруднику рекомендации.

## Запуск

Понадобятся Make и Docker с Compose v2.

```bash
git clone https://github.com/ik4rd/corporate-health-system.git
cd corporate-health-system
make up
```

Работает на **[localhost:8080](http://localhost:8080)**. Роль выбирается в блоке «Быстрый вход в демо».

| Роль и логин                           | Скриншоты                                                                                                |
| :------------------------------------- | :------------------------------------------------------------------------------------------------------- |
| **Сотрудник**<br>`employee@demo.ru`    | [Оценка риска](.github/assets/employee.png)<br>19 баллов по шкале FINDRISC с разбивкой по факторам риска |
| **Работодатель**<br>`employer@demo.ru` | [Обзор](.github/assets/employer.png)<br>16 сотрудников с высоким риском из 677 прошедших оценку          |
| **Страховщик**<br>`insurer@demo.ru`    | [Сценарии ROI](.github/assets/insurer.png)<br>Расчёт для 70 участников при цене 3000 ₽ за место          |

## Команды

| Команда&nbsp;Make | Действие                                |
| :---------------- | :-------------------------------------- |
| `make help`       | Показать основные команды               |
| `make ps`         | Показать состояние контейнеров          |
| `make logs`       | Следить за логами сервисов              |
| `make smoke`      | Проверить `/healthz` и `/readyz`        |
| `make down`       | Остановить сервисы и сохранить данные   |
| `make reset`      | Остановить сервисы и **удалить данные** |

<details>
<summary><strong>Сборка, настройки и данные</strong></summary>

Для запуска с настройками по умолчанию `.env` не нужен. Чтобы их изменить, нужно скопировать [`.env.example`](.env.example) в `infra/.env`.

- `MIN_COHORT_SIZE` задаёт минимальный размер группы в отчётах.
- При смене порта обновить `HTTP_PORT` и `APP_BASE_URL`. Для `make smoke` и `make test-e2e` требуется указать порт отдельно, например `make smoke HTTP_PORT=8090`.

| Команда        | Действие                                       |
| :------------- | :--------------------------------------------- |
| `make build`   | Собрать образы без запуска                     |
| `make migrate` | Применить миграции PostgreSQL                  |
| `make seed`    | Сгенерировать CSV с синтетическими данными     |
| `make import`  | Загрузить данные из CSV и пересчитать FINDRISC |

</details>

<details>
<summary><strong>Разработка и тесты</strong></summary>

| Команда                 | Действие                                                                         |
| :---------------------- | :------------------------------------------------------------------------------- |
| `make lint`             | Проверить типы, сверить клиент со схемой OpenAPI и запустить линтеры Go и Python |
| `make test`             | Запустить тесты API, расчётного ядра, интерфейса и генератора                    |
| `make test-integration` | Проверить API с временной базой PostgreSQL в Docker                              |
| `make test-e2e`         | Пройти пользовательские сценарии в Chromium на запущенном приложении             |

Перед первым запуском `make test-e2e` требуется выполнить `npx playwright install chromium` в каталоге `apps/web`.

Отдельные проверки: `make typecheck`, `make test-api`, `make test-calc`, `make test-web`, `make test-generator`.

</details>

<p align="center">
  <a href="apps/web">Интерфейс</a> &nbsp;·&nbsp;
  <a href="services/api">API</a> &nbsp;·&nbsp;
  <a href="packages/api-contract/openapi.yaml">OpenAPI</a> &nbsp;·&nbsp;
  <a href="packages/calccore">Расчётное&nbsp;ядро</a> &nbsp;·&nbsp;
  <a href="tools/synthetic_generator">Генератор&nbsp;данных</a>
</p>
