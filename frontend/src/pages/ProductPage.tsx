import { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { addToCart } from '../api/checkout';
import { api, type ProductWithOffers, type Offer } from '../api/client';

export function ProductPage() {
  const { user } = useAuth();
  const slug = window.location.pathname.replace('/products/', '');
  const [product, setProduct] = useState<ProductWithOffers | null>(null);
  const [loading, setLoading] = useState(true);
  const [notFound, setNotFound] = useState(false);
  const [addingId, setAddingId] = useState<number | null>(null);
  const [addedToCart, setAddedToCart] = useState(false);
  const [cartItemCount, setCartItemCount] = useState(0);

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
          <div className="skeleton" style={{ width: '260px', height: '180px', marginBottom: '1rem' }} />
          <div className="skeleton" style={{ width: '60%', height: '1.5rem' }} />
          <div className="skeleton" style={{ width: '80%', height: '1rem' }} />
        </div>
      </div>
    );
  }

  if (notFound || !product) {
    return (
      <div className="page product-page">
        <div className="empty-state">
          <h3>Product not found</h3>
          <p>The product you're looking for doesn't exist.</p>
          <a href="/store" className="btn-primary">Browse Store</a>
        </div>
      </div>
    );
  }

  // Find cheapest offer for featured panel
  const sorted = [...product.offers].sort((a, b) => a.price - b.price);
  const featuredOffer = sorted[0];
  const otherOffers = sorted.slice(1);

  const handleAddToCart = async (offer: Offer) => {
    if (!user) { window.location.href = '/auth'; return; }
    setAddingId(offer.id);
    try {
      await addToCart(offer.id);
      setAddedToCart(true);
      setCartItemCount(prev => prev + 1);
    } catch {}
    setAddingId(null);
  };

  const closeModal = () => {
    setAddedToCart(false);
  };

  return (
    <div className="page product-page">
      <div className="product-detail-layout">
        {/* Left: cover image + details */}
        <div className="product-detail-left">
          <div className="product-detail-image">
            {product.image_url && !product.image_url.includes('cdn.eneba') && !product.image_url.includes('placeholder') ? (
              <img src={product.image_url} alt={product.name} />
            ) : null}
            <div className="product-detail-placeholder" />
          </div>

          <h1 className="product-detail-title">{product.name}</h1>

          <div className="product-detail-info-list">
            <div className="info-row">
              <span className="info-icon">🌍</span>
              <span className="info-label">Region</span>
              <span className="info-value"><span className="region-badge ok">Global</span></span>
            </div>
            <div className="info-row">
              <span className="info-icon">💻</span>
              <span className="info-label">Platform</span>
              <span className="info-value">Steam</span>
            </div>
            <div className="info-row">
              <span className="info-icon">🔑</span>
              <span className="info-label">Digital Key</span>
              <span className="info-value">Instant delivery</span>
            </div>
          </div>
        </div>

        {/* Right: featured offer panel */}
        <div className="product-detail-right">
          {featuredOffer && (
            <div className="featured-offer">
              <div className="featured-offer-header">Featured offer</div>
              <div className="featured-offer-price">£{featuredOffer.price.toFixed(2)}</div>

              <button className="btn-primary" style={{ width: '100%', marginBottom: '0.5rem' }}
                onClick={() => handleAddToCart(featuredOffer)}
                disabled={addingId === featuredOffer.id}>
                {addingId === featuredOffer.id ? 'Adding...' : 'Buy now'}
              </button>

              {featuredOffer.stock <= 3 && (
                <div style={{ fontSize: '0.75rem', color: featuredOffer.stock > 0 ? 'var(--region-ok)' : 'var(--region-warn)', marginTop: '0.25rem' }}>
                  {featuredOffer.stock > 0 ? `Only ${featuredOffer.stock} left` : 'Out of stock'}
                </div>
              )}
              <div className="other-offers-count">
                +{otherOffers.length} offer{otherOffers.length !== 1 ? 's' : ''} from £{otherOffers.length > 0 ? Math.min(...otherOffers.map(o => o.price)).toFixed(2) : '—'}
              </div>
            </div>
          )}

          {/* Recommended offers */}
          {otherOffers.length > 0 && (
            <div className="recommended-offers">
              <div className="recommended-offers-header">Recommended offers</div>
              {otherOffers.slice(0, 5).map((offer) => (
                <div key={offer.id} className="recommended-offer-row">
                  <div className="recommended-offer-seller">{offer.seller_name}</div>
                  <div className="recommended-offer-price">£{offer.price.toFixed(2)}</div>
                  <div style={{ fontSize: '0.7rem', color: offer.stock > 0 ? 'var(--region-ok)' : 'var(--region-warn)' }}>
                    {offer.stock > 0 ? `${offer.stock} in stock` : '✕'}
                  </div>
                  <button className="btn-outline btn-small" onClick={() => handleAddToCart(offer)}
                    disabled={addingId === offer.id || offer.stock <= 0}>
                    {offer.stock > 0 ? 'Buy now' : 'Out'}
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Add-to-cart modal overlay */}
      {addedToCart && (
        <div className="modal-overlay" onClick={closeModal}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <div className="modal-check">✓</div>
            <div className="modal-title">Added to cart</div>
            <div className="modal-subtitle">You have {cartItemCount} item{cartItemCount !== 1 ? 's' : ''} in your cart</div>
            <div className="modal-actions">
              <button className="btn-primary" onClick={closeModal}>Continue shopping</button>
              <a href="/cart" className="btn-outline" style={{ marginLeft: '0.5rem' }}>View cart</a>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}