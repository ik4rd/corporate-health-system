import { expect, test } from "@playwright/test";

test("manual login starts with an empty password and accepts the seeded employee", async ({
  page,
}) => {
  await page.goto("/login");
  const password = page.getByLabel("Пароль");
  await expect(password).toHaveValue("");
  await page.getByLabel("Email").fill("employee@demo.ru");
  await password.fill(process.env.DEMO_PASSWORD ?? "demo123");
  await page.getByRole("button", { name: "Войти", exact: true }).click();
  await expect(page).toHaveURL(/\/employee\/dashboard$/);
});

test("quick login stays hidden when demo mode is disabled", async ({
  page,
}) => {
  await page.route("**/api/v1/meta", (route) =>
    route.fulfill({
      json: {
        version: "0.1.0",
        models: [{ name: "FINDRISC", version: "findrisc-v1" }],
        min_cohort_size: 10,
        demo_mode: false,
        currency: "RUB",
        language: "ru",
      },
    }),
  );

  await Promise.all([
    page.waitForResponse("**/api/v1/meta"),
    page.goto("/login"),
  ]);
  await expect(
    page.getByRole("button", { name: "Войти", exact: true }),
  ).toBeEnabled();
  await expect(
    page.getByRole("button", { name: /Сотрудник|Работодатель|Страховщик/ }),
  ).toHaveCount(0);
});

test("signing in again refetches the profile in the same tab", async ({
  page,
}) => {
  await page.goto("/login");
  const employeeLogin = page.getByRole("button", { name: /Сотрудник/ });
  const profileUrl = "**/api/v1/employee/profile";
  const [firstProfile] = await Promise.all([
    page.waitForResponse(profileUrl),
    employeeLogin.click(),
  ]);
  expect(firstProfile.ok()).toBe(true);

  await page.getByRole("button", { name: "Выйти", exact: true }).click();
  await expect(page).toHaveURL(/\/login$/);

  const [nextProfile] = await Promise.all([
    page.waitForResponse(profileUrl),
    employeeLogin.click(),
  ]);
  expect(nextProfile.ok()).toBe(true);
  await expect(page).toHaveURL(/\/employee\/dashboard$/);
});

test("failed refresh on a protected page returns the user to login", async ({
  page,
}) => {
  await page.goto("/login");
  await page.getByRole("button", { name: /Сотрудник/ }).click();
  await expect(page).toHaveURL(/\/employee\/dashboard$/);
  await page.route("**/api/v1/employee/observations", (route) =>
    route.fulfill({ status: 401 }),
  );
  await page.route("**/api/v1/auth/refresh", (route) =>
    route.fulfill({ status: 401 }),
  );
  await page.getByRole("link", { name: "Активность", exact: true }).click();
  await expect(page).toHaveURL(/\/login$/);
  await expect(
    page.getByRole("button", { name: "Войти", exact: true }),
  ).toBeEnabled();
});

test("failed logout shows an error and keeps the current page open", async ({
  page,
}) => {
  await page.goto("/login");
  await page.getByRole("button", { name: /Сотрудник/ }).click();
  await expect(page).toHaveURL(/\/employee\/dashboard$/);

  await page.route("**/api/v1/auth/logout", (route) =>
    route.fulfill({ status: 503 }),
  );
  const logout = page.getByRole("button", { name: "Выйти", exact: true });
  await logout.click();

  await expect(
    page.getByRole("alert").filter({ hasText: "Не удалось выйти" }),
  ).toBeVisible();
  await expect(page).toHaveURL(/\/employee\/dashboard$/);
  await expect(logout).toBeEnabled();
});
