import { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { fetchCart, removeCartItem, checkout, type CartItem } from '../api/checkout';

export function CartPage() {
  const { user } = useAuth();
  const [items, setItems] = useState<CartItem[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [checkingOut, setCheckingOut] = useState(false);
  const [orderId, setOrderId] = useState<number | null>(null);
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
      const order = await checkout();
      setOrderId(order.id);
      setItems([]);
      setTotal(0);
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
          <a href="/auth" className="btn-primary" style={{ marginTop: '1rem', display: 'inline-block' }}>
            Sign In
          </a>
        </div>
      </div>
    );
  }

  if (orderId) {
    return (
      <div className="page">
        <div className="empty-state">
          <h3>Order Placed! 🎉</h3>
          <p>Your order #{orderId} has been confirmed.</p>
          <a href={`/account/orders/${orderId}`} className="btn-primary" style={{ marginTop: '1rem', display: 'inline-block' }}>
            View Order
          </a>
        </div>
      </div>
    );
  }

  return (
    <div className="page">
      <h1>Shopping Cart</h1>

      {error && <div className="auth-error">{error}</div>}

      {loading ? (
        <div className="cart-loading">
          {Array.from({ length: 3 }, (_, i) => (
            <div key={i} className="skeleton" style={{ height: '4rem', marginBottom: '0.5rem', borderRadius: '8px' }} />
          ))}
        </div>
      ) : items.length === 0 ? (
        <div className="empty-state" style={{ padding: '3rem 0' }}>
          <p>Your cart is empty.</p>
          <a href="/store" className="btn-primary" style={{ marginTop: '1rem', display: 'inline-block' }}>
            Browse Store
          </a>
        </div>
      ) : (
        <>
          <div className="cart-items">
            {items.map((item) => (
              <div key={item.id} className="cart-item">
                <div className="cart-item-info">
                  <h3 className="cart-item-name">{item.product_name}</h3>
                  <p className="cart-item-details">
                    {item.seller_name} · {item.platform} · {item.region}
                  </p>
                </div>
                <div className="cart-item-price">€{item.price.toFixed(2)}</div>
                <button
                  className="btn-link cart-item-remove"
                  onClick={() => handleRemove(item.id)}
                >
                  Remove
                </button>
              </div>
            ))}
          </div>

          <div className="cart-summary">
            <div className="cart-total">
              <span>Total</span>
              <span className="cart-total-price">€{total.toFixed(2)}</span>
            </div>
            <button
              className="btn-primary"
              onClick={handleCheckout}
              disabled={checkingOut || items.length === 0}
            >
              {checkingOut ? 'Processing...' : 'Proceed to Checkout'}
            </button>
          </div>
        </>
      )}
    </div>
  );
}