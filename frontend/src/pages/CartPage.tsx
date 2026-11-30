import { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { fetchCart, removeCartItem, createCheckoutSession, type CartItem, cartIncrement, cartDecrement } from '../api/checkout';

export function CartPage() {
  const { user } = useAuth();
  const [items, setItems] = useState<CartItem[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [checkingOut, setCheckingOut] = useState(false);
  const [error, setError] = useState('');

  const loadCart = () => {
    setLoading(true);
    fetchCart()
      .then((cart) => {
        setItems(cart.items);
        setTotal(cart.total);
      })
      .catch(() => setError('Failed to load cart'))
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    if (user) loadCart();
  }, [user]);

  const handleRemove = async (itemId: number) => {
    try {
      await removeCartItem(itemId);
      loadCart();
    } catch {
      setError('Failed to remove item');
    }
  };

  const handleCheckout = async () => {
    setCheckingOut(true);
    setError('');
    try {
      const session = await createCheckoutSession();
      window.location.href = session.url;
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Checkout failed');
    } finally {
      setCheckingOut(false);
    }
  };

  if (!user) {
    return (
      <div className="page">
        <div className="empty-state">
          <h3>Sign in to view your cart</h3>
          <p>Please log in to see items in your cart.</p>
          <a href="/auth" className="btn-primary">Sign In</a>
        </div>
      </div>
    );
  }

  return (
    <div className="page">
      <div className="cart-layout">
        {/* Left: My cart */}
        <div className="cart-items-panel">
          <h1 className="cart-heading">My cart</h1>

          {error && <div style={{ color: 'var(--error)', marginBottom: '0.5rem' }}>{error}</div>}

          {loading ? (
            <div>
              {Array.from({ length: 2 }, (_, i) => (
                <div key={i} className="skeleton" style={{ height: '3rem', marginBottom: '0.5rem' }} />
              ))}
            </div>
          ) : items.length === 0 ? (
            <div className="empty-state" style={{ padding: '2rem 0' }}>
              <p>Your cart is empty.</p>
              <a href="/store" className="btn-primary">Browse Store</a>
            </div>
          ) : (
            <div className="cart-item-rows">
              {items.map((item) => (
                <div key={item.id} className="cart-item-row">
                  <div className="cart-item-row-info">
                    <div className="cart-item-row-name">{item.product_name}</div>
                    <div className="cart-item-row-detail">
                      {item.seller_name} · {item.platform} · {item.region}
                      {item.quantity > 0 && <span> · Qty: {item.quantity}</span>}
                    </div>
                  </div>
                  <div className="cart-qty-controls">
                    <button className="cart-qty-btn" onClick={async () => {
                      await cartDecrement(item.id); loadCart();
                    }} disabled={item.quantity <= 1}>−</button>
                    <span className="cart-qty-value">{item.quantity}</span>
                    <button className="cart-qty-btn" onClick={async () => {
                      await cartIncrement(item.id); loadCart();
                    }} disabled={item.quantity >= 5}>+</button>
                  </div>
                  <div className="cart-item-row-price">£{(item.price * item.quantity).toFixed(2)}</div>
                  <button className="cart-item-row-remove" onClick={() => handleRemove(item.id)}>
                    ✕
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Right: Summary panel */}
        <div className="cart-summary-panel">
          <h2 className="cart-summary-heading">Summary</h2>

          <div className="cart-summary-rows">
            {items.map((item) => (
              <div key={item.id} className="cart-summary-row">
                <span className="cart-summary-label">{item.product_name} × {item.quantity}</span>
                <span className="cart-summary-value">£{(item.price * item.quantity).toFixed(2)}</span>
              </div>
            ))}
          </div>

          <div className="cart-summary-total">
            <span className="cart-summary-total-label">Total</span>
            <span className="cart-summary-total-value">£{total.toFixed(2)}</span>
          </div>

          <button className="btn-primary" style={{ width: '100%' }}
            onClick={handleCheckout}
            disabled={checkingOut || items.length === 0}>
            {checkingOut ? 'Processing...' : 'Proceed to checkout'}
          </button>
        </div>
      </div>
    </div>
  );
}