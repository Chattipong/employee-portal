/** PATCH /api/v1/profile/me — only the fields the employee may edit. */
export interface IContactUpdate {
  mobilePhone?: string;
  address?: string;
  departmentId?: string;
  positionId?: string;
}

/** PATCH /api/v1/auth/me/email */
export interface IChangeEmailRequest {
  email: string;
  currentPassword: string;
}

export interface IMe {
  userId: string;
  role: string;
  email: string;
}
