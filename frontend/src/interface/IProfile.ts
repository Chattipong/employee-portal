import { IPage } from "./IApi";

/** GET /api/v1/profile/me (user service). Empty string = not set. */
export interface IProfile {
  id: string;
  employeeCode: string;
  firstName: string;
  lastName: string;
  /** The account email (also the sign-in email). */
  email: string;
  mobilePhone: string;
  address: string;
  /** Absolute URL, or "" when there is no photo. */
  photoUrl: string;
  departmentId: string;
  positionId: string;
  skillIds: string[];
  updatedAt: string;
}

/** Items of the catalog service (skills, departments). */
export interface ICatalogItem {
  id: string;
  name: string;
  description: string | null;
  isActive: boolean;
}

export interface IPosition extends ICatalogItem {
  departmentId: string;
}

/** GET /api/v1/admin/{skills,departments,positions}: one page, newest first, inactive ones included. departmentId is set for positions only. */
export type ICatalogPage = IPage<ICatalogItem & { departmentId?: string }>;
