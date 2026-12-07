import { writable } from 'svelte/store';

export const toasts = writable([]);

let nextId = 1;

export function pushToast(message, type = 'info', duration = 3500) {
  const id = nextId++;
  toasts.update((list) => [...list, { id, message, type }]);
  setTimeout(() => {
    toasts.update((list) => list.filter((t) => t.id !== id));
  }, duration);
}
