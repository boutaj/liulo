// Sends requests to the backend.
import { clearSession, getSession, saveSession } from "./session";

const OFFLINE = "Líu Lo isn't available right now. Try again in a moment.";

function apiError(status, message) {
  return Object.assign(new Error(message), { status });
}

async function send(method, path, { body, token }) {
  const headers = {};
  if (body) headers["Content-Type"] = "application/json";
  if (token) headers.Authorization = `Bearer ${token}`;

  let response;
  try {
    response = await fetch(path, { method, headers, body: body && JSON.stringify(body) });
  } catch {
    throw apiError(0, OFFLINE);
  }

  // Some responses have no JSON body, for example 204 after a delete
  const data = await response.json().catch(() => null);

  if (!response.ok) {
    throw apiError(response.status, data?.error ?? OFFLINE);
  }
  return data;
}

// Gets a new access token. If that is refused, the user has to log in again.
async function refreshAccessToken() {
  const session = getSession();
  try {
    const { token } = await send("POST", "/api/refresh", { token: session.refreshToken });
    saveSession({ ...session, token });
    return token;
  } catch (error) {
    if (error.status === 401) clearSession();
    throw error;
  }
}

// auth: true  -> send the access token of the logged-in user
// token       -> send exactly this token
export async function request(method, path, { body, token, auth = false } = {}) {
  if (!auth) return send(method, path, { body, token });

  try {
    return await send(method, path, { body, token: getSession()?.token });
  } catch (error) {
    // 401 means the access token is too old: get a new one and try once more
    if (error.status !== 401 || !getSession()) throw error;
    return send(method, path, { body, token: await refreshAccessToken() });
  }
}
