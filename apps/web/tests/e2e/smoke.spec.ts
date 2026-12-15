import { expect, test, type Page } from "@playwright/test";

import type {
  Risk,
  SavedScenario,
  Simulation,
  Trends,
} from "../../lib/types";

async function demoLogin(page: Page, role: string) {
  await page.goto("/login");
  await page.getByRole("button", { name: new RegExp(role) }).click();
}

function waitForApiResponse(page: Page, method: string, path: string) {
  return page.waitForResponse((response) => {
    const url = new URL(response.url());
    return (
      response.request().method() === method &&
      `${url.pathname}${url.search}` === `/api/v1${path}`
    );
  });
}

test("employee takes the survey question by question and sees the FINDRISC result", async ({
  page,
}) => {
  await demoLogin(page, "Сотрудник");
  await expect(page).toHaveURL(/\/employee\/dashboard$/);
  await expect(
    page.getByRole("heading", { name: "Личный кабинет" }),
  ).toBeVisible();
  await expect(page.getByText("Оценка FINDRISC")).toBeVisible();
  await page.getByRole("link", { name: "Анкета", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Анкета здоровья" }),
  ).toBeVisible();

  await page
    .getByRole("button", { name: /Начать|Пройти заново|Продолжить/ })
    .click();

  for (const [question, answer] of [
    [/Вы бываете физически активны/, "Да"],
    [/Вы едите овощи или фрукты/, "Да"],
    [/Вам когда-либо назначали лекарства/, "Нет"],
    [/У вас когда-либо находили повышенный уровень сахара/, "Нет"],
    [/Вы курите сейчас или курили раньше/, "Нет"],
  ] as const) {
    await page
      .getByRole("group", { name: question })
      .getByRole("button", { name: answer, exact: true })
      .click();
  }
  await page
    .getByLabel("Сахарный диабет у близких родственников")
    .selectOption("SECOND_DEGREE");

  const [submitted, calculated] = await Promise.all([
    waitForApiResponse(page, "POST", "/employee/survey/complete"),
    waitForApiResponse(page, "POST", "/employee/risks/findrisc/calculate"),
    page.getByRole("button", { name: "Завершить и рассчитать риск" }).click(),
  ]);
  expect(submitted.status()).toBe(200);
  expect(await submitted.json()).toMatchObject({
    survey: { status: "COMPLETED", family_history_diabetes: "SECOND_DEGREE" },
  });
  expect(calculated.status()).toBe(200);
  const risk: Risk = await calculated.json();
  expect(risk).toMatchObject({
    model: "FINDRISC",
    status: "CALCULATED",
    score: expect.any(Number),
  });
  expect(risk.factors).toContainEqual(
    expect.objectContaining({ code: "FAMILY_HISTORY", points: 3 }),
  );
  await expect(page).toHaveURL(/\/employee\/risks$/);
  await expect(
    page.getByRole("heading", { name: "Оценка риска", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByText(new RegExp(`^${risk.score}\\s*из 26 баллов$`)),
  ).toBeVisible();
  await page.getByRole("link", { name: "Рекомендации", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Рекомендации" }),
  ).toBeVisible();
});

test("employee edits measurements in the profile", async ({ page }) => {
  await demoLogin(page, "Сотрудник");
  await page.getByRole("link", { name: "Профиль", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Профиль" })).toBeVisible();
  await page.getByRole("button", { name: "Изменить", exact: true }).click();

  await page.getByLabel("Рост, см").fill("178,5");
  await page.getByLabel("Вес, кг").fill("81,4");

  const [saved] = await Promise.all([
    waitForApiResponse(page, "PUT", "/employee/profile"),
    page.getByRole("button", { name: "Сохранить", exact: true }).click(),
  ]);
  expect(saved.status()).toBe(200);
  await expect(page.getByText("178,5 см")).toBeVisible();
  await expect(page.getByText("81,4 кг")).toBeVisible();
});

test("employer sees a withheld cohort and organization-wide trends", async ({
  page,
}) => {
  await demoLogin(page, "Работодатель");
  await expect(page).toHaveURL(/\/employer\/dashboard$/);
  await expect(
    page.getByRole("heading", { name: "Аналитика здоровья" }),
  ).toBeVisible();
  await expect(page.getByText("Сотрудники", { exact: true })).toBeVisible();
  await page.getByRole("link", { name: "Когорты", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Когорты по подразделениям" }),
  ).toBeVisible();

  const absentDepartment = "__no_department_smoke__";
  const [withheld] = await Promise.all([
    waitForApiResponse(
      page,
      "GET",
      `/employer/cohorts?department=${absentDepartment}`,
    ),
    page.getByLabel("Подразделение").fill(absentDepartment),
  ]);
  expect(withheld.status()).toBe(200);
  expect(await withheld.json()).toEqual({
    suppressed: true,
    cohort_size_bucket: expect.stringMatching(/^<\d+$/),
    message: expect.any(String),
  });
  await expect(page.getByText("Данные скрыты", { exact: true })).toBeVisible();
  await expect(page.getByRole("table")).toHaveCount(0);

  const [trends] = await Promise.all([
    waitForApiResponse(page, "GET", "/employer/trends?months=6"),
    page.getByRole("link", { name: "Динамика", exact: true }).click(),
  ]);
  expect(trends.status()).toBe(200);
  const { items }: Trends = await trends.json();
  expect(items.length).toBeGreaterThan(0);
  await expect(page).toHaveURL(/\/employer\/trends$/);
  const table = page.getByRole("table", { name: "Показатели по месяцам" });
  await expect(table.getByRole("row")).toHaveCount(items.length + 1);
  await expect(page.getByText("Высокий риск сейчас")).toBeVisible();

  const [longer] = await Promise.all([
    waitForApiResponse(page, "GET", "/employer/trends?months=12"),
    page.getByRole("button", { name: "12 мес", exact: true }).click(),
  ]);
  expect(longer.status()).toBe(200);
  const longTrends: Trends = await longer.json();
  expect(longTrends.items.length).toBe(12);
  await expect(table.getByRole("row")).toHaveCount(longTrends.items.length + 1);
});

test("synthetic data panel offers role-specific actions in every cabinet", async ({
  page,
}) => {
  for (const [role, action] of [
    ["Сотрудник", "Заполнить мои данные"],
    ["Работодатель", "Добавить сотрудников"],
    ["Страховщик", "Создать сценарии"],
  ] as const) {
    await page.context().clearCookies();
    await demoLogin(page, role);
    await expect(page).not.toHaveURL(/\/login$/);
    await page
      .getByRole("button", { name: "Синтетические данные", exact: true })
      .click();
    const dialog = page.getByRole("dialog", {
      name: "Синтетические данные",
    });
    await expect(dialog).toBeVisible();
    await expect(
      dialog.getByRole("button", { name: action, exact: true }),
    ).toBeVisible();
    await dialog.getByRole("button", { name: "Закрыть", exact: true }).click();
    await expect(dialog).toHaveCount(0);
  }
});

test("employer generates synthetic employees from the panel", async ({
  page,
}) => {
  await page.route("**/api/v1/employer/synthetic-data", (route) =>
    route.fulfill({
      status: 200,
      json: {
        employees_created: 10,
        surveys_created: 10,
        assessments_calculated: 10,
        wearable_days: 140,
        observations: 32,
      },
    }),
  );
  await demoLogin(page, "Работодатель");
  await page
    .getByRole("button", { name: "Синтетические данные", exact: true })
    .click();
  const dialog = page.getByRole("dialog", { name: "Синтетические данные" });
  await dialog
    .getByLabel("Сколько сотрудников добавить")
    .selectOption("10");
  const [response] = await Promise.all([
    waitForApiResponse(page, "POST", "/employer/synthetic-data"),
    dialog
      .getByRole("button", { name: "Добавить сотрудников", exact: true })
      .click(),
  ]);
  expect(response.status()).toBe(200);
  const status = dialog.getByRole("status");
  await expect(status).toContainText("Сотрудников добавлено");
  await expect(status).toContainText("Оценок FINDRISC");
  await expect(status).toContainText("32");
});

test("employer runs a prevention scenario and sees projected dynamics", async ({
  page,
}) => {
  await demoLogin(page, "Работодатель");
  await expect(page).toHaveURL(/\/employer\/dashboard$/);

  const [initial] = await Promise.all([
    waitForApiResponse(page, "POST", "/employer/scenarios/simulate"),
    page.getByRole("link", { name: "Моделирование", exact: true }).click(),
  ]);
  expect(initial.status()).toBe(200);
  const baseline: Simulation = await initial.json();
  expect(baseline.suppressed).toBe(false);
  expect(baseline.assumptions).toEqual({
    coverage_rate: 0.7,
    relative_risk_reduction: 0.25,
    horizon_months: 12,
  });
  await expect(page).toHaveURL(/\/employer\/modeling$/);
  await expect(
    page.getByRole("heading", { name: "Моделирование" }),
  ).toBeVisible();
  await expect(page.getByText("Высокий риск сейчас")).toBeVisible();
  await expect(
    page.getByRole("img", { name: "Прогноз динамики риска" }),
  ).toBeVisible();

  const [maximizedResponse] = await Promise.all([
    waitForApiResponse(page, "POST", "/employer/scenarios/simulate"),
    page.getByRole("button", { name: "Максимальный", exact: true }).click(),
  ]);
  expect(maximizedResponse.status()).toBe(200);
  const maximized: Simulation = await maximizedResponse.json();
  expect(maximized.assumptions.coverage_rate).toBe(1);
  expect(maximized.assumptions.relative_risk_reduction).toBe(0.4);
  expect(maximized.projected_high_risk_rate).toBeLessThan(
    baseline.projected_high_risk_rate,
  );
  await expect(
    page.getByText(
      new RegExp(`Прогноз через ${maximized.assumptions.horizon_months} мес\\.`),
    ),
  ).toBeVisible();
});

test("insurer previews, saves, and reopens a scenario with decimal costs and no program", async ({
  page,
}) => {
  await demoLogin(page, "Страховщик");
  await expect(page).toHaveURL(/\/insurer\/dashboard$/);
  await expect(
    page.getByRole("heading", { name: "Кабинет страховщика" }),
  ).toBeVisible();
  await page.getByRole("link", { name: "Сценарии ROI", exact: true }).click();

  const program = page.getByLabel("Программа", { exact: true });
  await program.selectOption({ label: "Профилактика диабета 2 типа" });
  await program.selectOption({ label: "Без программы" });
  const claim = page.getByLabel("Стоимость события, ₽");
  const calculate = page.getByRole("button", {
    name: "Рассчитать",
    exact: true,
  });
  await claim.fill(" ");
  await calculate.click();
  await expect(
    page.getByRole("alert").filter({ hasText: "Стоимость события" }),
  ).toBeVisible();

  await page.getByLabel("Популяция, чел.").fill("40");
  await page.getByLabel("Участие, %").fill("50");
  await page.getByLabel("Вероятность события, %").fill("20");
  await page.getByLabel("Снижение риска, %").fill("25");
  await claim.fill("1000,37");
  await page.getByLabel("Стоимость участника, ₽").fill("25,12");
  await expect(program).toHaveValue("");

  const [preview] = await Promise.all([
    waitForApiResponse(page, "POST", "/insurer/cost-scenarios/calculate"),
    calculate.click(),
  ]);
  expect(preview.status()).toBe(200);
  expect(await preview.json()).toMatchObject({
    participants: 20,
    estimated_cost_avoided_rub: "1000.37",
    net_financial_effect_rub: "497.97",
    assumptions: { program_id: null, cost_per_participant_rub: "25.12" },
  });
  const savings = page.getByText("Экономия", { exact: true });
  await expect(savings).toBeVisible();
  await page.route("**/api/v1/insurer/cost-scenarios/calculate", (route) =>
    route.fulfill({
      status: 503,
      json: { error: { code: "UNAVAILABLE", message: "Ошибка расчёта" } },
    }),
  );
  await calculate.click();
  await expect(
    page.getByRole("alert").filter({ hasText: "Ошибка расчёта" }),
  ).toBeVisible();
  await expect(savings).toHaveCount(0);

  const [save] = await Promise.all([
    waitForApiResponse(page, "POST", "/insurer/cost-scenarios"),
    page.getByRole("button", { name: "Сохранить", exact: true }).click(),
  ]);
  expect(save.status()).toBe(201);
  const saved: SavedScenario = await save.json();
  expect(saved.assumptions.program_id).toBeNull();

  const detail = `/insurer/scenarios/${saved.id}`;
  const detailsLink = page.locator(`a[href="${detail}"]`);
  await expect(detailsLink).toBeVisible();
  await expect(savings).toBeVisible();
  await claim.fill("2000");
  await expect(savings).toHaveCount(0);
  const [loaded] = await Promise.all([
    waitForApiResponse(page, "GET", `/insurer/cost-scenarios/${saved.id}`),
    detailsLink.press("Enter"),
  ]);
  expect(loaded.status()).toBe(200);
  await expect(page).toHaveURL(detail);
  await expect(
    page.getByRole("heading", { name: "Сохранённый сценарий" }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Параметры расчёта" }),
  ).toBeVisible();
  await expect(page.getByText("Без программы", { exact: true })).toBeVisible();
  await expect(page.getByText("497,97 ₽", { exact: true })).toBeVisible();
});

for (const [role, landing] of [
  ["Работодатель", "/employer/dashboard"],
  ["Страховщик", "/insurer/dashboard"],
] as const) {
  test(`${role} receives the documented 403 for the employee profile API`, async ({
    page,
  }) => {
    await demoLogin(page, role);
    await expect(page).toHaveURL(landing);
    const response = await page.request.get("/api/v1/employee/profile");
    expect(response.status()).toBe(403);
    expect(await response.json()).toMatchObject({
      error: { code: "FORBIDDEN" },
    });

    await page.goto("/employee/profile");
    await expect(page).toHaveURL(landing);
  });
}
