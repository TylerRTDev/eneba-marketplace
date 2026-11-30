import { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { fetchOrders, fetchOrder, type Order, type OrderItem } from '../api/checkout';

export function OrderHistoryPage() {
  return (
    <div className="page">
      <h1>Order History</h1>
      <OrderList />
    </div>
  );
}

function OrderList() {
  const { user } = useAuth();
  const [orders, setOrders] = useState<Order[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!user) {
      setLoading(false);
      return;
    }
    fetchOrders()
      .then((all) => setOrders(all.slice(0, 7)))
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [user]);

  if (!user) {
    return (
      <div className="empty-state" style={{ padding: '3rem 0' }}>
        <p>Sign in to view your orders.</p>
        <a href="/auth" className="btn-primary" style={{ marginTop: '1rem', display: 'inline-block' }}>
          Sign In
        </a>
      </div>
    );
  }

  if (loading) {
    return (
      <div>
        {Array.from({ length: 3 }, (_, i) => (
          <div key={i} className="skeleton" style={{ height: '5rem', marginBottom: '0.5rem', borderRadius: '8px' }} />
        ))}
      </div>
    );
  }

  if (orders.length === 0) {
    return (
      <div className="empty-state" style={{ padding: '3rem 0' }}>
        <p>No orders yet.</p>
        <a href="/store" className="btn-primary" style={{ marginTop: '1rem', display: 'inline-block' }}>
          Browse Store
        </a>
      </div>
    );
  }

  return (
    <div className="order-list">
      {orders.map((order) => (
        <OrderCard key={order.id} order={order} />
      ))}
    </div>
  );
}

function OrderCard({ order }: { order: Order }) {
  const [expanded, setExpanded] = useState(false);
  const [items, setItems] = useState<OrderItem[]>([]);
  const [loadingItems, setLoadingItems] = useState(false);
  const [copiedId, setCopiedId] = useState<number | null>(null);

  const toggleExpand = async () => {
    if (expanded) {
      setExpanded(false);
      return;
    }
    if (items.length > 0) {
      setExpanded(true);
      return;
    }
    setLoadingItems(true);
    try {
      const full = await fetchOrder(order.id);
      setItems(full.items);
      setExpanded(true);
    } catch {
      // ignore
    } finally {
      setLoadingItems(false);
    }
  };

  const copyKey = (id: number, key: string) => {
    navigator.clipboard.writeText(key);
    setCopiedId(id);
    setTimeout(() => setCopiedId(null), 2000);
  };

  return (
    <div className="order-card">
      <button className="order-card-header" onClick={toggleExpand}>
        <div className="order-card-summary">
          <span className="order-id">Order #{order.id}</span>
          <span className={`order-status order-${order.status}`}>{order.status}</span>
          <span className="order-total">€{Number(order.total).toFixed(2)}</span>
          <span className="order-date">{new Date(order.created_at).toLocaleDateString()}</span>
        </div>
        <span className="order-expand">{expanded ? '▲' : '▼'}</span>
      </button>

      {expanded && (
        <div className="order-card-body">
          {loadingItems ? (
            <div className="skeleton" style={{ height: '3rem', borderRadius: '4px' }} />
          ) : items.length === 0 ? (
            <p className="text-muted">No items found.</p>
          ) : (
            <table className="offers-table">
              <thead>
                <tr>
                  <th>Product</th>
                  <th>Price</th>
                  <th>Key</th>
                </tr>
              </thead>
              <tbody>
                {items.map((item) => (
                  <tr key={item.id}>
                    <td data-label="Product">{item.product_name}</td>
                    <td data-label="Price">€{Number(item.price_at_purchase).toFixed(2)}</td>
                    <td className="order-key-cell" data-label="Key">
                      <code className="order-key">{item.digital_key}</code>
                      <button
                        className="btn-link btn-small"
                        onClick={() => copyKey(item.id, item.digital_key)}
                      >
                        {copiedId === item.id ? 'Copied!' : 'Copy'}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      )}
    </div>
  );
}