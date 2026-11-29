import { useState } from 'react';
import { LoginForm } from '../components/LoginForm';
import { RegisterForm } from '../components/RegisterForm';
import { useAuth } from '../context/AuthContext';

export function AuthPage() {
  const { user, logout } = useAuth();
  const [isLogin, setIsLogin] = useState(true);

  if (user) {
    return (
      <div className="auth-page">
        <div className="auth-form">
          <h2>Welcome, {user.email}</h2>
          <p>You are signed in.</p>
          <button onClick={logout} className="btn-primary">Sign Out</button>
        </div>
      </div>
    );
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