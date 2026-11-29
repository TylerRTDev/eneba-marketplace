import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { AuthProvider, useAuth } from './AuthContext';

// Mock the API client
vi.mock('../api/client', () => ({
  api: {
    login: vi.fn(),
    register: vi.fn(),
  },
}));

import { api } from '../api/client';

function TestComponent() {
  const { user, login, register, logout, isLoading } = useAuth();
  return (
    <div>
      <div data-testid="user">{user ? user.email : 'null'}</div>
      <div data-testid="loading">{isLoading ? 'true' : 'false'}</div>
      <button onClick={async () => { try { await login('a@b.com', 'pass'); } catch {} } }>Login</button>
      <button onClick={async () => { try { await register('a@b.com', 'pass'); } catch {} } }>Register</button>
      <button onClick={logout}>Logout</button>
    </div>
  );
}

function renderAuth() {
  return render(
    <AuthProvider>
      <TestComponent />
    </AuthProvider>
  );
}

beforeEach(() => {
  sessionStorage.clear();
  vi.clearAllMocks();
});

describe('AuthContext', () => {
  it('starts with no user', () => {
    renderAuth();
    expect(screen.getByTestId('user').textContent).toBe('null');
  });

  it('sets user after successful login', async () => {
    const mockLogin = api.login as ReturnType<typeof vi.fn>;
    mockLogin.mockResolvedValue({
      user: { id: 1, email: 'a@b.com', created_at: '2024-01-01' },
      access_token: 'access-123',
      refresh_token: 'refresh-123',
    });

    renderAuth();
    await userEvent.click(screen.getByText('Login'));

    await waitFor(() => {
      expect(screen.getByTestId('user').textContent).toBe('a@b.com');
    });
  });

  it('clears user on logout', async () => {
    const mockLogin = api.login as ReturnType<typeof vi.fn>;
    mockLogin.mockResolvedValue({
      user: { id: 1, email: 'a@b.com', created_at: '2024-01-01' },
      access_token: 'access-123',
      refresh_token: 'refresh-123',
    });

    renderAuth();
    await userEvent.click(screen.getByText('Login'));
    await waitFor(() => {
      expect(screen.getByTestId('user').textContent).toBe('a@b.com');
    });

    await userEvent.click(screen.getByText('Logout'));
    expect(screen.getByTestId('user').textContent).toBe('null');
  });

  it('shows loading state during login', async () => {
    const mockLogin = api.login as ReturnType<typeof vi.fn>;
    mockLogin.mockReturnValue(new Promise<void>(() => {}));

    renderAuth();
    await userEvent.click(screen.getByText('Login'));
    expect(screen.getByTestId('loading').textContent).toBe('true');
  });

  it('handles login failure', async () => {
    const mockLogin = api.login as ReturnType<typeof vi.fn>;
    mockLogin.mockRejectedValue(new Error('invalid credentials'));

    renderAuth();
    await userEvent.click(screen.getByText('Login'));

    await waitFor(() => {
      expect(screen.getByTestId('user').textContent).toBe('null');
    });
  });
});