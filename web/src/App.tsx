import { useQuery } from '@tanstack/react-query'
import { Bell, Boxes, LayoutDashboard, LogOut, Menu, Settings, SunMoon, Users, Waypoints } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link, NavLink, Navigate, Route, Routes, useLocation, useNavigate } from 'react-router'
import { api, ApiError, queryClient, Session, useApi, useSession, type Me, type Overview } from './api.ts'
import { Accept, Setup, SignIn } from './pages/Account.tsx'
import { ClusterPage, ClustersPage } from './pages/Clusters.tsx'
import { Issues } from './pages/Issues.tsx'
import { OverviewPage } from './pages/Overview.tsx'
import { People } from './pages/People.tsx'
import { SettingsPage } from './pages/Settings.tsx'
import { SourcesPage, SubjectPage } from './pages/Sources.tsx'
import { ErrorNote } from './ui/index.tsx'

export function App() {
  const setup = useQuery({ queryKey: ['setup'], queryFn: () => api<{ needed: boolean }>('GET', '/setup') })
  const me = useQuery({ queryKey: ['me'], queryFn: () => api<Me>('GET', '/me'), enabled: setup.data?.needed === false })
  const [wsID, setWs] = useState(() => localStorage.getItem('workspace'))
  const location = useLocation()

  if (location.pathname.startsWith('/invite/')) return <Accept />
  if (setup.data?.needed) return <Setup />
  if (me.error instanceof ApiError && me.error.status === 401) return <SignIn />
  const error = setup.error ?? me.error
  if (error) {
    return (
      <div className="mx-auto max-w-lg p-8">
        <ErrorNote error={error} retry={() => queryClient.invalidateQueries()} />
      </div>
    )
  }
  if (!me.data) return null
  const ws = me.data.workspaces.find((w) => w.id === wsID) ?? me.data.workspaces[0]
  if (!ws) return <NoWorkspace />
  const switchTo = (id: string) => {
    localStorage.setItem('workspace', id)
    setWs(id)
  }
  return (
    <Session value={{ me: me.data, ws, switchTo }}>
      <Shell key={ws.id} />
    </Session>
  )
}

export async function signOut() {
  await api('POST', '/logout', {})
  queryClient.clear()
  window.location.assign('/')
}

function NoWorkspace() {
  return (
    <div className="mx-auto max-w-lg space-y-3 p-8">
      <h1 className="text-xl font-semibold">You are not in any workspace</h1>
      <p>Ask an admin to invite you again.</p>
      <button className="btn" onClick={signOut}>
        Sign out
      </button>
    </div>
  )
}

const nav = [
  ['/', 'Overview', LayoutDashboard],
  ['/issues', 'Issues', Bell],
  ['/sources', 'Sources', Waypoints],
  ['/clusters', 'Clusters', Boxes],
  ['/people', 'People', Users],
  ['/settings', 'Settings', Settings],
] as const

function Shell() {
  const [open, setOpen] = useState(false)
  const location = useLocation()
  useEffect(() => setOpen(false), [location.pathname])
  return (
    <div className="min-h-dvh md:grid md:grid-cols-[212px_1fr]">
      <a href="#main" className="sr-only focus:not-sr-only focus:absolute focus:z-10 focus:bg-panel focus:p-3">
        Skip to content
      </a>
      <div className="flex items-center justify-between border-b border-line px-4 py-2 md:hidden">
        <Brand />
        <button className="btn px-2" onClick={() => setOpen(!open)} aria-expanded={open} aria-label="Menu">
          <Menu size={18} />
        </button>
      </div>
      <aside className={`${open ? 'flex' : 'hidden'} flex-col border-r border-line px-3 py-4 md:sticky md:top-0 md:flex md:h-dvh`}>
        <div className="mb-4 hidden px-2 md:block">
          <Brand />
        </div>
        <WorkspacePicker />
        <nav className="mt-3 space-y-0.5">
          {nav.map(([to, label, Icon]) => (
            <NavLink
              key={to}
              to={to}
              end={to === '/'}
              className={({ isActive }) => `flex items-center gap-2.5 rounded px-2 py-1.5 ${isActive ? 'bg-panel font-semibold text-water' : 'hover:bg-panel/60'}`}
            >
              <Icon size={17} aria-hidden />
              {label}
              {to === '/issues' && <IssueCount />}
            </NavLink>
          ))}
        </nav>
        <Account />
      </aside>
      <main id="main" className="min-w-0">
        <Routes>
          <Route path="/" element={<OverviewPage />} />
          <Route path="/issues" element={<Issues />} />
          <Route path="/sources" element={<SourcesPage />} />
          <Route path="/sources/:id" element={<SubjectPage />} />
          <Route path="/clusters" element={<ClustersPage />} />
          <Route path="/clusters/:id/*" element={<ClusterPage />} />
          <Route path="/people" element={<People />} />
          <Route path="/settings/*" element={<SettingsPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>
    </div>
  )
}

function Brand() {
  return (
    <Link to="/" className="flex items-center gap-2">
      <img src="/mark.svg" alt="" width={26} height={26} />
      <span className="text-xl font-semibold">Sangam</span>
    </Link>
  )
}

function IssueCount() {
  const q = useApi<Overview>('/overview', { every: 15_000 })
  const n = q.data?.open_issues.length ?? 0
  if (n === 0) return null
  const bad = q.data?.open_issues.some((i) => i.severity === 'crit')
  return (
    <span className={`ml-auto rounded-sm px-1.5 text-sm font-semibold tabular-nums ${bad ? 'bg-crit-wash text-crit' : 'bg-warn-wash text-warn'}`} aria-label={`${n} open`}>
      {n}
    </span>
  )
}

function WorkspacePicker() {
  const { me, ws, switchTo } = useSession()
  const navigate = useNavigate()
  if (me.workspaces.length < 2) return <p className="truncate px-2 text-soft">{ws.name}</p>
  return (
    <select
      className="input"
      aria-label="Workspace"
      value={ws.id}
      onChange={(e) => {
        navigate('/')
        switchTo(e.target.value)
      }}
    >
      {me.workspaces.map((w) => (
        <option key={w.id} value={w.id}>
          {w.name}
        </option>
      ))}
    </select>
  )
}

function Account() {
  const { me, ws } = useSession()
  const flip = () => {
    const dark = document.documentElement.dataset.theme ? document.documentElement.dataset.theme === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches
    const next = dark ? 'light' : 'dark'
    document.documentElement.dataset.theme = next
    localStorage.setItem('theme', next)
    window.dispatchEvent(new Event('themechange'))
  }
  return (
    <div className="mt-6 border-t border-line pt-3 md:mt-auto">
      <p className="truncate px-2 font-medium" title={me.email}>
        {me.name || me.email}
      </p>
      <p className="px-2 text-sm text-soft">{ws.role[0]!.toUpperCase() + ws.role.slice(1)}</p>
      <div className="mt-2 flex">
        <button className="rounded p-2 text-soft hover:text-ink" onClick={flip} aria-label="Switch between light and dark" title="Switch between light and dark">
          <SunMoon size={17} />
        </button>
        <button className="rounded p-2 text-soft hover:text-ink" onClick={signOut} aria-label="Sign out" title="Sign out">
          <LogOut size={17} />
        </button>
      </div>
    </div>
  )
}
