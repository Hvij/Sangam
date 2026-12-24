import { useQuery } from '@tanstack/react-query'
import { useState, type FormEvent, type ReactNode } from 'react'
import { useParams } from 'react-router'
import { api, type Role } from '../api.ts'
import { ErrorNote, Field } from '../ui/index.tsx'

function Frame({ title, about, children }: { title: string; about: ReactNode; children: ReactNode }) {
  return (
    <div className="grid min-h-dvh lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
      <main className="flex flex-col justify-center px-6 py-10 sm:px-14">
        <div className="w-full max-w-sm">
          <img src="/mark.svg" alt="Sangam" width={40} height={40} className="mb-6" />
          <h1 className="text-3xl leading-tight font-semibold">{title}</h1>
          <p className="mt-2 mb-6 text-soft">{about}</p>
          {children}
        </div>
      </main>
      <Confluence />
    </div>
  )
}

/** Two rivers of different colour that meet and run on together. */
function Confluence() {
  const lines = Array.from({ length: 9 }, (_, i) => i)
  return (
    <div className="relative hidden overflow-hidden bg-sunk lg:block" aria-hidden>
      <svg viewBox="0 0 600 800" preserveAspectRatio="xMidYMid slice" className="absolute inset-0 size-full" fill="none" strokeWidth="9" strokeLinecap="round">
        {lines.map((i) => (
          <path key={'a' + i} d={`M${20 + i * 26} -20 C ${40 + i * 24} 260, ${190 + i * 13} 330, ${196 + i * 13} 480 S ${150 + i * 13} 700, ${170 + i * 13} 830`} stroke="var(--water)" opacity={0.35 + i * 0.07} />
        ))}
        {lines.map((i) => (
          <path key={'b' + i} d={`M${600 - i * 26} -20 C ${570 - i * 24} 260, ${430 - i * 13} 330, ${430 - i * 13} 480 S ${384 - i * 13} 700, ${404 - i * 13} 830`} stroke="var(--silt)" opacity={0.35 + i * 0.07} />
        ))}
      </svg>
      <p className="absolute right-6 bottom-5 text-6xl font-semibold text-ink" style={{ fontFamily: 'Anek Devanagari' }}>
        संगम
      </p>
    </div>
  )
}

function useForm(send: (form: Record<string, string>) => Promise<unknown>) {
  const [error, setError] = useState<unknown>(null)
  const [busy, setBusy] = useState(false)
  return {
    error,
    busy,
    onSubmit: async (e: FormEvent<HTMLFormElement>) => {
      e.preventDefault()
      setBusy(true)
      setError(null)
      try {
        await send(Object.fromEntries(new FormData(e.currentTarget)) as Record<string, string>)
        window.location.assign('/')
      } catch (err) {
        setError(err)
        setBusy(false)
      }
    },
  }
}

const NewPassword = ({ label = 'Password' }) => (
  <Field label={label} help="At least 10 characters.">
    <input className="input" type="password" name="password" required minLength={10} maxLength={200} autoComplete="new-password" />
  </Field>
)

export function Setup() {
  const form = useForm((f) => api('POST', '/setup', f))
  return (
    <Frame title="Set up Sangam" about="You will be the owner of this instance. Clusters, data sources and people are added after this, in the app.">
      <form onSubmit={form.onSubmit} className="space-y-4">
        <Field label="Your name">
          <input className="input" name="name" autoComplete="name" autoFocus />
        </Field>
        <Field label="Email">
          <input className="input" type="email" name="email" required autoComplete="username" />
        </Field>
        <NewPassword />
        <Field label="Workspace name" help="A team or environment. You can add more later.">
          <input className="input" name="workspace" required maxLength={100} placeholder="Data platform" />
        </Field>
        <ErrorNote error={form.error} />
        <button className="btn btn-main w-full" disabled={form.busy}>
          Create workspace
        </button>
      </form>
    </Frame>
  )
}

export function SignIn() {
  const form = useForm((f) => api('POST', '/login', f))
  return (
    <Frame title="Sign in" about="No account yet? Ask an admin of your workspace for an invitation link.">
      <form onSubmit={form.onSubmit} className="space-y-4">
        <Field label="Email">
          <input className="input" type="email" name="email" required autoComplete="username" autoFocus />
        </Field>
        <Field label="Password">
          <input className="input" type="password" name="password" required autoComplete="current-password" />
        </Field>
        <ErrorNote error={form.error} />
        <button className="btn btn-main w-full" disabled={form.busy}>
          Sign in
        </button>
      </form>
    </Frame>
  )
}

export function Accept() {
  const token = useParams().token ?? window.location.pathname.split('/')[2]!
  const inv = useQuery({
    queryKey: ['invite', token],
    queryFn: () => api<{ email: string; role: Role; workspace: string; has_account: boolean }>('GET', `/invites/${token}`),
    retry: false,
  })
  const form = useForm((f) => api('POST', `/invites/${token}`, f))
  if (inv.error) return <Frame title="Invitation not found" about={inv.error.message} children={null} />
  if (!inv.data) return null
  const { email, role, workspace, has_account } = inv.data
  return (
    <Frame title={`Join ${workspace}`} about={`You were invited as ${role}, with the address ${email}.`}>
      <form onSubmit={form.onSubmit} className="space-y-4">
        <input type="hidden" autoComplete="username" value={email} readOnly />
        {has_account ? (
          <Field label="Password" help="You already have an account here. Enter its password.">
            <input className="input" type="password" name="password" required autoComplete="current-password" />
          </Field>
        ) : (
          <>
            <Field label="Your name">
              <input className="input" name="name" autoComplete="name" autoFocus />
            </Field>
            <NewPassword label="Choose a password" />
          </>
        )}
        <ErrorNote error={form.error} />
        <button className="btn btn-main w-full" disabled={form.busy}>
          Join workspace
        </button>
      </form>
    </Frame>
  )
}
