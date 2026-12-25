/** The tabs of Manage Catalog; the key is also the URL segment and the API resource. */
export const CATALOG_TABS = {
  skills: { label: "Skills", singular: "skill", icon: "sell" },
  departments: { label: "Departments", singular: "department", icon: "apartment" },
  positions: { label: "Positions", singular: "position", icon: "work" },
} as const;

export type CatalogKind = keyof typeof CATALOG_TABS;

// same limits as catalog-service (domain/catalog.go)
export const MAX_CATALOG_NAME = 100;
export const MAX_CATALOG_DESCRIPTION = 500;
