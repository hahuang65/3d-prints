'use strict';
const statusMessage = document.querySelector('#status');
const removeDelay = 5000;
if ('serviceWorker' in navigator) navigator.serviceWorker.register('/static/sw.js', {scope: '/'}).catch(() => {});

function announce(message) {
  statusMessage.replaceChildren(document.createTextNode(message));
}

function announceActionResult() {
  const message = statusMessage.textContent.trim();
  if (!message) return;
  statusMessage.replaceChildren();
  requestAnimationFrame(() => {
    announce(message);
    const target = document.getElementById(location.hash.slice(1));
    if (target) {
      target.tabIndex = -1;
      target.focus();
    } else {
      statusMessage.focus();
    }
    const cleanURL = new URL(location.href);
    cleanURL.searchParams.delete('notice');
    history.replaceState(history.state, '', cleanURL.pathname + cleanURL.search + cleanURL.hash);
  });
}

announceActionResult();

function delayedRemoval(form) {
  const entry = form.closest('.entry');
  entry.hidden = true;
  announce('Removed from the queue. ');
  const undo = document.createElement('button');
  undo.textContent = 'Undo';
  statusMessage.append(undo);
  const timer = setTimeout(async () => {
    try {
      const response = await fetch(form.action, {method: 'POST', headers: {'Accept': 'application/json'}, body: new URLSearchParams(new FormData(form))});
      if (!response.ok) throw new Error('Removal failed');
      location.reload();
    } catch {
      entry.hidden = false;
      announce('Unable to save removal. Try again.');
    }
  }, removeDelay);
  undo.addEventListener('click', () => {
    clearTimeout(timer);
    entry.hidden = false;
    announce('Removal undone.');
  }, {once: true});
}

document.querySelectorAll('.remove-form').forEach(form => {
  form.addEventListener('submit', event => {
    event.preventDefault();
    delayedRemoval(form);
  });
});
