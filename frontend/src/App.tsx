import { useState, useEffect } from 'react';
import { AuthProvider, useAuth } from './context/AuthContext';
import { AuthPage } from './pages/AuthPage';
import { CatalogPage } from './pages/CatalogPage';
import { ProductPage } from './pages/ProductPage';
import { SearchPage } from './pages/SearchPage';
import './App.css';

function Header() {
  const { user, logout } = useAuth();
  const [showMobileMenu, setShowMobileMenu] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');

  const handleSearch = (e: React.FormEvent | React.KeyboardEvent) => {
    e.preventDefault();
    const q = searchQuery.trim();
    if (!q) return;
    window.history.pushState(null, '', `/search?q=${encodeURIComponent(q)}`);
    window.dispatchEvent(new Event('popstate'));
  };

  return (
    <header className="app-header">
      <div className="header-inner">
        <a href="/" className="logo">Eneba</a>

        <div className="header-search">
          <form onSubmit={handleSearch}>
            <input
              type="search"
              placeholder="Search games, gift cards..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && handleSearch(e)}
            />
          </form>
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

function Router() {
  const { user } = useAuth();
  const [path, setPath] = useState(window.location.pathname);

  useEffect(() => {
    const handler = () => setPath(window.location.pathname);
    window.addEventListener('popstate', handler);
    return () => window.removeEventListener('popstate', handler);
  }, []);

  // Intercept link clicks for client-side routing
  useEffect(() => {
    const handler = (e: MouseEvent) => {
      const link = (e.target as HTMLElement).closest('a');
      if (!link) return;
      const href = link.getAttribute('href');
      if (!href || href.startsWith('http') || href.startsWith('//') || href.startsWith('#')) return;
      e.preventDefault();
      window.history.pushState(null, '', href);
      setPath(href);
    };
    document.addEventListener('click', handler);
    return () => document.removeEventListener('click', handler);
  }, []);

  if (path.startsWith('/auth')) {
    return <AuthPage />;
  }

  if (path.startsWith('/store')) {
    return <CatalogPage />;
  }

  if (path.startsWith('/products/')) {
    return <ProductPage />;
  }

  if (path.startsWith('/search')) {
    return <SearchPage />;
  }

  if (user && path.startsWith('/account')) {
    return (
      <div className="page">
        <h1>Account</h1>
        <p>Order history and account settings (coming soon).</p>
      </div>
    );
  }

  // Homepage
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
}

function AppContent() {
  return (
    <div className="app">
      <Header />
      <main>
        <Router />
      </main>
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