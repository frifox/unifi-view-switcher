const TOKEN = 'viewport.token';

export const setToken = (token) => localStorage.setItem(TOKEN, token);
export const clearToken = () => localStorage.removeItem(TOKEN);
export function authHeaders() {
  const token = localStorage.getItem(TOKEN);
  return token ? { Authorization: `Bearer ${token}` } : {};
}

// The app registers here to hear that the token was refused.
let onRejected = () => {};
export const whenRejected = (fn) => { onRejected = fn; };
export function rejected() {
  clearToken();
  onRejected();
}

export async function api(path, method = 'GET', body) {
  const res = await fetch(path, {
    method,
    headers: { ...authHeaders(), ...(method === 'GET' ? {} : { 'Content-Type': 'application/json' }) },
    body: method === 'GET' ? undefined : JSON.stringify(body || {}),
  });
  const data = await res.json().catch(() => null);
  if (res.status === 401 && path !== '/api/login') {
    rejected();
    throw new Error('sign in required');
  }
  if (!res.ok) throw new Error(data?.error || `HTTP ${res.status}`);
  return data;
}
