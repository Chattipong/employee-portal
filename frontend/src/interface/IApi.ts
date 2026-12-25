/** Every backend service answers with this envelope. */
export interface IPagination {
  page: number;
  pageSize: number;
  totalPage: number;
  totalCount: number;
}

export interface IEnvelope<T = unknown> {
  /** "S" + HTTP status on success, "E" + HTTP status on error. */
  code: string;
  message: string;
  data: T;
  /** Paged lists only. */
  pagination?: IPagination;
}

/** What the axios clients hand to hooks for a paged list: the rows plus the paging. */
export interface IPage<T> {
  items: T[];
  pagination: IPagination;
}

/** The body of a failed request (data is null). */
export type IApiError = IEnvelope<null>;
