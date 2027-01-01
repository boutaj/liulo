// Remembers who is logged in: { user, token, refreshToken }, or null.
// It is kept in localStorage, so a page reload stays logged in.
const KEY = "liulo.session";

let onChange = () => {};

export function getSession() {
  return JSON.parse(localStorage.getItem(KEY));
}

export function saveSession(session) {
  localStorage.setItem(KEY, JSON.stringify(session));
  onChange(session);
}

export function clearSession() {
  localStorage.removeItem(KEY);
  onChange(null);
}

// App.jsx uses this to update the screen after a login or logout.
export function onSessionChange(callback) {
  onChange = callback;
}
