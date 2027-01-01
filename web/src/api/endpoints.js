// Every backend route lives here. New or changed route in Go? Change only this file.
import { request } from "./client";

const LIUS = import.meta.env.VITE_LIUS_PATH || "/api/lius";

export const api = {
  // Users
  signUp: (email, password) => request("POST", "/api/users", { body: { email, password } }),
  updateUser: (email, password) =>
    request("PUT", "/api/users", { body: { email, password }, auth: true }),

  // Login
  login: (email, password) => request("POST", "/api/login", { body: { email, password } }),
  logout: (refreshToken) => request("POST", "/api/revoke", { token: refreshToken }),

  // Líus
  listLius: async () => (await request("GET", LIUS)) ?? [], // an empty list arrives as null
  createLiu: (body) => request("POST", LIUS, { body: { body }, auth: true }),
  deleteLiu: (id) => request("DELETE", `${LIUS}/${id}`, { auth: true }),
};
