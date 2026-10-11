import {test, expect} from './household-test.js';

test.beforeEach(async ({page}) => {
  await page.route('https://media.printables.com/**', route => route.fulfill({contentType: 'image/svg+xml', body: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 80 80"><path d="M18 24h37a9 9 0 0 1 9 9v25H52V37H30v21H18z" fill="#b5d24d" stroke="#465d2b" stroke-width="3"/></svg>'}));
  await page.goto('/search');
});

async function search(page, query = 'clip') {
  await page.getByLabel('Search model sources').fill(query);
  await page.getByRole('button', {name: 'Search', exact: true}).click();
}

function sourcePage(source, offset, count) {
  const addresses = {
    MakerWorld: 'https://makerworld.com/en/models/',
    Printables: 'https://www.printables.com/model/',
    Thingiverse: 'https://www.thingiverse.com/thing:'
  };
  if (count === null) return `<section class="source-page" data-source="${source}" data-next="0" data-more="false" data-failed="true"></section>`;
  const models = Array.from({length: count}, (_, index) => {
    const title = `${source} clip ${offset + index}`;
    const badge = source === 'MakerWorld' ? '<span class="makerworld-badge">MakerWorld</span>' : '';
    return `<article class="result" data-source="${source}"><a class="model-link" href="${addresses[source]}${offset + index + 5000}"><span class="thumbnail" aria-hidden="true">▧</span><span><h2>${title}</h2>${badge}</span></a><form action="/queue/add" method="post"><button>Add to queue</button></form></article>`;
  }).join('');
  return `<section class="source-page" data-source="${source}" data-next="${offset + 12}" data-more="${count === 12}" data-failed="false">${models}</section>`;
}

test('only MakerWorld links show source badges in the mixed list', async ({page}) => {
  const titles = {MakerWorld: 'Desk-edge cable clip', Printables: 'Three-slot cable keeper', Thingiverse: 'Low-profile cable guide'};
  await page.route('**/search/source?**', route => {
    const source = new URL(route.request().url()).searchParams.get('source');
    const body = sourcePage(source, 0, 1).replace(`${source} clip 0`, titles[source]);
    return route.fulfill({contentType: 'text/html', body});
  });
  await search(page, 'cable clip');
  await expect(page.locator('#search-results').getByRole('heading')).toHaveText(Object.values(titles));
  await expect(page.locator('.makerworld-badge')).toHaveCount(1);
  await expect(page.locator('.result[data-source="MakerWorld"] .makerworld-badge')).toHaveText('MakerWorld');
  for (const width of [390, 1280]) {
    await page.setViewportSize({width, height: 900});
    await page.screenshot({path: `/tmp/print-next-single-column-${width === 390 ? 'phone' : 'wide'}-badges.png`});
  }
});

test('late initial responses cannot replace a newer query', async ({page}) => {
  let release;
  let notifyStarted;
  const held = new Promise(resolve => { release = resolve; });
  const started = new Promise(resolve => { notifyStarted = resolve; });
  let oldRequests = 0;
  await page.route('**/search/source?**', async route => {
    const parameters = new URL(route.request().url()).searchParams;
    const source = parameters.get('source');
    const isOld = parameters.get('q') === 'clip';
    if (isOld) {
      if (++oldRequests === 3) notifyStarted();
      await held;
    }
    const count = isOld ? (source === 'MakerWorld' ? 12 : 0) : (source === 'Printables' ? 1 : 0);
    await route.fulfill({contentType: 'text/html', body: sourcePage(source, 0, count)});
  });
  await search(page);
  await started;
  await expect(page.locator('#search-message')).toHaveText('Searching models…');
  await search(page, 'new query');
  await expect(page.locator('#search-message')).toHaveText('Search complete.');
  const finished = ['MakerWorld', 'Printables', 'Thingiverse'].map(source => page.waitForEvent('requestfinished', {predicate: request => {
    const parameters = new URL(request.url()).searchParams;
    return parameters.get('q') === 'clip' && parameters.get('source') === source;
  }}));
  release();
  await Promise.all(finished);
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  await expect(page.locator('#search-results').getByRole('heading')).toHaveText(['Printables clip 0']);
  await expect(page.getByLabel('Search model sources')).toHaveValue('new query');
  await expect(page.locator('#search-message')).toHaveText('Search complete.');
});

test('expired search sessions never insert the login page as results', async ({page, context}) => {
  await context.clearCookies();
  await search(page, 'expired search');
  await expect(page.locator('#search-message')).toContainText('Search is unavailable.');
  await expect(page.locator('.result')).toHaveCount(0);
  await expect(page.getByLabel('Family password')).toHaveCount(0);
  await expect(page.getByLabel('Add a model link')).toBeVisible();
});

test('MakerWorld network failure preserves the query in its external fallback', async ({page}) => {
  await page.route('**/search/source?**', route => {
    const source = new URL(route.request().url()).searchParams.get('source');
    if (source === 'MakerWorld') return route.abort('failed');
    return route.fulfill({contentType: 'text/html', body: sourcePage(source, 0, 0)});
  });
  await search(page, 'cable clip & bin');
  await expect(page.getByRole('link', {name: 'Search on MakerWorld'})).toHaveAttribute('href', 'https://makerworld.com/en/search/models?keyword=cable+clip+%26+bin');
  await expect(page.locator('#search-message')).toContainText('Some model sources are unavailable.');
});

test('malformed continuation metadata cannot become usable search results', async ({page}) => {
  await page.route('**/search/source?**', route => {
    const source = new URL(route.request().url()).searchParams.get('source');
    let body = sourcePage(source, 0, source === 'MakerWorld' ? 1 : 0);
    if (source === 'MakerWorld') body = body.replace('data-next="12"', 'data-next="not-a-number"');
    return route.fulfill({contentType: 'text/html', body});
  });
  await search(page);
  await expect(page.locator('#search-message')).toContainText('Some model sources are unavailable.');
  await expect(page.locator('.result')).toHaveCount(0);
  await expect(page.getByRole('link', {name: 'Search on MakerWorld'})).toBeVisible();
});

test('late continuation responses cannot alter a newer query', async ({page}) => {
  let release;
  let notifyStarted;
  const held = new Promise(resolve => { release = resolve; });
  const started = new Promise(resolve => { notifyStarted = resolve; });
  await page.route('**/search/source?**', async route => {
    const parameters = new URL(route.request().url()).searchParams;
    const source = parameters.get('source');
    const offset = Number(parameters.get('offset'));
    const query = parameters.get('q');
    if (query === 'clip' && offset === 12) {
      notifyStarted();
      await held;
    }
    const count = query === 'new query' ? (source === 'Printables' ? 1 : 0) : (source === 'MakerWorld' ? 12 : 0);
    await route.fulfill({contentType: 'text/html', body: sourcePage(source, offset, count)});
  });
  await search(page);
  await expect(page.locator('.result')).toHaveCount(12);
  await page.locator('#search-more').click();
  await started;
  await search(page, 'new query');
  const headings = page.locator('#search-results').getByRole('heading');
  await expect(headings).toHaveText(['Printables clip 0']);
  const finished = page.waitForEvent('requestfinished', {predicate: request => {
    const parameters = new URL(request.url()).searchParams;
    return parameters.get('q') === 'clip' && parameters.get('offset') === '12';
  }});
  release();
  await finished;
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  await expect(headings).toHaveText(['Printables clip 0']);
  await expect(page.locator('#search-more')).toBeHidden();
  await expect(page.locator('#search-message')).toHaveText('Search complete.');
});

test('failed continuation retries the same page without duplicating successful sources', async ({page}) => {
  const requests = [];
  let makerworldAttempts = 0;
  await page.route('**/search/source?**', route => {
    const parameters = new URL(route.request().url()).searchParams;
    const source = parameters.get('source');
    const offset = Number(parameters.get('offset'));
    requests.push({source, offset});
    let count = source === 'Thingiverse' ? 0 : 12;
    if (offset > 0) count = source === 'Printables' ? 1 : (++makerworldAttempts === 1 ? null : 2);
    return route.fulfill({contentType: 'text/html', body: sourcePage(source, offset, count)});
  });
  await search(page);
  await expect(page.locator('.result')).toHaveCount(24);
  const initial = await page.locator('#search-results').getByRole('heading').allTextContents();
  const more = page.locator('#search-more');
  await more.click();
  await expect(page.locator('.result')).toHaveCount(25);
  await expect(page.locator('#search-message')).toContainText('Some model sources are unavailable.');
  await expect(more).toBeVisible();
  await expect(page.getByRole('link', {name: 'Search on MakerWorld'})).toHaveAttribute('href', 'https://makerworld.com/en/search/models?keyword=clip');
  await more.click();
  await expect(page.locator('#search-results').getByRole('heading')).toHaveText([...initial, 'Printables clip 12', 'MakerWorld clip 12', 'MakerWorld clip 13']);
  expect(requests.filter(request => request.source === 'MakerWorld').map(request => request.offset)).toEqual([0, 12, 12]);
  expect(requests.filter(request => request.source === 'Printables').map(request => request.offset)).toEqual([0, 12]);
  await expect(more).toBeHidden();
  await expect(page.locator('#search-message')).toHaveText('Search complete.');
});

test('continuation retains cards and blocks extra batches while loading', async ({page}) => {
  let release;
  let notifyStarted;
  const held = new Promise(resolve => { release = resolve; });
  const started = new Promise(resolve => { notifyStarted = resolve; });
  const nextRequests = [];
  await page.route('**/search/source?**', async route => {
    const parameters = new URL(route.request().url()).searchParams;
    const source = parameters.get('source');
    const offset = Number(parameters.get('offset'));
    if (offset > 0) {
      nextRequests.push({source, query: parameters.get('q')});
      if (nextRequests.length === 2) notifyStarted();
      await held;
    }
    const count = offset === 0 ? (source === 'Thingiverse' ? 0 : 12) : 0;
    await route.fulfill({contentType: 'text/html', body: sourcePage(source, offset, count)});
  });
  await search(page);
  await expect(page.locator('.result')).toHaveCount(24);
  await page.getByLabel('Search model sources').fill('not submitted');
  const more = page.locator('#search-more');
  await more.click();
  await started;
  await expect(more).toBeDisabled();
  await expect(page.locator('#search-message')).toHaveText('Loading more…');
  await expect(page.locator('.result')).toHaveCount(24);
  await more.evaluate(button => button.click());
  expect(nextRequests).toEqual([{source: 'MakerWorld', query: 'clip'}, {source: 'Printables', query: 'clip'}]);
  release();
  await expect(more).toBeHidden();
  await expect(page.locator('#search-message')).toHaveText('Search complete.');
});

test('continuation stops at the existing source offset limit', async ({page}) => {
  const offsets = [];
  await page.route('**/search/source?**', route => {
    const parameters = new URL(route.request().url()).searchParams;
    const source = parameters.get('source');
    const offset = Number(parameters.get('offset'));
    if (source === 'Printables') offsets.push(offset);
    const count = source === 'Printables' ? 12 : 0;
    let body = sourcePage(source, offset, count);
    if (source === 'Printables' && offset === 0) body = body.replace('data-next="12"', 'data-next="1200"');
    return route.fulfill({contentType: 'text/html', body});
  });
  await search(page);
  const more = page.locator('#search-more');
  await expect(more).toBeVisible();
  await more.click();
  await expect(page.locator('.result')).toHaveCount(24);
  await expect(more).toBeHidden();
  expect(offsets).toEqual([0, 1200]);
});

test('surrounding query whitespace is normalized for submitted and interactive continuation', async ({page}) => {
  const requests = [];
  await page.route('**/search/source?**', route => {
    const parameters = new URL(route.request().url()).searchParams;
    const source = parameters.get('source');
    const offset = Number(parameters.get('offset'));
    requests.push({source, offset, query: parameters.get('q')});
    const count = offset === 0 && source === 'Printables' ? 12 : 1;
    return route.fulfill({contentType: 'text/html', body: sourcePage(source, offset, count)});
  });
  await page.goto('/search?q=%20clip%20');
  await expect(page.getByLabel('Search model sources')).toHaveValue('clip');
  const more = page.getByRole('button', {name: 'Show more', exact: true});
  await more.click();
  await expect(page.locator('.result')).toHaveCount(13);
  expect(requests).toEqual([{source: 'Printables', offset: 12, query: 'clip'}]);
  requests.length = 0;
  await search(page, ' clip ');
  await expect(page.locator('.result')).toHaveCount(14);
  await more.click();
  await expect(page.locator('.result')).toHaveCount(15);
  expect(requests).toEqual([
    {source: 'MakerWorld', offset: 0, query: 'clip'},
    {source: 'Printables', offset: 0, query: 'clip'},
    {source: 'Thingiverse', offset: 0, query: 'clip'},
    {source: 'Printables', offset: 12, query: 'clip'}
  ]);
});

test('submitted search pages continue from their existing next source pages', async ({page}) => {
  await page.goto('/search?q=clip');
  await expect(page.getByLabel('Search model sources')).toHaveValue('clip');
  const cards = page.locator('.result[data-source="Printables"]');
  await expect(cards).toHaveCount(12);
  const more = page.getByRole('button', {name: 'Show more', exact: true});
  await expect(more).toBeVisible();
  const requested = page.waitForRequest(request => request.url().includes('/search/source?'));
  await more.click();
  const parameters = new URL((await requested).url()).searchParams;
  expect(parameters.get('offset')).toBe('12');
  expect(parameters.get('q')).toBe('clip');
  await expect(cards).toHaveCount(24);
});

test('one Show more appends a mixed batch and stops exhausted sources', async ({page}) => {
  const requests = [];
  await page.route('**/search/source?**', route => {
    const parameters = new URL(route.request().url()).searchParams;
    const source = parameters.get('source');
    const offset = Number(parameters.get('offset'));
    requests.push({source, offset});
    const count = offset === 0 ? 12 : {MakerWorld: 1, Printables: 0, Thingiverse: 2}[source];
    return route.fulfill({contentType: 'text/html', body: sourcePage(source, offset, count)});
  });
  await search(page);
  const initial = Array.from({length: 12}, (_, index) => ['MakerWorld', 'Printables', 'Thingiverse'].map(source => `${source} clip ${index}`)).flat();
  await expect(page.locator('#search-results').getByRole('heading')).toHaveText(initial);
  const more = page.getByRole('button', {name: 'Show more', exact: true});
  await expect(more).toHaveCount(1);
  await more.click();
  await expect(page.locator('#search-results').getByRole('heading')).toHaveText([
    ...initial, 'MakerWorld clip 12', 'Thingiverse clip 12', 'Thingiverse clip 13'
  ]);
  await expect(more).toBeHidden();
  expect(requests.filter(request => request.offset === 12).map(request => request.source).sort()).toEqual(['MakerWorld', 'Printables', 'Thingiverse']);
});

test('search distinguishes empty, partial and total failure with one summary', async ({page}) => {
  const message = page.locator('#search-message');
  await expect(message).toBeEmpty();
  for (const scenario of [
    {counts: {MakerWorld: 0, Printables: 0, Thingiverse: 0}, message: 'No models found.', models: 0, fallback: false},
    {counts: {MakerWorld: null, Printables: 1, Thingiverse: 0}, message: 'Some model sources are unavailable.', models: 1, fallback: true},
    {counts: {MakerWorld: null, Printables: null, Thingiverse: null}, message: 'Search is unavailable.', models: 0, fallback: true}
  ]) {
    await page.unroute('**/search/source?**');
    await page.route('**/search/source?**', route => {
      const source = new URL(route.request().url()).searchParams.get('source');
      return route.fulfill({contentType: 'text/html', body: sourcePage(source, 0, scenario.counts[source])});
    });
    await search(page, 'cable clip & bin');
    await expect(message).toContainText(scenario.message);
    await expect(page.locator('#search-results .result')).toHaveCount(scenario.models);
    await expect(page.getByLabel('Add a model link')).toBeVisible();
    const fallback = page.getByRole('link', {name: 'Search on MakerWorld'});
    if (scenario.fallback) {
      await expect(fallback).toHaveAttribute('href', 'https://makerworld.com/en/search/models?keyword=cable+clip+%26+bin');
    } else await expect(fallback).toBeHidden();
  }
  await expect(page.locator('#search-results')).not.toHaveAttribute('aria-live');
});

test('initial search mixes sources while preserving their own result order', async ({page}) => {
  const counts = {MakerWorld: 2, Printables: 2, Thingiverse: 1};
  const started = new Set();
  let release;
  const allStarted = new Promise(resolve => { release = resolve; });
  await page.route('**/search/source?**', async route => {
    const source = new URL(route.request().url()).searchParams.get('source');
    started.add(source);
    if (started.size === 3) release();
    await allStarted;
    await route.fulfill({contentType: 'text/html', body: sourcePage(source, 0, counts[source])});
  });
  await search(page);
  await expect(page.locator('#search-results').getByRole('heading')).toHaveText([
    'MakerWorld clip 0', 'Printables clip 0', 'Thingiverse clip 0', 'MakerWorld clip 1', 'Printables clip 1'
  ]);
});

test('long creator names wrap inside search cards at phone width', async ({page}) => {
  const creator = 'UnbrokenCreatorName'.repeat(30);
  await page.setViewportSize({width: 390, height: 844});
  await page.route('**/search/source?**', async route => {
    const source = new URL(route.request().url()).searchParams.get('source');
    if (source !== 'Printables') return route.fulfill({contentType: 'text/html', body: sourcePage(source, 0, 0)});
    const response = await route.fetch();
    const body = (await response.text()).replace('</h2>', `</h2><small>by ${creator}</small>`);
    await route.fulfill({response, body});
  });
  await search(page);
  const details = page.locator('.result .model-details').first();
  await expect(details.locator('small')).toHaveText(`by ${creator}`);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
  const textBounds = await details.evaluate(element => {
    const bounds = element.getBoundingClientRect();
    const range = document.createRange();
    range.selectNodeContents(element.querySelector('small'));
    return {left: bounds.left, right: bounds.right, lines: [...range.getClientRects()].map(rect => ({left: rect.left, right: rect.right}))};
  });
  for (const line of textBounds.lines) {
    expect(line.left).toBeGreaterThanOrEqual(textBounds.left);
    expect(line.right).toBeLessThanOrEqual(textBounds.right);
  }
});

test('search cards form one readable column on phone and wide screens', async ({page}) => {
  await search(page);
  const cards = page.locator('#search-results .result');
  await expect(cards).toHaveCount(12);
  for (const width of [390, 1280]) {
    await page.setViewportSize({width, height: 900});
    const bounds = await cards.evaluateAll(models => models.map(model => {
      const {x, y, width, height} = model.getBoundingClientRect();
      return {x, y, width, height};
    }));
    const listWidth = (await page.locator('#search-results').boundingBox()).width;
    expect(bounds[0].width).toBeGreaterThanOrEqual(listWidth - 2);
    for (let index = 1; index < bounds.length; index++) {
      expect(bounds[index].x).toBe(bounds[0].x);
      expect(bounds[index].width).toBe(bounds[0].width);
      expect(bounds[index].y).toBeGreaterThanOrEqual(bounds[index - 1].y + bounds[index - 1].height);
    }
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width);
    expect((await cards.first().getByRole('button').boundingBox()).height).toBeGreaterThanOrEqual(44);
    await page.getByLabel('Search model sources').focus();
    await page.keyboard.press('Tab');
    expect(await page.getByRole('button', {name: 'Search', exact: true}).evaluate(button => getComputedStyle(button).outlineStyle)).toBe('solid');
    await page.screenshot({path: `/tmp/print-next-single-column-${width === 390 ? 'phone' : 'wide'}-search.png`, fullPage: true});
  }
});
