import { useState, type FormEvent } from 'react';
import { useAuth } from '../context/AuthContext';
import { OrderHistoryPage } from './OrderHistoryPage';

function apiURL(path: string): string {
  return (import.meta.env.VITE_API_URL || 'http://192.168.0.11:4000') + path;
}

type AccountTab = 'profile' | 'orders' | 'settings';

export function AccountPage() {
  const { user, accessToken, logout } = useAuth();
  const path = window.location.pathname;

  // Determine initial tab from URL
  const initialTab: AccountTab =
    path.includes('/orders') ? 'orders' :
    path.includes('/settings') ? 'settings' : 'profile';

  const [activeTab, setActiveTab] = useState<AccountTab>(initialTab);

  if (!user) {
    return (
      <div className="page">
        <div className="empty-state" style={{ padding: '3rem 0' }}>
          <h3>Sign in to view your account</h3>
          <a href="/auth" className="btn-primary" style={{ marginTop: '1rem', display: 'inline-block' }}>
            Sign In
          </a>
        </div>
      </div>
    );
  }

  const switchTab = (tab: AccountTab) => {
    setActiveTab(tab);
    window.history.pushState(null, '', `/account${tab === 'profile' ? '' : '/' + tab}`);
  };

  return (
    <div className="page">
      <h1>Account</h1>

      <div className="account-layout">
        <nav className="account-nav">
          <button
            className={`account-nav-item ${activeTab === 'profile' ? 'active' : ''}`}
            onClick={() => switchTab('profile')}
          >
            Profile
          </button>
          <button
            className={`account-nav-item ${activeTab === 'orders' ? 'active' : ''}`}
            onClick={() => switchTab('orders')}
          >
            Orders
          </button>
          <button
            className={`account-nav-item ${activeTab === 'settings' ? 'active' : ''}`}
            onClick={() => switchTab('settings')}
          >
            Settings
          </button>
        </nav>

        <div className="account-content">
          {activeTab === 'profile' && <ProfileSection user={user} onLogout={logout} />}
          {activeTab === 'orders' && <OrderHistoryPage />}
          {activeTab === 'settings' && <SettingsSection token={accessToken} />}
        </div>
      </div>
    </div>
  );
}

interface ProfileSectionProps {
  user: { email: string; created_at?: string };
  onLogout: () => void;
}

function ProfileSection({ user, onLogout }: ProfileSectionProps) {
  const joined = user.created_at
    ? new Date(user.created_at).toLocaleDateString()
    : 'Unknown';

  return (
    <div className="account-section">
      <h2>Profile</h2>
      <div className="profile-card">
        <div className="profile-field">
          <span className="profile-label">Email</span>
          <span className="profile-value">{user.email}</span>
        </div>
        <div className="profile-field">
          <span className="profile-label">Member since</span>
          <span className="profile-value">{joined}</span>
        </div>
        <button onClick={onLogout} className="btn-primary" style={{ marginTop: '1rem' }}>
          Sign Out
        </button>
      </div>
    </div>
  );
}

function SettingsSection({ token }: { token: string | null }) {
  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setMessage('');
    setError('');

    if (newPassword !== confirmPassword) {
      setError('Passwords do not match');
      return;
    }
    if (newPassword.length < 8) {
      setError('Password must be at least 8 characters');
      return;
    }

    setLoading(true);
    try {
      const res = await fetch(apiURL('/api/auth/password'), {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`,
        },
        body: JSON.stringify({
          current_password: currentPassword,
          new_password: newPassword,
        }),
      });

      if (!res.ok) {
        const err = await res.json();
        throw new Error(err.error || 'Failed to change password');
      }

      setMessage('Password changed successfully');
      setCurrentPassword('');
      setNewPassword('');
      setConfirmPassword('');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to change password');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="account-section">
      <h2>Settings</h2>

      <div className="profile-card">
        <h3 style={{ marginBottom: '1rem', fontSize: '1rem' }}>Change Password</h3>

        {message && <div className="success-message">{message}</div>}
        {error && <div className="auth-error">{error}</div>}

        <form onSubmit={handleSubmit}>
          <div className="form-group">
            <label>Current Password</label>
            <input
              type="password"
              value={currentPassword}
              onChange={(e) => setCurrentPassword(e.target.value)}
              required
            />
          </div>
          <div className="form-group">
            <label>New Password</label>
            <input
              type="password"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              required
              minLength={8}
            />
          </div>
          <div className="form-group">
            <label>Confirm New Password</label>
            <input
              type="password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              required
              minLength={8}
            />
          </div>
          <button type="submit" disabled={loading} className="btn-primary">
            {loading ? 'Changing...' : 'Change Password'}
          </button>
        </form>
      </div>
    </div>
  );
}