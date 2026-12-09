const API_BASE = '/api';

async function request(path, options = {}) {
  const token = localStorage.getItem('token');
  const headers = { 'Content-Type': 'application/json', ...options.headers };
  if (token) headers['Authorization'] = `Bearer ${token}`;

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  const data = res.headers.get('content-type')?.includes('json')
    ? await res.json()
    : null;

  if (!res.ok) {
    throw new Error(data?.error || `Request failed (${res.status})`);
  }
  return data;
}

export const api = {
  register: (email, password, name) =>
    request('/auth/register', { method: 'POST', body: JSON.stringify({ email, password, name }) }),

  login: (email, password) =>
    request('/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) }),

  createUrl: (url, customAlias, expiresAt) =>
    request('/urls', {
      method: 'POST',
      body: JSON.stringify({
        url,
        ...(customAlias ? { custom_alias: customAlias } : {}),
        ...(expiresAt ? { expires_at: expiresAt } : {}),
      }),
    }),

  listUrls: (page = 1, limit = 20) =>
    request(`/urls?page=${page}&limit=${limit}`),

  getUrl: (id) => request(`/urls/${id}`),

  deleteUrl: (id) => request(`/urls/${id}`, { method: 'DELETE' }),

  getStats: (id, page = 1, limit = 20) =>
    request(`/urls/${id}/stats?page=${page}&limit=${limit}`),
};
