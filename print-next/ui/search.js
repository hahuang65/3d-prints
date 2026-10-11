'use strict';
const searchForm = document.querySelector('#search-form');
const searchInput = searchForm?.querySelector('[name="q"]');
const results = document.querySelector('#search-results');
const searchMessage = document.querySelector('#search-message');
const makerworldSearch = document.querySelector('#makerworld-search');
const searchMore = document.querySelector('#search-more');
const modelSources = ['MakerWorld', 'Printables', 'Thingiverse'];
const maxSearchOffset = 1200;
const searchBoundaryWhitespace = /^[\s\u0085]+|[\s\u0085]+$/g;
let searchGeneration = 0;
let sourceStates = [...document.querySelectorAll('.source-state')].map(readSourceState);
let searchQuery = normalizeSearchQuery(searchInput?.value || '');

function normalizeSearchQuery(query) {
  return query.replace(searchBoundaryWhitespace, '');
}

function readSourceState(element) {
  const {source, more, failed} = element.dataset;
  const next = Number(element.dataset.next);
  if (!modelSources.includes(source) || !/^\d+$/.test(element.dataset.next || '') || !Number.isSafeInteger(next) || !['true', 'false'].includes(more) || !['true', 'false'].includes(failed)) throw new Error('Invalid search response');
  return {source, next, failed: failed === 'true', more: more === 'true' && next <= maxSearchOffset};
}

async function loadSource(source, query, offset = 0) {
  try {
    const values = new URLSearchParams({source, q: query, offset});
    const response = await fetch(`/search/source?${values}`);
    if (!response.ok || response.redirected) throw new Error('Search unavailable');
    const fragment = new DOMParser().parseFromString(await response.text(), 'text/html');
    const sourcePage = fragment.querySelector('.source-page');
    if (!sourcePage || sourcePage.dataset.source !== source) throw new Error('Invalid search response');
    if (sourcePage.dataset.failed === 'true') throw new Error('Source unavailable');
    return {...readSourceState(sourcePage), cards: [...sourcePage.querySelectorAll('.result')]};
  } catch {
    return {source, cards: [], failed: true, next: offset, more: offset > 0};
  }
}

function renderCards(pages, append = false) {
  const list = append ? results.querySelector('.results') : document.createElement('div');
  list.className = 'results';
  list.setAttribute('role', 'list');
  list.setAttribute('aria-label', 'Search results');
  const length = Math.max(0, ...pages.map(page => page.cards.length));
  for (let index = 0; index < length; index++) {
    for (const page of pages) {
      if (!page.cards[index]) continue;
      page.cards[index].setAttribute('role', 'listitem');
      list.append(page.cards[index]);
    }
  }
  if (!append) results.replaceChildren(list);
}

function showSearchNotice(pages, query) {
  const failures = pages.filter(page => page.failed);
  const count = results.querySelectorAll('.result').length;
  if (failures.length === pages.length) searchMessage.textContent = 'Search is unavailable. Try again or add a model link.';
  else if (failures.length) searchMessage.textContent = 'Some model sources are unavailable. Try again or use the available results.';
  else if (!count) searchMessage.textContent = 'No models found. Try fewer words or add a model link.';
  else searchMessage.textContent = 'Search complete.';
  makerworldSearch.hidden = !failures.some(page => page.source === 'MakerWorld');
  makerworldSearch.href = `https://makerworld.com/en/search/models?${new URLSearchParams({keyword: query})}`;
}

if (searchForm) {
  searchForm.addEventListener('submit', async event => {
    event.preventDefault();
    const query = normalizeSearchQuery(searchInput.value);
    searchInput.value = query;
    if (!searchForm.reportValidity()) return;
    const generation = ++searchGeneration;
    searchQuery = query;
    sourceStates = [];
    searchMore.hidden = true;
    renderCards([]);
    searchMessage.textContent = 'Searching models…';
    makerworldSearch.hidden = true;
    const pages = await Promise.all(modelSources.map(source => loadSource(source, query)));
    if (generation !== searchGeneration) return;
    renderCards(pages);
    sourceStates = pages;
    searchMore.hidden = !sourceStates.some(state => state.more);
    searchMore.disabled = false;
    showSearchNotice(sourceStates, query);
  });
  searchMore.addEventListener('click', async () => {
    const generation = searchGeneration;
    const query = searchQuery;
    searchMore.disabled = true;
    searchMessage.textContent = 'Loading more…';
    const pages = await Promise.all(sourceStates.filter(state => state.more).map(state => loadSource(state.source, query, state.next)));
    if (generation !== searchGeneration) return;
    renderCards(pages, true);
    sourceStates = sourceStates.map(state => pages.find(page => page.source === state.source) || state);
    searchMore.hidden = !sourceStates.some(state => state.more);
    searchMore.disabled = false;
    showSearchNotice(sourceStates, query);
  });
}
