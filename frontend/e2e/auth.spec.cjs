// @ts-check
const { test, expect, login } = require('./fixtures.cjs');

test.describe('Authentication Flow', () => {
  test('should redirect unauthenticated user to login', async ({ page }) => {
    await page.goto('/workbench');
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.locator('#lm-username')).toBeVisible();
  });

  test('should show login page with form fields', async ({ page }) => {
    await page.goto('/login');
    await expect(page.locator('#lm-username')).toBeVisible();
    await expect(page.locator('#lm-password')).toBeVisible();
    await expect(page.locator('.lm-submit')).toBeEnabled();
  });

  test('should login successfully', async ({ page }) => {
    await login(page);
    await expect(page.locator('.user-chip')).toBeVisible();
  });

  test.describe('invalid credentials', () => {
    test.use({ allowInvalidLogin: true });
    test('should handle invalid credentials', async ({ page }) => {
      await page.goto('/login');
      await page.locator('#lm-username').fill('wronguser');
      await page.locator('#lm-password').fill('wrongpass');
      const responsePromise = page.waitForResponse(response =>
        new URL(response.url()).pathname === '/api/auth/login' && response.request().method() === 'POST');
      await page.locator('.lm-submit').click();
      const response = await responsePromise;
      expect(response.status()).toBe(401);
      await expect(page.locator('.lm-error')).toContainText('用户名或密码错误');
      await expect(page).toHaveURL(/\/login$/);
      await expect(page.locator('.lm-submit')).toBeEnabled();
      expect(await page.evaluate(() => localStorage.getItem('ltc.token'))).toBeNull();
    });
  });

  test('should logout and redirect to login', async ({ page }) => {
    await login(page);
    await page.locator('.user-chip').click();
    const logoutItem = page.locator('.dropdown-item.dropdown-danger');
    await expect(logoutItem).toBeVisible();
    await logoutItem.click();
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.locator('#lm-username')).toBeVisible();
    expect(await page.evaluate(() => localStorage.getItem('ltc.token'))).toBeNull();
    await page.goto('/workbench');
    await expect(page).toHaveURL(/\/login$/);
  });
});
