const { test, expect } = require('./fixtures.cjs')

// UI contract fixtures only: no production API or database writes.
async function seedLocalePage(page) {
  await page.addInitScript(() => {
    localStorage.setItem('ltc.token', 'i18n-test-access')
    localStorage.setItem('ltc.user', JSON.stringify({ id: 'i18n-user', name: 'Test User', isAdmin: true }))
    localStorage.setItem('ltc.perms', '[]')
    localStorage.setItem('ltc.menus', '[]')
    if (!localStorage.getItem('ltc.locale')) localStorage.setItem('ltc.locale', 'zh-CN')
  })
  await page.route(url => url.pathname.startsWith('/api/'), route => {
    const path = new URL(route.request().url()).pathname
    const data = path === '/api/lifecycle/stats'
      ? { byStage: [{ k: 'growth', v: 2 }], byChurnRisk: [{ k: 'none', v: 2 }] }
      : path.endsWith('/unread-count') ? { count: 0 } : []
    return route.fulfill({ json: { code: 0, message: 'success', data } })
  })
}

async function toggleLanguage(page, label) {
  await page.locator('.user-chip').click()
  await page.locator('.user-dropdown .dropdown-label').filter({ hasText: new RegExp(`^${label}$`) }).click()
}

test('语言切换即时更新页面和状态标签，刷新保留偏好并能切回中文', async ({ page }) => {
  await seedLocalePage(page)
  const errors = []
  page.on('pageerror', error => errors.push(error.message))
  await page.goto('/lifecycle')
  await page.waitForLoadState('networkidle')
  await expect(page.locator('.page-title')).toHaveText('客户生命周期')
  await expect(page.locator('.lifecycle-grid')).toContainText('成长期')
  await toggleLanguage(page, 'English')
  await expect(page.locator('.page-title')).toHaveText('Customer Lifecycle')
  await expect(page.locator('.lifecycle-grid')).not.toContainText('成长期')
  expect(await page.evaluate(() => localStorage.getItem('ltc.locale'))).toBe('en-US')
  await page.reload()
  await page.waitForLoadState('networkidle')
  await expect(page.locator('.page-title')).toHaveText('Customer Lifecycle')
  await toggleLanguage(page, '中文')
  await expect(page.locator('.page-title')).toHaveText('客户生命周期')
  await expect(page.locator('.lifecycle-grid')).toContainText('成长期')
  expect(errors).toEqual([])
})

test('已打开的伙伴弹窗跟随语言切换且不改变表单枚举值', async ({ page }) => {
  await seedLocalePage(page)
  await page.goto('/partners')
  await page.getByRole('button', { name: '+ 新建伙伴', exact: true }).click()
  const modal = page.locator('.modal')
  await expect(modal.locator('h3')).toHaveText('新建伙伴')
  // The modal covers the sidebar. Exercise the same store action without closing it.
  await page.evaluate(async () => {
    const { useAppStore } = await import('/src/stores/app.js')
    useAppStore().setLocale('en-US')
  })
  await expect(modal.locator('h3')).toHaveText('New Partner')
  await expect(modal.locator('select')).toHaveValue('integrator')
  await expect(modal.locator('option[value="integrator"]')).toHaveText('Integrator')
  await expect(modal.getByRole('button', { name: 'Save', exact: true })).toBeVisible()
})
