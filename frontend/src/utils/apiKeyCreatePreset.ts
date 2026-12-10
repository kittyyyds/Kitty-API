import type { Group } from '@/types'

export function parseApiKeyCreateGroupId(value: unknown): number | null {
  if (typeof value !== 'string' || !/^[1-9][0-9]*$/.test(value)) return null
  const id = Number(value)
  return Number.isSafeInteger(id) ? id : null
}

export function isSelectableApiKeyGroup(group: Pick<Group, 'status'>): boolean {
  return !group.status || group.status === 'active'
}
