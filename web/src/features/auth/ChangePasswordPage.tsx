import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { ApiError, api } from '@/api/client';
import { Btn } from '@/components/sangam/Btn';
import { Motif } from '@/components/sangam/Motif';

export function ChangePasswordPage() {
  const navigate = useNavigate();
  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const strength =
    password.length < 8 ? 'low' : password.length >= 12 ? 'strong' : 'medium';

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await api.changePassword(password, confirm);
      navigate('/tables');
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.problem.detail || err.message);
      } else {
        setError('Failed to update password');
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
          <span className="sg-wordmark" style={{ fontSize: 24, display: 'block', marginBottom: 24 }}>
            Sangam
          </span>
          <h1 style={{ fontSize: 18, fontWeight: 500, margin: '0 0 4px' }}>Set a new password</h1>
          <p style={{ fontSize: 13, color: 'var(--text-secondary)', margin: '0 0 24px' }}>
            You&apos;re using a temporary password. Set your own to continue.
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
                New password
              </label>
              <input
                className="sg-input"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                required
                minLength={8}
              />
              <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 4 }}>
                Strength: {strength}
              </div>
            </div>
            <div>
              <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>
                Confirm password
              </label>
              <input
                className="sg-input"
                type="password"
                value={confirm}
                onChange={(e) => setConfirm(e.target.value)}
                required
              />
            </div>
            <Btn type="submit" variant="primary" style={{ width: '100%', justifyContent: 'center', padding: 10 }} disabled={loading}>
              {loading ? 'Saving…' : 'Set password and continue'}
            </Btn>
          </form>
        </div>
      </div>
      <div style={{ padding: '0 60px 40px' }}>
        <Motif width={220} />
      </div>
    </div>
  );
}
