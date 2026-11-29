import { type ReactNode } from 'react';
import { useAuth } from '../context/AuthContext';
import { AuthPage } from '../pages/AuthPage';

export function ProtectedRoute({ children }: { children: ReactNode }) {
  const { user } = useAuth();

  if (!user) {
    return <AuthPage />;
  }

  return <>{children}</>;
}