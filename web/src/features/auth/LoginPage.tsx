import { IconEye } from '@tabler/icons-react';
import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { ApiError, api } from '@/api/client';
import { Btn } from '@/components/sangam/Btn';
import { Motif } from '@/components/sangam/Motif';

interface LoginPageProps {
  onLogin: () => void;
}

export function LoginPage({ onLogin }: LoginPageProps) {
  const navigate = useNavigate();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    api
      .loginDefaults()
      .then((defaults) => {
        if (defaults.email) setEmail(defaults.email);
        if (defaults.password) setPassword(defaults.password);
      })
      .catch(() => {
        /* defaults endpoint optional */
      });
  }, []);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      const res = await api.login(email, password);
      onLogin();
      if (res.user.must_change_password) {
        navigate('/auth/change-password');
      } else {
        navigate('/tables');
      }
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.problem.detail || err.message);
      } else {
        setError('Sign in failed');
      }
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="sg-frame" style={{ background: 'var(--bg-base)', justifyContent: 'space-between' }}>
      <div style={{ padding: '40px 60px 0' }}>
        <Motif width={220} />
      </div>
      <div style={{ display: 'flex', justifyContent: 'center', flex: 1, alignItems: 'center' }}>
        <div className="sg-card" style={{ width: 400, padding: 32, borderRadius: 12 }}>
          <div style={{ marginBottom: 24 }}>
            <span className="sg-wordmark" style={{ fontSize: 24 }}>
              Sangam
            </span>
          </div>
          <h1 style={{ fontSize: 18, fontWeight: 500, margin: '0 0 4px' }}>Sign in</h1>
          <p style={{ fontSize: 13, color: 'var(--text-secondary)', margin: '0 0 24px' }}>
            ClickHouse control plane for your team.
          </p>
          {error && (
            <div
              style={{
                padding: 12,
                marginBottom: 16,
                background: 'var(--status-danger-bg)',
                color: 'var(--status-danger)',
                borderRadius: 'var(--radius-md)',
                fontSize: 13,
              }}
            >
              {error}
            </div>
          )}
          <form className="sg-stack-md" onSubmit={handleSubmit}>
            <div>
              <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>
                Email
              </label>
              <input
                className="sg-input"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                required
                autoComplete="email"
              />
            </div>
            <div>
              <label
                style={{
                  fontSize: 12.5,
                  color: 'var(--text-secondary)',
                  display: 'flex',
                  justifyContent: 'space-between',
                  marginBottom: 6,
                }}
              >
                <span>Password</span>
              </label>
              <div style={{ position: 'relative' }}>
                <input
                  className="sg-input"
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  required
                  autoComplete="current-password"
                />
                <IconEye
                  size={14}
                  style={{
                    position: 'absolute',
                    right: 10,
                    top: '50%',
                    transform: 'translateY(-50%)',
                    color: 'var(--text-muted)',
                  }}
                />
              </div>
            </div>
            <label style={{ fontSize: 13, color: 'var(--text-secondary)', display: 'flex', alignItems: 'center', gap: 8 }}>
              <input type="checkbox" defaultChecked /> Remember me on this device
            </label>
            <Btn
              type="submit"
              variant="primary"
              style={{ width: '100%', justifyContent: 'center', padding: 10 }}
              disabled={loading}
            >
              {loading ? 'Signing in…' : 'Sign in'}
            </Btn>
            <p style={{ fontSize: 12.5, color: 'var(--text-muted)', textAlign: 'center', margin: 0 }}>
              Credentials come from <code style={{ fontSize: 11 }}>SANGAM_BOOTSTRAP_ADMIN_*</code> in{' '}
              <code style={{ fontSize: 11 }}>.env</code> — restart the backend after changes.
            </p>
          </form>
        </div>
      </div>
      <div style={{ padding: '0 60px 40px' }}>
        <Motif width={220} />
      </div>
    </div>
  );
}
