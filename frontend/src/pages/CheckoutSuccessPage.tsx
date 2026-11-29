import { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { fetchOrder, type Order } from '../api/checkout';

export function CheckoutSuccessPage() {
  const { user, accessToken } = useAuth();
  const params = new URLSearchParams(window.location.search);
  const orderId = params.get('order_id');
  const sessionId = params.get('session_id');

  const [order, setOrder] = useState<Order | null>(null);
  const [loading, setLoading] = useState(!!orderId);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!orderId || !user || !accessToken) {
      setLoading(false);
      return;
    }

    const id = parseInt(orderId, 10);
    if (!id) {
      setLoading(false);
      return;
    }

    // Poll for order completion (webhook may take a moment)
    let attempts = 0;
    const maxAttempts = 10;

    const poll = () => {
      fetchOrder(id)
        .then((o) => {
          if (o.status === 'paid' || attempts >= maxAttempts) {
            setOrder(o);
            setLoading(false);
          } else {
            attempts++;
            setTimeout(poll, 1500);
          }
        })
        .catch(() => {
          attempts++;
          if (attempts < maxAttempts) {
            setTimeout(poll, 1500);
          } else {
            setError('Order not found yet. Check your order history.');
            setLoading(false);
          }
        });
    };

    poll();
  }, [orderId, user, accessToken]);

  if (!orderId && !sessionId) {
    return (
      <div className="page">
        <div className="empty-state" style={{ padding: '3rem 0' }}>
          <h3>Missing order information</h3>
          <p>No order details provided. Check your order history.</p>
          <a href="/account/orders" className="btn-primary" style={{ marginTop: '1rem', display: 'inline-block' }}>
            View Orders
          </a>
        </div>
      </div>
    );
  }

  if (loading) {
    return (
      <div className="page">
        <div className="checkout-loading">
          <div className="checkout-spinner" />
          <h3>Confirming your payment...</h3>
          <p className="text-muted">Waiting for Stripe to confirm. This usually takes a few seconds.</p>
          <div className="skeleton" style={{ height: '4rem', borderRadius: '8px', marginTop: '1rem' }} />
        </div>
      </div>
    );
  }

  if (error || !order) {
    return (
      <div className="page">
        <div className="empty-state" style={{ padding: '3rem 0' }}>
          <h3>Order Confirmation Pending</h3>
          <p>{error || 'Your order was placed but is still processing.'}</p>
          <a href="/account/orders" className="btn-primary" style={{ marginTop: '1rem', display: 'inline-block' }}>
            View Order History
          </a>
        </div>
      </div>
    );
  }

  return (
    <div className="page">
      <div className="checkout-success">
        <div className="checkout-success-icon">✅</div>
        <h1>Payment Successful!</h1>
        <p className="text-muted">Your order has been confirmed.</p>

        <div className="order-confirm-card">
          <div className="confirm-row">
            <span className="confirm-label">Order</span>
            <span className="confirm-value">#{order.id}</span>
          </div>
          <div className="confirm-row">
            <span className="confirm-label">Status</span>
            <span className={`order-status order-${order.status}`}>{order.status}</span>
          </div>
          <div className="confirm-row">
            <span className="confirm-label">Total</span>
            <span className="confirm-value order-total">€{Number(order.total).toFixed(2)}</span>
          </div>
          <div className="confirm-row">
            <span className="confirm-label">Date</span>
            <span className="confirm-value">{new Date(order.created_at).toLocaleString()}</span>
          </div>
        </div>

        {order.items.length > 0 && (
          <div className="order-keys-section">
            <h3>Your Digital Keys</h3>
            {order.items.map((item) => (
              <div key={item.id} className="order-key-row">
                <div className="order-key-product">{item.product_name}</div>
                <div className="order-key-value">
                  <code className="order-key">{item.digital_key}</code>
                  <button
                    className="btn-link btn-small"
                    onClick={() => navigator.clipboard.writeText(item.digital_key)}
                  >
                    Copy
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}

        <div className="checkout-actions" style={{ marginTop: '2rem' }}>
          <a href="/account/orders" className="btn-primary">View Order History</a>
          <a href="/store" className="btn-link" style={{ marginLeft: '1rem' }}>Continue Shopping</a>
        </div>
      </div>
    </div>
  );
}