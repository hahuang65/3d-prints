import {test, expect} from './household-test.js';

const sources = ['MakerWorld', 'Printables', 'Thingiverse'];

function sourcePage(source, offset) {
  const more = source === 'Printables' && offset === 0;
  return `<section class="source-page" data-source="${source}" data-next="${offset + 12}" data-more="${more}" data-failed="false"></section>`;
}

for (const {name, boundary} of [
  {name: 'U+FEFF', boundary: '\uFEFF'},
  {name: 'U+0085', boundary: '\u0085'},
  {name: 'Unicode spaces', boundary: '\t\n\u00A0\u1680\u2000\u200A\u2028\u2029\u202F\u205F\u3000'}
]) {
  test(`${name} boundaries use the same query for submitted and interactive continuation`, async ({page}) => {
    const requests = [];
    await page.route('https://media.printables.com/**', route => route.abort());
    await page.route('**/search/source?**', route => {
      const parameters = new URL(route.request().url()).searchParams;
      const source = parameters.get('source');
      const offset = Number(parameters.get('offset'));
      requests.push({source, offset, query: parameters.get('q')});
      return route.fulfill({contentType: 'text/html', body: sourcePage(source, offset)});
    });
    const query = `${boundary}clip${boundary}`;
    await page.goto(`/search?${new URLSearchParams({q: query})}`);
    await expect(page.getByLabel('Search model sources')).toHaveValue('clip');
    const more = page.getByRole('button', {name: 'Show more', exact: true});
    await more.click();
    await expect(more).toBeHidden();
    expect(requests).toEqual([{source: 'Printables', offset: 12, query: 'clip'}]);
    requests.length = 0;
    await page.getByLabel('Search model sources').fill(query);
    await page.getByRole('button', {name: 'Search', exact: true}).click();
    await expect(more).toBeVisible();
    await more.click();
    await expect(more).toBeHidden();
    expect(requests).toEqual([
      ...sources.map(source => ({source, offset: 0, query: 'clip'})),
      {source: 'Printables', offset: 12, query: 'clip'}
    ]);
  });
}

for (const {name, query} of [
  {name: 'empty', query: ''},
  {name: 'ordinary spaces', query: '   '},
  {name: 'U+FEFF', query: '\uFEFF'},
  {name: 'U+0085', query: '\u0085'},
  {name: 'mixed boundaries', query: '\uFEFF \u0085\u3000'}
]) {
  test(`${name} normalized empty input uses native validation without source requests`, async ({page}) => {
    const requests = [];
    await page.route('**/search/source?**', route => {
      requests.push(route.request().url());
      const source = new URL(route.request().url()).searchParams.get('source');
      return route.fulfill({contentType: 'text/html', body: sourcePage(source, 12)});
    });
    await page.goto('/search');
    const input = page.getByLabel('Search model sources');
    await input.fill(query);
    await page.getByRole('button', {name: 'Search', exact: true}).click();
    await expect(input).toHaveValue('');
    expect(await input.evaluate(element => element.validity.valueMissing)).toBe(true);
    await expect(page.locator('#search-message')).toBeEmpty();
    expect(requests).toEqual([]);
  });
}
