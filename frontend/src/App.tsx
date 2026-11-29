import { useState, useEffect } from 'react';
import { AuthProvider, useAuth } from './context/AuthContext';
import { AuthPage } from './pages/AuthPage';
import { CatalogPage } from './pages/CatalogPage';
import { ProductPage } from './pages/ProductPage';
import { SearchPage } from './pages/SearchPage';
import { HomePage } from './pages/HomePage';
import { CartPage } from './pages/CartPage';
import { OrderHistoryPage } from './pages/OrderHistoryPage';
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
              <a href="/cart">Cart</a>
              <a href="/account">Account</a>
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

  if (path.startsWith('/cart')) {
    return <CartPage />;
  }

  if (user && path.startsWith('/account')) {
    const orderPath = path.startsWith('/account/orders');
    if (orderPath) {
      return <OrderHistoryPage />;
    }
    return (
      <div className="page">
        <h1>Account</h1>
        <p>Account settings coming soon.</p>
      </div>
    );
  }

  // Homepage
  return <HomePage />;
}

function Footer() {
  return (
    <footer className="app-footer">
      <div className="footer-inner">
        <span>© 2027 Eneba Marketplace</span>
        <nav className="footer-links">
          <a href="/store">Store</a>
          <a href="/cart">Cart</a>
          <a href="/auth">Sign In</a>
        </nav>
      </div>
    </footer>
  );
}

function AppContent() {
  return (
    <div className="app">
      <Header />
      <main>
        <Router />
      </main>
      <Footer />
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