export class APIError extends Error {
  constructor(status, code, message, retryAfterSeconds = null) {
    super(message);
    this.name = 'APIError';
    this.status = status;
    this.code = code;
    this.retryAfterSeconds = retryAfterSeconds;
  }
}

// One instance per browser tab. No persistence and no cross-tab coordination.
export function createAuthClient(fetchImpl = globalThis.fetch.bind(globalThis)) {
  let accessToken = null;
  let tail = Promise.resolve();

  // Serialize Users Service calls, including refresh and cookie mutations.
  function enqueue(operation) {
    const result = tail.then(operation);
    tail = result.then(() => undefined, () => undefined);
    return result;
  }

  async function send(path, { method = 'GET', body, bearer = false } = {}) {
    const headers = new Headers();
    if (method === 'POST') headers.set('X-CSRF-Protection', '1');
    if (body !== undefined) headers.set('Content-Type', 'application/json');
    if (bearer) {
      if (!accessToken) throw new APIError(401, 'unauthorized', 'Sign in required');
      headers.set('Authorization', `Bearer ${accessToken}`);
    }
    const response = await fetchImpl(path, {
      method, headers, credentials: 'same-origin', cache: 'no-store',
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    if (response.status === 204) return undefined;

    const text = await response.text();
    let data;
    try { data = text ? JSON.parse(text) : undefined; } catch { /* Proxy may return HTML. */ }
    if (!response.ok) {
      const retryAfter = response.headers.get('Retry-After');
      const seconds = retryAfter && /^\d+$/.test(retryAfter) ? Number(retryAfter) : null;
      throw new APIError(
        response.status,
        typeof data?.code === 'string' ? data.code : 'http_error',
        typeof data?.error === 'string' ? data.error : `HTTP ${response.status}`,
        seconds,
      );
    }
    if (data === undefined) throw new Error('Expected a JSON response');
    return data;
  }

  async function refresh() {
    try {
      const pair = await send('/auth/refresh', { method: 'POST' });
      if (typeof pair.access_token !== 'string' || !pair.access_token || pair.token_type !== 'Bearer') {
        throw new Error('Invalid token response');
      }
      accessToken = pair.access_token;
    } catch (error) {
      accessToken = null;
      throw error;
    }
  }

  async function profile() {
    try {
      return await send('/users/me', { bearer: true });
    } catch (error) {
      if (error instanceof APIError && [401, 404].includes(error.status)) accessToken = null;
      throw error;
    }
  }

  async function getMe() {
    // No automatic resurrection after logout or failed refresh.
    if (!accessToken) throw new APIError(401, 'unauthorized', 'Sign in required');
    try {
      return await profile();
    } catch (error) {
      if (!(error instanceof APIError) || error.status !== 401) throw error;
      await refresh();
      return profile(); // One retry, never recursively call getMe().
    }
  }

  return {
    bootstrap: () => enqueue(async () => {
      await refresh();
      return profile();
    }),
    register: (email, password) => enqueue(() => send('/auth/register', {
      method: 'POST', body: { email, password },
    })),
    login: (email, password) => enqueue(async () => {
      accessToken = null;
      const pair = await send('/auth/login', { method: 'POST', body: { email, password } });
      if (typeof pair.access_token !== 'string' || !pair.access_token || pair.token_type !== 'Bearer') {
        throw new Error('Invalid token response');
      }
      accessToken = pair.access_token;
      return profile();
    }),
    getMe: () => enqueue(getMe),
    changePassword: (currentPassword, newPassword) => enqueue(async () => {
      await send('/auth/change-password', {
        method: 'POST', bearer: true,
        body: { current_password: currentPassword, new_password: newPassword },
      });
      accessToken = null;
    }),
    logout: () => enqueue(async () => {
      try { await send('/auth/logout', { method: 'POST' }); }
      finally { accessToken = null; }
    }),
  };
}
