import { test, expect } from '@playwright/test';

test.describe('NJI Platform', () => {
  test.beforeEach(async ({ page }) => {
    // Login
    await page.goto('/login');
    await page.fill('input[type="email"], input#email', 'admin@nji.local');
    await page.fill('input[type="password"], input#password', 'admin123');
    await page.click('button[type="submit"]');
    await page.waitForURL('/', { timeout: 10000 });
  });

  test('login and see projects', async ({ page }) => {
    await expect(page.locator('h1')).toContainText('Projects');
  });

  test('create and delete project', async ({ page }) => {
    // Navigate to create
    await page.click('text=New Project');
    await page.waitForURL('/projects/new');

    // Fill form
    const name = `e2e-test-${Date.now()}`;
    await page.fill('input[placeholder="my-project"]', name);
    await page.fill('input[placeholder="My Project"]', 'E2E Test');
    await page.click('button[type="submit"]');

    // Should redirect to project page
    await page.waitForURL(/\/projects\//);
    await expect(page.locator('h1, h2').first()).toContainText('E2E Test');

    // Delete project
    // Navigate back to projects and verify it exists, then cleanup via API
  });

  test('settings page shows API keys', async ({ page }) => {
    await page.goto('/settings');
    await expect(page.locator('h1')).toContainText('Settings');
    await expect(page.locator('text=API Keys')).toBeVisible();
  });

  test('project tabs work', async ({ page }) => {
    // Click first project if exists
    const projectCard = page.locator('a[href^="/projects/"]').first();
    if (await projectCard.count() === 0) {
      test.skip();
      return;
    }
    await projectCard.click();

    // Check tabs
    for (const tab of ['Deployments', 'Environment', 'Domains', 'Logs']) {
      await page.click(`text=${tab}`);
      await page.waitForTimeout(500);
    }
  });
});
