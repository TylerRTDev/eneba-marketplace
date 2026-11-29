import { createContext, useContext, useState, useCallback, type ReactNode } from 'react';
import { api, type User } from '../api/client';

interface AuthState {
  user: User | null;
  accessToken: string | null;
  refreshToken: string | null;
}

interface AuthContextType extends AuthState {
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string) => Promise<void>;
  logout: () => void;
  isLoading: boolean;
}

const AuthContext = createContext<AuthContextType | null>(null);

function loadFromStorage(): AuthState {
  try {
    const stored = sessionStorage.getItem('auth');
    if (stored) {
      return JSON.parse(stored);
    }
  } catch {
    // corrupted storage, ignore
  }
  return { user: null, accessToken: null, refreshToken: null };
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>(loadFromStorage);
  const [isLoading, setIsLoading] = useState(false);

  const save = useCallback((newState: AuthState) => {
    setState(newState);
    if (newState.accessToken) {
      sessionStorage.setItem('auth', JSON.stringify(newState));
    } else {
      sessionStorage.removeItem('auth');
    }
  }, []);

  const login = useCallback(async (email: string, password: string) => {
    setIsLoading(true);
    try {
      const res = await api.login(email, password);
      save({
        user: res.user,
        accessToken: res.access_token,
        refreshToken: res.refresh_token,
      });
    } finally {
      setIsLoading(false);
    }
  }, [save]);

  const register = useCallback(async (email: string, password: string) => {
    setIsLoading(true);
    try {
      const res = await api.register(email, password);
      save({
        user: res.user,
        accessToken: res.access_token,
        refreshToken: res.refresh_token,
      });
    } finally {
      setIsLoading(false);
    }
  }, [save]);

  const logout = useCallback(() => {
    save({ user: null, accessToken: null, refreshToken: null });
  }, [save]);

  return (
    <AuthContext.Provider value={{ ...state, login, register, logout, isLoading }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthContextType {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error('useAuth must be used within AuthProvider');
  }
  return ctx;
}