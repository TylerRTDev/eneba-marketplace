import { useState, useEffect, useCallback } from 'react';
import { AuthProvider, useAuth } from './context/AuthContext';
import { AuthPage } from './pages/AuthPage';
import { CatalogPage } from './pages/CatalogPage';
import { ProductPage } from './pages/ProductPage';
import { SearchPage } from './pages/SearchPage';
import { HomePage } from './pages/HomePage';
import { CartPage } from './pages/CartPage';
import { AccountPage } from './pages/AccountPage';
import { SearchIcon, ShoppingCartIcon, UserIcon, UserCircleIcon, Gamepad2Icon, MenuIcon } from 'lucide-react';
import { fetchCart } from './api/checkout';
import { CheckoutSuccessPage } from './pages/CheckoutSuccessPage';
import './App.css';

function Header() {
  const { user } = useAuth();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [searchMobileOpen, setSearchMobileOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState('');
  const [userMenuOpen, setUserMenuOpen] = useState(false);
  const [cartCount, setCartCount] = useState(0);

  const loadCartCount = useCallback(async () => {
    if (!user) { setCartCount(0); return; }
    try {
      const cart = await fetchCart();
      setCartCount(cart.items.length);
    } catch { setCartCount(0); }
  }, [user]);

  useEffect(() => { loadCartCount(); }, [loadCartCount]);

  useEffect(() => {
    const interval = setInterval(loadCartCount, 5000);
    window.addEventListener('focus', loadCartCount);
    return () => { clearInterval(interval); window.removeEventListener('focus', loadCartCount); };
  }, [loadCartCount]);

  const handleSearch = (e: React.FormEvent | React.KeyboardEvent) => {
    e.preventDefault();
    const q = searchQuery.trim();
    if (!q) return;
    window.history.pushState(null, '', `/search?q=${encodeURIComponent(q)}`);
    window.dispatchEvent(new Event('popstate'));
    setSearchMobileOpen(false);
  };

  return (
    <>
      <header className="app-header">
        <div className="header-inner">
          {/* Mobile: menu icon */}
          <button className="mobile-menu-hamburger" onClick={() => setDrawerOpen(!drawerOpen)}
            aria-label="Open menu">
            <MenuIcon size={24} />
          </button>

          {/* Logo visible on desktop, hidden on mobile */}
          <a href="/" className="logo"><Gamepad2Icon size={24} /> eneba</a>

          {/* Desktop search bar */}
          <div className="header-search header-search-desktop">
            <SearchIcon className="header-search-icon" size={20} />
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

          <div className="header-actions">
            {/* Mobile search toggle */}
            <button className="mobile-search-toggle" onClick={() => setSearchMobileOpen(!searchMobileOpen)}
              aria-label="Toggle search">
              <SearchIcon size={24} />
            </button>

            <a href="/cart" className="header-icon-link" title="Cart">
              <ShoppingCartIcon size={24} /><span className="cart-badge">{cartCount}</span>
            </a>
            {user ? (
              <div className="header-icon-link" style={{ position: 'relative', cursor: 'pointer' }}
                onClick={() => setUserMenuOpen(!userMenuOpen)} title="Account">
                <UserCircleIcon size={24} />
                {userMenuOpen && (
                  <div className="user-menu-dropdown">
                    <a href="/account" className="user-menu-item">Profile</a>
                    <a href="/account/orders" className="user-menu-item">Orders</a>
                    <a href="/account/settings" className="user-menu-item">Settings</a>
                    <button className="user-menu-item" onClick={() => {
                      sessionStorage.removeItem('auth');
                      window.location.href = '/';
                    }}>Sign Out</button>
                  </div>
                )}
              </div>
            ) : (
              <a href="/auth" className="header-icon-link" title="Sign in"><UserIcon size={24} /></a>
            )}
          </div>
        </div>

        {/* Mobile search overlay */}
        {searchMobileOpen && (
          <div className="mobile-search-overlay">
            <form onSubmit={handleSearch} className="mobile-search-form">
              <input
                type="search"
                placeholder="Search games, gift cards..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                autoFocus
              />
              <button type="button" className="mobile-search-close"
                onClick={() => setSearchMobileOpen(false)}>Cancel</button>
            </form>
          </div>
        )}
      </header>

      {/* Desktop category nav (hidden on mobile) */}
      <div className="category-nav">
        <div className="category-nav-inner">
          <button className="category-nav-toggle" onClick={() => setDrawerOpen(!drawerOpen)}>
            <MenuIcon size={18} /> Categories
          </button>
          <nav className="category-nav-links">
            <a href="/store">Games</a>
            <a href="/store?type=gift-cards">Gift Cards</a>
            <a href="/store?type=dlc">DLC</a>
            <a href="/store">Top Up</a>
            <a href="/store">Subscriptions</a>
          </nav>
        </div>
      </div>

      {/* Full-screen drawer on mobile, side drawer on desktop */}
      {drawerOpen && (
        <>
          <div className={`drawer-overlay ${drawerOpen ? 'open' : ''}`} onClick={() => setDrawerOpen(false)} />
          <div className={`mobile-drawer ${drawerOpen ? 'open' : ''}`}>
            <div className="mobile-drawer-header">
              <h3>Menu</h3>
              <button onClick={() => setDrawerOpen(false)} className="btn-link"
                style={{ color: 'var(--text-secondary)' }}>✕</button>
            </div>
            <nav className="mobile-drawer-links">
              <a href="/" onClick={() => setDrawerOpen(false)}>Home</a>
              <a href="/store" onClick={() => setDrawerOpen(false)}>Games</a>
              <a href="/store?type=gift-cards" onClick={() => setDrawerOpen(false)}>Gift Cards</a>
              <a href="/store?type=dlc" onClick={() => setDrawerOpen(false)}>DLC</a>
              <a href="/store" onClick={() => setDrawerOpen(false)}>Top Up</a>
              <a href="/store" onClick={() => setDrawerOpen(false)}>Subscriptions</a>
              <div className="mobile-drawer-divider" />
              <a href="/cart" onClick={() => setDrawerOpen(false)}>Cart</a>
              {user ? (
                <>
                  <a href="/account" onClick={() => setDrawerOpen(false)}>Account</a>
                  <a href="/account/orders" onClick={() => setDrawerOpen(false)}>Orders</a>
                  <button onClick={() => { sessionStorage.removeItem('auth'); window.location.href = '/'; }}
                    className="mobile-drawer-link-btn">Sign Out</button>
                </>
              ) : (
                <a href="/auth" onClick={() => setDrawerOpen(false)}>Sign In</a>
              )}
            </nav>
          </div>
        </>
      )}

      {drawerOpen && (
        <>
          <div className="category-drawer-overlay" onClick={() => setDrawerOpen(false)} />
          <div className="category-drawer open">
            <div className="category-drawer-header">
              <h3>Categories</h3>
              <button onClick={() => setDrawerOpen(false)} className="btn-link">✕</button>
            </div>
            <nav className="category-drawer-links">
              <a href="/store">Games</a>
              <a href="/store?type=gift-cards">Gift Cards</a>
              <a href="/store?type=dlc">DLC</a>
              <a href="/store">Top Up</a>
              <a href="/store">Subscriptions</a>
            </nav>
          </div>
        </>
      )}
    </>
  );
}

function Router() {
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

  if (path.startsWith('/checkout')) {
    return <CheckoutSuccessPage />;
  }

  if (path.startsWith('/cart')) {
    return <CartPage />;
  }

  if (path.startsWith('/account')) {
    return <AccountPage />;
  }

  // Homepage
  return <HomePage />;
}

function Footer() {
  return (
    <footer className="app-footer">
      <div className="footer-inner">
        <span>© 2027 Eneba Marketplace</span>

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