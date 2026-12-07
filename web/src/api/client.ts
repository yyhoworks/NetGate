import createClient from 'openapi-fetch'
import type { paths } from './schema'

export const apiClient = createClient<paths>({
  baseUrl: './api/v1'
})

export async function fetchHealth() {
  const { data, error } = await apiClient.GET('/health')
  if (error) throw new Error('Failed to load NetGate health')
  return data
}

export async function fetchOverview() {
  const { data, error } = await apiClient.GET('/overview')
  if (error) throw new Error('Failed to load NetGate overview')
  return data
}
