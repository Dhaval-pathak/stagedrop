const rawBase = import.meta.env.VITE_API_BASE;
export const API_BASE =
  rawBase !== undefined ? rawBase : (import.meta.env.DEV ? 'http://localhost:3000' : '');

export const ADMIN_TOKEN_KEY = 'stagedrop_admin_token';
export const ACTIVE_TAB_KEY = 'stagedrop_active_tab';

export function getAdminToken() {
  try {
    return localStorage.getItem(ADMIN_TOKEN_KEY) || '';
  } catch {
    return '';
  }
}

export function setAdminToken(token) {
  try {
    if (token) {
      localStorage.setItem(ADMIN_TOKEN_KEY, token);
    }
  } catch {
    // ignore storage quota errors
  }
}

export function clearAdminSession() {
  try {
    localStorage.removeItem(ADMIN_TOKEN_KEY);
    if (localStorage.getItem(ACTIVE_TAB_KEY) === 'admin') {
      localStorage.removeItem(ACTIVE_TAB_KEY);
    }
  } catch {
    // ignore
  }
}

export function adminAuthHeaders(extra = {}) {
  const token = getAdminToken();
  return token ? { ...extra, Authorization: `Bearer ${token}` } : extra;
}

export async function fetchJSON(url, options) {
  const res = await fetch(url, options);
  if (!res.ok) {
    const err = new Error(`HTTP ${res.status}`);
    err.status = res.status;
    throw err;
  }
  return res.json();
}

export function formatINR(val) {
  const num = parseFloat(val);
  if (Number.isNaN(num)) return '₹0';
  return `₹${num.toLocaleString('en-IN', { maximumFractionDigits: 0 })}`;
}
