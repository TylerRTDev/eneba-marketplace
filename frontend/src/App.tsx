import { useState } from 'react';
import { AuthProvider, useAuth } from './context/AuthContext';
import { AuthPage } from './pages/AuthPage';
import './App.css';

function Header() {
  const { user, logout } = useAuth();
  const [showMobileMenu, setShowMobileMenu] = useState(false);

  return (
    <header className="app-header">
      <div className="header-inner">
        <a href="/" className="logo">Eneba</a>

        <div className="header-search">
          <input type="search" placeholder="Search games, gift cards..." />
        </div>

        <nav className={`header-nav ${showMobileMenu ? 'open' : ''}`}>
          <a href="/store">Store</a>
          {user ? (
            <>
              <a href="/account/orders">Orders</a>
              <span className="header-user">{user.email}</span>
              <button onClick={logout} className="btn-link">Sign Out</button>
            </>
          ) : (
            <a href="/auth">Sign In</a>
          )}
        </nav>

        <button
          className="mobile-menu-toggle"
          onClick={() => setShowMobileMenu(!showMobileMenu)}
          aria-label="Toggle menu"
        >
          {showMobileMenu ? '✕' : '☰'}
        </button>
      </div>
    </header>
  );
}

function AppContent() {
  const { user } = useAuth();
  const path = window.location.pathname;

  // Simple client-side routing
  const renderPage = () => {
    if (path.startsWith('/auth')) {
      return <AuthPage />;
    }

    if (user && path.startsWith('/account')) {
      return (
        <div className="page">
          <h1>Account</h1>
          <p>Order history and account settings (coming soon).</p>
        </div>
      );
    }

    return (
      <div className="page">
        <section className="hero">
          <h1>Welcome to the Marketplace</h1>
          <p>Browse games, gift cards, and more.</p>
          <a href="/store" className="btn-primary">Browse Store</a>
        </section>

        <section className="section">
          <h2>Top Games</h2>
          <div className="placeholder-grid">
            {['Minecraft', 'Elden Ring', 'Stardew Valley', 'Cyberpunk 2077'].map((name) => (
              <div key={name} className="card-placeholder">
                <div className="card-image" />
                <div className="card-title">{name}</div>
              </div>
            ))}
          </div>
        </section>
      </div>
    );
  };

  return (
    <div className="app">
      <Header />
      <main>{renderPage()}</main>
    </div>
  );
}

export default function App() {
  return (
    <AuthProvider>
      <AppContent />
    </AuthProvider>
  );
}