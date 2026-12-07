import { writable } from 'svelte/store';

function getCurrentPath() {
  if (typeof window === 'undefined') return '/';
  return window.location.pathname || '/';
}

export const currentPath = writable(getCurrentPath());

if (typeof window !== 'undefined') {
  window.addEventListener('popstate', () => {
    currentPath.set(getCurrentPath());
  });
}

export function navigate(path) {
  if (typeof window === 'undefined') return;
  const current = window.location.pathname + window.location.search;
  if (current !== path) {
    window.history.pushState({}, '', path);
    currentPath.set(window.location.pathname || '/');
    window.scrollTo({ top: 0, behavior: 'smooth' });
  }
}

export function matchRoute(path) {
  if (path === '/' || path === '') return { name: 'home', params: {} };
  if (path === '/users/lookup') return { name: 'user-lookup', params: {} };
  if (path === '/contact-admin') return { name: 'contact-admin', params: {} };
  if (path === '/taxi') return { name: 'taxi', params: {} };
  if (path === '/ai') return { name: 'ai', params: {} };
  if (path === '/auth/login') return { name: 'login', params: {} };
  if (path === '/auth/register') return { name: 'register', params: {} };
  if (path === '/admin') return { name: 'admin', params: {} };

  const propMatch = path.match(/^\/property\/(\d+)$/);
  if (propMatch) return { name: 'property-detail', params: { id: propMatch[1] } };

  const userMatch = path.match(/^\/users\/(\d+)$/);
  if (userMatch) return { name: 'user-profile', params: { id: userMatch[1] } };

  return { name: 'home', params: {} };
}
