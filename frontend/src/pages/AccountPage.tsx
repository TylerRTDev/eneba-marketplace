import { useState, type FormEvent } from 'react';
import { useAuth } from '../context/AuthContext';
import { OrderHistoryPage } from './OrderHistoryPage';

function apiURL(path: string): string {
  return (import.meta.env.VITE_API_URL || '') + path;
}

type AccountTab = 'profile' | 'orders' | 'settings';

export function AccountPage() {
  const { user, accessToken, logout } = useAuth();
  const path = window.location.pathname;

  const initialTab: AccountTab =
    path.includes('/orders') ? 'orders' :
    path.includes('/settings') ? 'settings' : 'profile';

  const [activeTab, setActiveTab] = useState<AccountTab>(initialTab);

  if (!user) {
    return (
      <div className="page">
        <div className="empty-state" style={{ padding: '3rem 0' }}>
          <h3>Sign in to view your account</h3>
          <a href="/auth" className="btn-primary">Sign In</a>
        </div>
      </div>
    );
  }

  const switchTab = (tab: AccountTab) => {
    setActiveTab(tab);
    window.history.pushState(null, '', `/account${tab === 'profile' ? '' : '/' + tab}`);
  };

  return (
    <div className="account-page-layout">
      <nav className="account-sidebar">
        <div className="account-sidebar-header">
          <div className="account-avatar">{user.email[0].toUpperCase()}</div>
          <div className="account-avatar-email">{user.email}</div>
        </div>
        <button
          className={`account-sidebar-item ${activeTab === 'profile' ? 'active' : ''}`}
          onClick={() => switchTab('profile')}
        >
          👤 Profile
        </button>
        <button
          className={`account-sidebar-item ${activeTab === 'orders' ? 'active' : ''}`}
          onClick={() => switchTab('orders')}
        >
          📋 Orders
        </button>
        <button
          className={`account-sidebar-item ${activeTab === 'settings' ? 'active' : ''}`}
          onClick={() => switchTab('settings')}
        >
          ⚙️ Settings
        </button>
        <button className="account-sidebar-item" onClick={logout}>
          🚪 Sign Out
        </button>
      </nav>

      <div className="account-content-area">
        {activeTab === 'profile' && <ProfileSection user={user} />}
        {activeTab === 'orders' && <OrderHistoryPage />}
        {activeTab === 'settings' && <SettingsSection token={accessToken} />}
      </div>
    </div>
  );
}

function ProfileSection({ user }: { user: { email: string; created_at?: string } }) {
  const joined = user.created_at ? new Date(user.created_at).toLocaleDateString() : 'Unknown';

  return (
    <div className="account-card">
      <h2>Profile</h2>
      <div className="account-field">
        <span className="account-field-label">Email</span>
        <span className="account-field-value">{user.email}</span>
      </div>
      <div className="account-field">
        <span className="account-field-label">Member since</span>
        <span className="account-field-value">{joined}</span>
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
    <div className="account-card">
      <h2>Settings</h2>
      <h3 style={{ fontSize: '0.9rem', marginBottom: '0.75rem' }}>Change Password</h3>

      {message && <div className="success-message">{message}</div>}
      {error && <div className="auth-error">{error}</div>}

      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label>Current Password</label>
          <input type="password" value={currentPassword} onChange={(e) => setCurrentPassword(e.target.value)} required />
        </div>
        <div className="form-group">
          <label>New Password</label>
          <input type="password" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} required minLength={8} />
        </div>
        <div className="form-group">
          <label>Confirm New Password</label>
          <input type="password" value={confirmPassword} onChange={(e) => setConfirmPassword(e.target.value)} required minLength={8} />
        </div>
        <button type="submit" disabled={loading} className="btn-primary">
          {loading ? 'Changing...' : 'Change Password'}
        </button>
      </form>
    </div>
  );
}