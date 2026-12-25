/** Every route: its URL and who may open it ("*" = any signed-in user, or a role name). */
export default {
  HOME: { PATH: "/", PERMISSION: "*" },
  LOGIN: { PATH: "/login", PERMISSION: "*" },
  PROFILE: { PATH: "/profile", PERMISSION: "*" },
  PROFILE_EDIT: { PATH: "/profile/edit", PERMISSION: "*" },
  HISTORY: { PATH: "/history", PERMISSION: "*" },
  MANAGE_CATALOG: { PATH: "/admin/catalog", PERMISSION: "admin" },
};
