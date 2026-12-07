import { writable, derived } from 'svelte/store';
import { api } from '../api/client.js';

const initialToken = typeof localStorage !== 'undefined' ? localStorage.getItem('cyberstay_token') || '' : '';

export const authToken = writable(initialToken);
export const currentUser = writable(null);
export const authLoading = writable(false);

export const isAuthenticated = derived(currentUser, ($u) => Boolean($u));
export const isAdmin = derived(currentUser, ($u) => $u?.role === 'admin');

export function hasPrivilege(user, key) {
  if (!user) return false;
  if (user.role === 'admin') return true;
  return Boolean(user.privileges?.some((p) => p.privilege_key === key));
}

export async function initAuth() {
  const token = localStorage.getItem('cyberstay_token');
  if (!token) return;
  authLoading.set(true);
  try {
    const res = await api.me();
    currentUser.set(res.data);
  } catch {
    logout();
  } finally {
    authLoading.set(false);
  }
}

export function setSession(token, user) {
  localStorage.setItem('cyberstay_token', token);
  authToken.set(token);
  currentUser.set(user);
}

export function logout() {
  localStorage.removeItem('cyberstay_token');
  authToken.set('');
  currentUser.set(null);
}
