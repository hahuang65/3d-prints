'use strict';
const list = document.querySelector('#queue-list');
const reorder = document.querySelector('#reorder');
const saveOrder = document.querySelector('#save-order');
let draggedEntry;

function setReorder(active) {
  document.body.classList.toggle('reordering', active);
  reorder.hidden = active;
  saveOrder.hidden = !active;
  document.querySelector('#reorder-help').hidden = !active;
  document.querySelectorAll('.drag-handle').forEach(handle => {handle.hidden = !active;});
}

if (reorder) {
  reorder.addEventListener('click', () => setReorder(true));
  saveOrder.addEventListener('click', async () => {
    const values = new URLSearchParams({csrf: document.querySelector('main').dataset.csrf});
    list.querySelectorAll('.entry').forEach(entry => values.append('id', entry.dataset.id));
    saveOrder.disabled = true;
    try {
      const response = await fetch('/queue/reorder', {method: 'POST', headers: {'Accept': 'application/json'}, body: values});
      if (!response.ok) throw new Error('Reorder failed');
      const nextLabel = list.querySelector('.next-print');
      if (nextLabel) list.querySelector('.entry .model-link > span:last-child').prepend(nextLabel);
      setReorder(false);
      document.querySelector('#status').textContent = 'Priority order saved.';
    } catch {
      document.querySelector('#status').textContent = 'Unable to save order. Try again.';
    } finally {saveOrder.disabled = false;}
  });
  document.querySelectorAll('.drag-handle').forEach(handle => {
    handle.addEventListener('pointerdown', event => {
      event.preventDefault();
      draggedEntry = handle.closest('.entry');
      draggedEntry.classList.add('dragging');
      handle.setPointerCapture(event.pointerId);
    });
    handle.addEventListener('pointermove', event => {
      if (!draggedEntry) return;
      const target = document.elementFromPoint(event.clientX, event.clientY)?.closest('.entry');
      if (target && target !== draggedEntry) {
        const midpoint = target.getBoundingClientRect().top + target.offsetHeight / 2;
        list.insertBefore(draggedEntry, event.clientY < midpoint ? target : target.nextSibling);
      }
      const edge = 70;
      if (event.clientY < edge) window.scrollBy(0, -12);
      if (event.clientY > innerHeight - edge) window.scrollBy(0, 12);
    });
    const finish = () => {
      draggedEntry?.classList.remove('dragging');
      draggedEntry = null;
    };
    handle.addEventListener('pointerup', finish);
    handle.addEventListener('pointercancel', finish);
  });
}
