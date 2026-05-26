import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { ApiError, api, type User, type UserListItem } from '@/api/client';
import { Btn } from '@/components/sangam/Btn';
import { PageHead } from '@/components/sangam/PageHead';
import { Pill } from '@/components/sangam/Pill';

interface SettingsUsersPageProps {
  user: User;
  embedded?: boolean;
}

const ROLES = ['admin', 'engineer', 'viewer'] as const;

function rolePillKind(role: string): 'info' | 'success' | 'neutral' {
  if (role === 'admin') return 'info';
  if (role === 'engineer') return 'success';
  return 'neutral';
}

export function SettingsUsersPage({ user: currentUser, embedded = false }: SettingsUsersPageProps) {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({
    queryKey: ['users'],
    queryFn: () => api.listUsers(),
  });

  const [message, setMessage] = useState('');
  const [showAdd, setShowAdd] = useState(false);
  const [editUser, setEditUser] = useState<UserListItem | null>(null);

  const [email, setEmail] = useState('');
  const [name, setName] = useState('');
  const [role, setRole] = useState<string>('engineer');
  const [password, setPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');

  const createMut = useMutation({
    mutationFn: () => api.createUser({ email, name, role, password }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['users'] });
      setShowAdd(false);
      setEmail('');
      setName('');
      setPassword('');
      setMessage('User created.');
    },
    onError: (err) => {
      if (err instanceof ApiError) setMessage(err.problem.detail || err.message);
    },
  });

  const patchMut = useMutation({
    mutationFn: (body: Parameters<typeof api.patchUser>[1]) =>
      api.patchUser(editUser!.id, body),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['users'] });
      setEditUser(null);
      setNewPassword('');
      setMessage('User updated.');
    },
    onError: (err) => {
      if (err instanceof ApiError) setMessage(err.problem.detail || err.message);
    },
  });

  if (currentUser.role !== 'admin') {
    return (
      <PageHead
        title="Users & access"
        desc="Admin access required to manage users."
      />
    );
  }

  return (
    <>
      {!embedded ? (
        <PageHead
          title="Users & access"
          desc="Manage team members, roles, and account status. Default admin credentials are controlled via .env and synced on backend restart."
          actions={
            <Btn variant="primary" onClick={() => setShowAdd(true)}>
              + Add user
            </Btn>
          }
        />
      ) : (
        <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 16 }}>
          <Btn variant="primary" onClick={() => setShowAdd(true)}>
            + Add user
          </Btn>
        </div>
      )}
      {message && (
        <p style={{ fontSize: 13, color: 'var(--text-secondary)', marginBottom: 16 }}>{message}</p>
      )}
      <div className="sg-card" style={{ overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--border-subtle)', textAlign: 'left' }}>
              <th style={{ padding: '12px 16px', fontWeight: 500, color: 'var(--text-secondary)' }}>Email</th>
              <th style={{ padding: '12px 16px', fontWeight: 500, color: 'var(--text-secondary)' }}>Name</th>
              <th style={{ padding: '12px 16px', fontWeight: 500, color: 'var(--text-secondary)' }}>Role</th>
              <th style={{ padding: '12px 16px', fontWeight: 500, color: 'var(--text-secondary)' }}>Status</th>
              <th style={{ padding: '12px 16px', fontWeight: 500, color: 'var(--text-secondary)' }}>Last login</th>
              <th style={{ padding: '12px 16px', width: 120 }} />
            </tr>
          </thead>
          <tbody>
            {isLoading && (
              <tr>
                <td colSpan={6} style={{ padding: 24, color: 'var(--text-muted)' }}>
                  Loading…
                </td>
              </tr>
            )}
            {data?.items.map((u) => (
              <tr key={u.id} style={{ borderBottom: '1px solid var(--border-subtle)' }}>
                <td style={{ padding: '12px 16px' }}>{u.email}</td>
                <td style={{ padding: '12px 16px' }}>{u.name}</td>
                <td style={{ padding: '12px 16px' }}>
                  <Pill kind={rolePillKind(u.role)} label={u.role} />
                </td>
                <td style={{ padding: '12px 16px' }}>
                  <Pill
                    kind={u.is_active ? 'success' : 'danger'}
                    label={u.is_active ? 'Active' : 'Inactive'}
                  />
                </td>
                <td style={{ padding: '12px 16px', color: 'var(--text-muted)' }}>
                  {u.last_login_at ? new Date(u.last_login_at).toLocaleString() : '—'}
                </td>
                <td style={{ padding: '12px 16px' }}>
                  <Btn variant="ghost" onClick={() => setEditUser(u)}>
                    Edit
                  </Btn>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {(showAdd || editUser) && (
        <div
          role="dialog"
          style={{
            position: 'fixed',
            inset: 0,
            background: 'rgba(0,0,0,0.4)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            zIndex: 50,
          }}
          onClick={() => {
            setShowAdd(false);
            setEditUser(null);
          }}
        >
          <div
            className="sg-card"
            style={{ width: 420, padding: 24 }}
            onClick={(e) => e.stopPropagation()}
          >
            <h2 style={{ fontSize: 16, margin: '0 0 16px' }}>
              {editUser ? 'Edit user' : 'Add user'}
            </h2>
            <div className="sg-stack-md">
              {!editUser && (
                <>
                  <div>
                    <label style={{ fontSize: 12.5, display: 'block', marginBottom: 6 }}>Email</label>
                    <input
                      className="sg-input"
                      type="email"
                      value={email}
                      onChange={(e) => setEmail(e.target.value)}
                    />
                  </div>
                  <div>
                    <label style={{ fontSize: 12.5, display: 'block', marginBottom: 6 }}>Password</label>
                    <input
                      className="sg-input"
                      type="password"
                      value={password}
                      onChange={(e) => setPassword(e.target.value)}
                    />
                  </div>
                </>
              )}
              <div>
                <label style={{ fontSize: 12.5, display: 'block', marginBottom: 6 }}>Name</label>
                <input
                  className="sg-input"
                  value={editUser ? editUser.name : name}
                  onChange={(e) => (editUser ? setEditUser({ ...editUser, name: e.target.value }) : setName(e.target.value))}
                />
              </div>
              <div>
                <label style={{ fontSize: 12.5, display: 'block', marginBottom: 6 }}>Role</label>
                <select
                  className="sg-input"
                  value={editUser ? editUser.role : role}
                  onChange={(e) =>
                    editUser
                      ? setEditUser({ ...editUser, role: e.target.value })
                      : setRole(e.target.value)
                  }
                >
                  {ROLES.map((r) => (
                    <option key={r} value={r}>
                      {r}
                    </option>
                  ))}
                </select>
              </div>
              {editUser && (
                <>
                  <label style={{ fontSize: 13, display: 'flex', alignItems: 'center', gap: 8 }}>
                    <input
                      type="checkbox"
                      checked={editUser.is_active}
                      onChange={(e) =>
                        setEditUser({ ...editUser, is_active: e.target.checked })
                      }
                      disabled={editUser.id === currentUser.id}
                    />
                    Active
                  </label>
                  <div>
                    <label style={{ fontSize: 12.5, display: 'block', marginBottom: 6 }}>
                      New password (optional)
                    </label>
                    <input
                      className="sg-input"
                      type="password"
                      value={newPassword}
                      onChange={(e) => setNewPassword(e.target.value)}
                      placeholder="Leave blank to keep current"
                    />
                  </div>
                </>
              )}
              <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
                <Btn
                  variant="ghost"
                  onClick={() => {
                    setShowAdd(false);
                    setEditUser(null);
                  }}
                >
                  Cancel
                </Btn>
                <Btn
                  variant="primary"
                  disabled={createMut.isPending || patchMut.isPending}
                  onClick={() => {
                    setMessage('');
                    if (editUser) {
                      patchMut.mutate({
                        name: editUser.name,
                        role: editUser.role,
                        is_active: editUser.is_active,
                        new_password: newPassword || undefined,
                      });
                    } else {
                      createMut.mutate();
                    }
                  }}
                >
                  {editUser ? 'Save' : 'Create'}
                </Btn>
              </div>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
