// SSH-only SQL history stub. Database query history belongs to the optional
// database tab and its retained storage path is excluded from this profile.

export interface HistoryEntryStub {
  id: string
  sql: string
  time: number
}

export function loadSqlHistory(_limit = 50): HistoryEntryStub[] {
  return []
}

export function pushSqlHistory(_sql: string): void {
  return undefined
}
