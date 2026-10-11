import {test as base, expect} from '@playwright/test';

export const test = base.extend({
  householdSession: [async ({browser}, use, workerInfo) => {
    const context = await browser.newContext({baseURL: workerInfo.project.use.baseURL});
    const page = await context.newPage();
    await page.goto('/login');
    await page.getByLabel('Family password').fill('browser-test-password');
    await page.getByRole('button', {name: 'Unlock Print Next'}).click();
    await expect(page).toHaveURL(/\/$/);
    const session = await context.storageState();
    await context.close();
    await use(session);
  }, {scope: 'worker'}],
  storageState: async ({householdSession}, use) => {
    await use(householdSession);
  }
});

export {expect};
