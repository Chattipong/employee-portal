export interface IHistoryItem {
  id: string;
  /** Value written by the services, e.g. "mobile_phone". */
  fieldName: string;
  oldValue: string | null;
  newValue: string | null;
  changedBy: string;
  changedAt: string;
}

