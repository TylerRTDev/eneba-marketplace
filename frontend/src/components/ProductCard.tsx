import { useState } from 'react';
import { useAuth } from '../context/AuthContext';
import { addToCart, fetchCart } from '../api/checkout';
import { api } from '../api/client';
import type { Product } from '../api/client';

interface ProductCardProps {
  product: Product;
  bordered?: boolean;
}

export function ProductCard({ product, bordered }: ProductCardProps) {
  const { user } = useAuth();
  const [adding, setAdding] = useState(false);
  const [outOfStock, setOutOfStock] = useState(false);
  const [added, setAdded] = useState(0);
  const [limitReached, setLimitReached] = useState(false);
  const link = `/products/${product.slug}`;

  const isFakeUrl = (url: string) => url.includes('cdn.eneba') || url.includes('placeholder');

  const handleAddToCart = async (e: React.MouseEvent) => {
    e.preventDefault();
    e.stopPropagation();
    if (!user) { window.location.href = '/auth'; return; }
    setAdding(true);
    try {
      const prod = await api.getProduct(product.slug);
      if (prod.offers && prod.offers.length > 0) {
        const inStock = prod.offers.filter(o => o.stock > 0);
        if (inStock.length === 0) { setOutOfStock(true); return; }
        const cheapest = inStock.reduce((a, b) => a.price < b.price ? a : b);
        try {
          await addToCart(cheapest.id);
        } catch (err: any) {
          if (err.message && err.message.includes('Maximum')) {
            setLimitReached(true);
            setAdding(false);
            return;
          }
        }
        try {
          const cart = await fetchCart();
          setAdded(cart.items.length);
        } catch { setAdded(1); }
      } else { setOutOfStock(true); }
    } catch {}
    setAdding(false);
  };

  return (
    <>
    <a href={link} className={`product-card ${bordered ? 'product-card-bordered' : ''}`}>

      <div className="product-card-image">
        {product.image_url && !isFakeUrl(product.image_url) ? (
          <img src={product.image_url} alt={product.name} loading="lazy" />
        ) : null}
      </div>

      <div className="product-card-platform">
        <span>Steam</span>
      </div>

      <div className="product-card-body">
        <div className="product-card-title">{product.name}</div>

        <div>
          <span className="product-card-region">Global</span>
        </div>

        <div className="product-card-price-row">
          <span className="product-card-from">From</span>
          <span className="product-card-price">€9.99</span>
          <span className="product-card-stock">In Stock</span>
        </div>
        <div className="product-card-actions">
          <button className="btn-primary btn-small" onClick={handleAddToCart}
            disabled={adding || outOfStock || added > 0}>
            {outOfStock ? 'Out of stock' : adding ? 'Adding...' : added > 0 ? '✓ Added' : 'Add to cart'}
          </button>
          <a href={link} className="btn-outline btn-small card-view-offers"
            onClick={(e) => e.stopPropagation()}>
            View offers
          </a>
        </div>
      </div>
    </a>
      {(added > 0 || limitReached) && (
        <div className="modal-overlay" onClick={() => { setAdded(0); setLimitReached(false); }}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <div className="modal-check">✓</div>
            <div className="modal-title">{limitReached ? 'Limit reached' : 'Added to cart'}</div>
            <div className="modal-subtitle">
              {limitReached ? 'You can only add up to 5 of each item' : (
                <>You have <strong className="cart-count-emphasis">{added}</strong> item{added !== 1 ? 's' : ''} in your cart</>
              )}
            </div>
            <div className="modal-actions">
              <button className="btn-primary" onClick={() => { setAdded(0); setLimitReached(false); }}>Continue shopping</button>
              <a href="/cart" className="btn-outline" style={{ marginLeft: '0.5rem' }}>View cart</a>
            </div>
          </div>
        </div>
      )}
    </>
  );
}