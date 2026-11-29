import { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { addToCart } from '../api/checkout';
import { api, type ProductWithOffers } from '../api/client';

export function ProductPage() {
  const { user } = useAuth();
  const slug = window.location.pathname.replace('/products/', '');
  const [product, setProduct] = useState<ProductWithOffers | null>(null);
  const [loading, setLoading] = useState(true);
  const [notFound, setNotFound] = useState(false);
  const [addingId, setAddingId] = useState<number | null>(null);

  useEffect(() => {
    setLoading(true);
    setNotFound(false);
    api.getProduct(slug)
      .then(setProduct)
      .catch((err) => {
        if (err.message.includes('404') || err.message.includes('not found')) {
          setNotFound(true);
        }
      })
      .finally(() => setLoading(false));
  }, [slug]);

  if (loading) {
    return (
      <div className="page product-page">
        <div className="product-loading">
          <div className="skeleton product-image-skeleton" />
          <div className="skeleton product-title-skeleton" />
          <div className="skeleton product-desc-skeleton" />
        </div>
      </div>
    );
  }

  if (notFound || !product) {
    return (
      <div className="page product-page">
        <div className="empty-state">
          <h3>Product not found</h3>
          <p>The product you're looking for doesn't exist or has been removed.</p>
          <a href="/store" className="btn-primary" style={{ marginTop: '1rem', display: 'inline-block' }}>
            Browse Store
          </a>
        </div>
      </div>
    );
  }

  // Group offers by region + platform for display
  const groupedOffers = product.offers.reduce<Record<string, typeof product.offers>>((acc, offer) => {
    const key = `${offer.region}|${offer.platform}`;
    if (!acc[key]) acc[key] = [];
    acc[key].push(offer);
    return acc;
  }, {});

  const minPrice = Math.min(...product.offers.map((o) => o.price));

  return (
    <div className="page product-page">
      {/* Breadcrumb */}
      <nav className="breadcrumb">
        <a href="/">Home</a>
        <span className="breadcrumb-sep">/</span>
        <a href="/store">Store</a>
        <span className="breadcrumb-sep">/</span>
        <span>{product.name}</span>
      </nav>

      <div className="product-detail">
        {/* Image */}
        <div className="product-detail-image">
          {product.image_url ? (
            <img src={product.image_url} alt={product.name} />
          ) : (
            <div className="product-detail-placeholder" />
          )}
        </div>

        {/* Info */}
        <div className="product-detail-info">
          <h1 className="product-detail-title">{product.name}</h1>
          <p className="product-detail-desc">{product.description}</p>

          {product.offers.length > 0 && (
            <div className="product-detail-price-summary">
              <span className="product-detail-from">From</span>
              <span className="product-detail-price">€{minPrice.toFixed(2)}</span>
            </div>
          )}

          <p className="product-detail-offers-count">
            {product.offers.length} offer{product.offers.length !== 1 ? 's' : ''} available
          </p>
        </div>
      </div>

      {/* Offers table */}
      <section className="product-offers">
        <h2>Available Offers</h2>

        {Object.entries(groupedOffers).length === 0 ? (
          <div className="empty-state" style={{ padding: '2rem' }}>
            <p>No offers available for this product yet.</p>
          </div>
        ) : (
          <table className="offers-table">
            <thead>
              <tr>
                <th>Seller</th>
                <th>Region</th>
                <th>Platform</th>
                <th>Price</th>
                <th>Stock</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {product.offers.map((offer) => (
                <tr key={offer.id}>
                  <td className="offers-seller">{offer.seller_name}</td>
                  <td>{offer.region}</td>
                  <td>{offer.platform}</td>
                  <td className="offers-price">€{offer.price.toFixed(2)}</td>
                  <td>
                    <span className={`offers-stock ${offer.stock > 0 ? 'in-stock' : 'out-of-stock'}`}>
                      {offer.stock > 0 ? 'In Stock' : 'Out of Stock'}
                    </span>
                  </td>
                  <td>
                    <button
                      className="btn-primary btn-small"
                      disabled={offer.stock <= 0 || addingId === offer.id}
                      onClick={async () => {
                        if (!user) { window.location.href = '/auth'; return; }
                        setAddingId(offer.id);
                        try {
                          await addToCart(offer.id);
                          window.location.href = '/cart';
                        } catch {}
                        setAddingId(null);
                      }}
                    >
                      {addingId === offer.id ? 'Adding...' : 'Add to Cart'}
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>

      {/* Related (placeholder) */}
      <section className="product-related">
        <h2>Related Products</h2>
        <p className="text-muted">Related products coming soon.</p>
      </section>
    </div>
  );
}