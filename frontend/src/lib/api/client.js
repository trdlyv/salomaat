const API_BASE = '/api/v1';

function getToken() {
  return localStorage.getItem('cyberstay_token') || '';
}

async function request(path, options = {}) {
  const headers = { ...(options.headers || {}) };
  const token = getToken();
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }
  if (!(options.body instanceof FormData) && !headers['Content-Type']) {
    headers['Content-Type'] = 'application/json';
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  const payload = await res.json().catch(() => ({
    success: false,
    error: { code: 'NETWORK_ERROR', message: 'Serverdan javob olinmadi' },
  }));

  if (!res.ok || !payload.success) {
    const msg = payload?.error?.message || `Xatolik (${res.status})`;
    const err = new Error(msg);
    err.code = payload?.error?.code || 'API_ERROR';
    err.status = res.status;
    throw err;
  }

  return payload;
}

export const api = {
  // Auth
  register: (body) => request('/auth/register', { method: 'POST', body: JSON.stringify(body) }),
  login: (body) => request('/auth/login', { method: 'POST', body: JSON.stringify(body) }),
  me: () => request('/auth/me'),

  // Users
  lookupUser: (query) => {
    const param = /^\d+$/.test(String(query).trim())
      ? `id=${encodeURIComponent(query.trim())}`
      : `login=${encodeURIComponent(query.trim())}`;
    return request(`/users/lookup?${param}`);
  },
  getUser: (id) => request(`/users/${id}`),
  updateMe: (body) => request('/users/me', { method: 'PATCH', body: JSON.stringify(body) }),

  // Regions
  listRegions: (all = false) => request(`/regions${all ? '?all=true' : ''}`),
  createRegion: (body) => request('/admin/regions', { method: 'POST', body: JSON.stringify(body) }),
  updateRegion: (id, body) => request(`/admin/regions/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteRegion: (id) => request(`/admin/regions/${id}`, { method: 'DELETE' }),

  // Features
  listFeatures: () => request('/features'),
  adminListFeatures: () => request('/admin/features'),
  createFeature: (body) => request('/admin/features', { method: 'POST', body: JSON.stringify(body) }),
  updateFeature: (id, body) => request(`/admin/features/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),

  // Properties & Media
  listProperties: (params = {}) => {
    const qs = new URLSearchParams();
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== '') {
        qs.set(k, String(v));
      }
    });
    const str = qs.toString();
    return request(`/properties${str ? `?${str}` : ''}`);
  },
  getProperty: (id) => request(`/properties/${id}`),
  createProperty: (body) => request('/admin/properties', { method: 'POST', body: JSON.stringify(body) }),
  updateProperty: (id, body) => request(`/admin/properties/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteProperty: (id) => request(`/admin/properties/${id}`, { method: 'DELETE' }),
  uploadPropertyMedia: (id, files) => {
    const fd = new FormData();
    for (const f of files) {
      fd.append('files', f);
    }
    return request(`/admin/properties/${id}/media`, { method: 'POST', body: fd });
  },
  deletePropertyMedia: (propId, mediaId) =>
    request(`/admin/properties/${propId}/media/${mediaId}`, { method: 'DELETE' }),

  // Ratings (0.1 - 5.0)
  submitRating: (body) => request('/ratings', { method: 'POST', body: JSON.stringify(body) }),
  getUserRatings: (id) => request(`/ratings/user/${id}`),
  getPropertyRatings: (id) => request(`/ratings/property/${id}`),

  // Admin Users
  adminListUsers: (params = {}) => {
    const qs = new URLSearchParams();
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== '') qs.set(k, String(v));
    });
    const str = qs.toString();
    return request(`/admin/users${str ? `?${str}` : ''}`);
  },
  adminFindUser: (query) => request(`/admin/users/find?query=${encodeURIComponent(query)}`),
  adminGrantPrivilege: (userId, body) =>
    request(`/admin/users/${userId}/privileges`, { method: 'POST', body: JSON.stringify(body) }),
  adminRevokePrivilege: (userId, key) =>
    request(`/admin/users/${userId}/privileges/${encodeURIComponent(key)}`, { method: 'DELETE' }),
  adminBlockUser: (userId, body) =>
    request(`/admin/users/${userId}/block`, { method: 'PATCH', body: JSON.stringify(body) }),
  adminUpdateUserExtraData: (userId, extraData) =>
    request(`/admin/users/${userId}/extra-data`, {
      method: 'PATCH',
      body: JSON.stringify({ extra_data: extraData }),
    }),

  // Support / Contact Admin
  getSupportInfo: () => request('/support/info'),
  sendSupportMessage: (body) => request('/support/messages', { method: 'POST', body: JSON.stringify(body) }),
  listMySupportMessages: () => request('/support/my'),
  adminListSupportMessages: (status = '') =>
    request(`/admin/support/messages${status ? `?status=${encodeURIComponent(status)}` : ''}`),
  adminReplySupportMessage: (id, body) =>
    request(`/admin/support/messages/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),

  // Taxi Service
  createTaxiRide: (body) => request('/taxi/rides', { method: 'POST', body: JSON.stringify(body) }),
  listMyTaxiRides: () => request('/taxi/my'),
  adminListTaxiRides: () => request('/admin/taxi/rides'),
  adminUpdateTaxiRide: (id, status) =>
    request(`/admin/taxi/rides/${id}`, { method: 'PATCH', body: JSON.stringify({ status }) }),

  // AI Assistant
  askAI: (question) => request('/ai/ask', { method: 'POST', body: JSON.stringify({ question }) }),
};
