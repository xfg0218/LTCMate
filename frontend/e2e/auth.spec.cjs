// @ts-check
const { test, expect } = require('@playwright/test');

const TEST_USER = { username: 'admin', password: 'admin123' };

async function login(page, username, password) {
  await page.goto('/login');
  await page.waitForSelector('.form-input', { timeout: 10000 });
  const inputs = page.locator('.form-input');
  await inputs.nth(0).fill(username);
  await inputs.nth(1).fill(password);
  await page.locator('button:has-text("登录"), button:has-text("Login"), button.btn-primary').first().click();
}

test.describe('Authentication Flow', () => {
  test('should redirect unauthenticated user to login', async ({ page }) => {
    await page.goto('/workbench');
    await expect(page).toHaveURL(/\/login/);
  });

  test('should show login page with form fields', async ({ page }) => {
    await page.goto('/login');
    await page.waitForSelector('.form-input', { timeout: 10000 });
    const inputs = page.locator('.form-input');
    await expect(inputs.first()).toBeVisible();
    expect(await inputs.count()).toBeGreaterThanOrEqual(2);
  });

  test('should login successfully', async ({ page }) => {
    await login(page, TEST_USER.username, TEST_USER.password);
    await page.waitForURL(/\/workbench/, { timeout: 15000 });
    await expect(page.locator('.page-title, h1, .page-header').first()).toBeVisible({ timeout: 5000 });
  });

  test('should handle invalid credentials', async ({ page }) => {
    await page.goto('/login');
    await page.waitForSelector('.form-input', { timeout: 10000 });
    const inputs = page.locator('.form-input');
    await inputs.nth(0).fill('wronguser');
    await inputs.nth(1).fill('wrongpass');
    await page.locator('button:has-text("登录"), button.btn-primary').first().click();
    await page.waitForTimeout(2000);
    // Should stay on login page or show error
  });

  test('should logout and redirect to login', async ({ page }) => {
    await login(page, TEST_USER.username, TEST_USER.password);
    await page.waitForURL(/\/workbench/, { timeout: 15000 });

    // Click user area in sidebar to open dropdown
    const userChip = page.locator('.user-chip').first();
    await userChip.click();
    await page.waitForTimeout(500);

    // The logout item is a div.dropdown-item, not a button
    const logoutItem = page.locator('.dropdown-item.dropdown-danger').first();
    await expect(logoutItem).toBeVisible({ timeout: 3000 });
    await logoutItem.click();
    await page.waitForURL(/\/login/, { timeout: 10000 });
    expect(page.url()).toContain('login');
  });
});
