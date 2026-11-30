import { useState } from 'react';
import { LoginForm } from '../components/LoginForm';
import { RegisterForm } from '../components/RegisterForm';
import { useAuth } from '../context/AuthContext';

export function AuthPage() {
  const { user, logout } = useAuth();
  const [isLogin, setIsLogin] = useState(true);

  if (user) {
    window.location.href = '/';
    return null;
  }

  return (
    <div className="auth-page">
      {isLogin ? (
        <LoginForm onToggleForm={() => setIsLogin(false)} />
      ) : (
        <RegisterForm onToggleForm={() => setIsLogin(true)} />
      )}
    </div>
  );
}