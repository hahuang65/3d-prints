import {test, expect} from './household-test.js';

test.beforeEach(async ({page}) => {
  await page.goto('/');
  const csrf = await page.locator('main').getAttribute('data-csrf');
  for (const id of await page.locator('.entry').evaluateAll(entries => entries.map(entry => entry.dataset.id))) {
    await page.request.post('/queue/remove', {form: {csrf, id}});
  }
  for (const [id, title] of [[1001, 'Gridfinity desk bin'], [1002, 'Cable clip']]) {
    await page.request.post('/queue/add', {form: {csrf, url: `https://www.printables.com/model/${id}`, title}});
  }
  await page.goto('/');
});

test('touch Reorder mode saves a new priority and restores normal controls', async ({page}) => {
  await page.getByRole('button', {name: 'Reorder', exact: true}).click();
  await expect(page.getByRole('button', {name: 'Mark Gridfinity desk bin complete'})).toBeHidden();
  const handle = await page.getByRole('button', {name: 'Drag Gridfinity desk bin'}).boundingBox();
  const target = await page.locator('.entry').nth(1).boundingBox();
  const session = await page.context().newCDPSession(page);
  const x = handle.x + handle.width / 2;
  const start = handle.y + handle.height / 2;
  const end = target.y + target.height - 8;
  await session.send('Input.dispatchTouchEvent', {type: 'touchStart', touchPoints: [{x, y: start}]});
  for (let step = 1; step <= 5; step++) await session.send('Input.dispatchTouchEvent', {type: 'touchMove', touchPoints: [{x, y: start + (end - start) * step / 5}]});
  await session.send('Input.dispatchTouchEvent', {type: 'touchEnd', touchPoints: []});
  await page.getByRole('button', {name: 'Done', exact: true}).click();
  await expect(page.getByRole('status')).toContainText('Priority order saved');
  await expect(page.locator('.entry').first().locator('.next-print')).toHaveText('Next print');
  await page.reload();
  await expect(page.locator('.entry h2').first()).toHaveText('Cable clip');
});

test('removal Undo restores the entry without creating history', async ({page}) => {
  const entry = page.locator('.entry').first();
  await entry.getByRole('button', {name: 'Remove', exact: true}).click();
  await page.getByRole('button', {name: 'Undo', exact: true}).click();
  await expect(entry).toBeVisible();
  await page.reload();
  await expect(page.locator('.entry')).toHaveCount(2);
});

test('shared search continuation appends results without mobile overflow', async ({page}) => {
  await page.getByRole('link', {name: 'Search', exact: true}).click();
  await page.getByLabel('Search model sources').fill('clip');
  await page.getByRole('button', {name: 'Search', exact: true}).click();
  const printables = page.locator('.result[data-source="Printables"]');
  await expect(printables).toHaveCount(12);
  await page.getByRole('button', {name: 'Show more'}).click();
  await expect(printables).toHaveCount(24);
  await expect(page.getByRole('link', {name: 'Search on MakerWorld'})).toBeVisible();
  const widths = await page.evaluate(() => ({content: document.documentElement.scrollWidth, viewport: innerWidth}));
  expect(widths.content).toBeLessThanOrEqual(widths.viewport);
});

test('offline navigation does not expose cached household data', async ({page, context}) => {
  await page.evaluate(() => navigator.serviceWorker.ready);
  await context.setOffline(true);
  await page.goto('/history');
  await expect(page.getByRole('heading', {name: 'Print Next is offline'})).toBeVisible();
  await expect(page.locator('.entry')).toHaveCount(0);
});

test('opening a model leaves it unfinished and navigation works on wide screens', async ({page}, testInfo) => {
  await page.setViewportSize({width: 1280, height: 900});
  await page.route('https://www.printables.com/**', route => route.fulfill({body: 'Model source', contentType: 'text/html'}));
  await page.locator('.model-link').first().click();
  await expect(page).toHaveURL('https://www.printables.com/model/1001');
  await page.goto('/');
  await expect(page.locator('.entry')).toHaveCount(2);
  await page.getByRole('link', {name: 'History', exact: true}).click();
  await expect(page.getByRole('heading', {name: 'Print history'})).toBeVisible();
  await page.getByRole('link', {name: 'Queue', exact: true}).click();
  await page.screenshot({path: testInfo.outputPath('wide-queue.png'), fullPage: true});
});

test('phone queue uses large controls without horizontal overflow', async ({page}) => {
  const widths = await page.evaluate(() => ({content: document.documentElement.scrollWidth, viewport: innerWidth}));
  expect(widths.content).toBeLessThanOrEqual(widths.viewport);
  for (const control of await page.getByRole('button').all()) {
    if (await control.isVisible()) expect((await control.boundingBox()).height).toBeGreaterThanOrEqual(42);
  }
});

test('queue and history actions announce success', async ({page}) => {
  const modelTitle = 'Cable organizer 0';
  const searchAndAddModel = async () => {
    await page.getByRole('link', {name: 'Search', exact: true}).click();
    await page.getByLabel('Search model sources').fill('organizer');
    await page.getByRole('button', {name: 'Search', exact: true}).click();
    await page.locator('.result[data-source="Printables"]').first().getByRole('button', {name: 'Add to queue'}).click();
  };

  await searchAndAddModel();
  await expect(page.getByRole('status')).toHaveText('Added to the queue.');
  await page.screenshot({path: '/tmp/print-next-review/phone.png', fullPage: true});

  await searchAndAddModel();
  await expect(page.getByRole('status')).toHaveText('Already in the queue.');
  await expect.poll(() => page.evaluate(() => document.activeElement?.id)).toBe(new URL(page.url()).hash.slice(1));

  await page.getByRole('button', {name: `Mark ${modelTitle} complete`}).click();
  await expect(page.getByRole('status')).toHaveText('Print marked complete.');

  const completedEntry = page.locator('.entry').filter({hasText: modelTitle}).first();
  await completedEntry.getByRole('button', {name: 'Requeue'}).click();
  await expect(page.getByRole('status')).toHaveText('Added back to the queue.');

  await page.getByRole('button', {name: `Mark ${modelTitle} complete`}).click();
  await expect(page.getByRole('status')).toHaveText('Print marked complete.');
  await page.locator('.entry').filter({hasText: modelTitle}).first().getByText('Delete', {exact: true}).click();
  await page.getByRole('button', {name: 'Delete permanently'}).click();
  await expect(page.getByRole('status')).toHaveText('Deleted from history.');

  await page.setViewportSize({width: 1280, height: 900});
  await page.screenshot({path: '/tmp/print-next-review/wide.png', fullPage: true});
});
