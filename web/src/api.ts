import { QueryClient, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { createContext, useContext } from 'react'

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

export async function api<T = unknown>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response
  try {
    res = await fetch('/api/v1' + path, {
      method,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, 'Cannot reach the Sangam server. Check your connection, then try again.')
  }
  if (res.status === 204) return null as T
  const data = await res.json().catch(() => null)
  if (!res.ok) throw new ApiError(res.status, data?.error?.message ?? `The server answered with status ${res.status}.`)
  return data as T
}

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 5_000,
      // Answers the server chose to give will not change on a second try.
      retry: (count, err) => count < 2 && (!(err instanceof ApiError) || err.status === 0 || err.status >= 502),
    },
  },
})

export type Role = 'viewer' | 'editor' | 'admin' | 'owner'
const rank: Record<Role, number> = { viewer: 1, editor: 2, admin: 3, owner: 4 }
export type Workspace = { id: string; name: string; role: Role }
export type Me = { id: string; email: string; name: string; workspaces: Workspace[] }

export const Session = createContext<{ me: Me; ws: Workspace; switchTo: (id: string) => void } | null>(null)

export function useSession() {
  const s = useContext(Session)
  if (!s) throw new Error('useSession outside a session')
  return { ...s, can: (role: Role) => rank[s.ws.role] >= rank[role] }
}

/** Reads a workspace resource. Pass `every` to refresh on a timer. */
export function useApi<T>(path: string, opts: { every?: number; enabled?: boolean } = {}) {
  const { ws } = useSession()
  return useQuery({
    queryKey: [ws.id, path],
    queryFn: () => api<T>('GET', `/workspaces/${ws.id}${path}`),
    refetchInterval: opts.every,
    enabled: opts.enabled,
  })
}

/** Changes a workspace resource, then refreshes everything on screen. */
export function useAction<In = void, Out = unknown>(method: string, path: string | ((input: In) => string), body: (input: In) => unknown = (x) => x) {
  const { ws } = useSession()
  const client = useQueryClient()
  return useMutation({
    mutationFn: (input: In) =>
      api<Out>(method, `/workspaces/${ws.id}${typeof path === 'string' ? path : path(input)}`, method === 'DELETE' ? undefined : (body(input) ?? {})),
    onSuccess: () => client.invalidateQueries({ queryKey: [ws.id] }),
  })
}

export type Status = 'healthy' | 'warning' | 'critical' | 'unknown'
export type Check = { key: string; title: string; state: 'ok' | 'warn' | 'crit' | 'skip'; detail: string; hint?: string }
export type DataTable = { title: string; columns: string[]; rows: unknown[][] }
export type Issue = {
  id: string
  subject_id: string
  subject_kind: 'cluster' | 'source' | 'pipeline'
  subject_name: string
  severity: 'warn' | 'crit'
  title: string
  detail: string
  hint: string
  opened_at: string
  resolved_at: string | null
}
export type Item = {
  id: string
  name: string
  kind: string
  cluster?: string
  cluster_id?: string
  status: Status
  score: number
  checked: boolean
  failing_checks: number
}
export type Overview = { clusters: Item[]; sources: Item[]; pipelines: Item[]; open_issues: Issue[] }
export type HealthDetail = {
  name: string
  kind: string
  health: { at: string; status: Status; score: number; checks: Check[]; tables: DataTable[] } | null
  issues: Issue[]
  history: { at: string; score: number }[]
}
export type Cluster = {
  id: string
  name: string
  host: string
  port: number
  protocol: 'native' | 'http'
  tls: boolean
  tls_skip_verify: boolean
  username: string
  cluster_name: string
}
