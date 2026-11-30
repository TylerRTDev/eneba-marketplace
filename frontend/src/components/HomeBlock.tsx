import { useState, useEffect, useRef } from 'react';
import { useAuth } from '../context/AuthContext';
import { addToCart, fetchCart } from '../api/checkout';
import { api } from '../api/client';
import type { HomepageBlock } from '../api/homepage';
import type { BannerSlide } from '../api/homepage';
import type { Product } from '../api/client';

interface HomeBlockProps {
  block: HomepageBlock;
}

function BannerBlock({ slides }: { slides: BannerSlide[] }) {
  const [current, setCurrent] = useState(0);
  const [paused, setPaused] = useState(false);
  if (!slides.length) return null;

  useEffect(() => {
    if (paused) return;
    const timer = setInterval(() => setCurrent((c) => (c + 1) % slides.length), 4000);
    return () => clearInterval(timer);
  }, [slides.length, paused]);

  const slide = slides[current];
  if (!slide) return null;

  return (
    <section className="homepage-banner"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}>
      <div className="hero-content">
        <h1>{slide.title}</h1>
        <a href={slide.link} className="btn-primary">View Product</a>
      </div>
      <div className="banner-dots">
        {slides.map((_, i) => (
          <button key={i} className={`banner-dot ${i === current ? 'active' : ''}`}
            onClick={() => setCurrent(i)} />
        ))}
      </div>
    </section>
  );
}

function ProductListBlock({ title, products }: { title: string; products: Product[] }) {
  const isMobile = typeof window !== 'undefined' && window.innerWidth < 768;
  const visible = isMobile ? products.slice(0, 5) : products;
  if (!products.length) return null;
  const scrollRef = useRef<HTMLDivElement>(null);

  const scroll = (dir: number) => {
    if (scrollRef.current) {
      scrollRef.current.scrollBy({ left: dir * 340, behavior: 'smooth' });
    }
  };

  return (
    <section className="homepage-row">
      <div className="section-header">
        <h2>{title}</h2>
        <div className="carousel-nav">
          <button className="carousel-arrow" onClick={() => scroll(-1)}>‹</button>
          <button className="carousel-arrow" onClick={() => scroll(1)}>›</button>
          <a href="/store" className="btn-link">Show all →</a>
        </div>
      </div>
      <div className="carousel-track" ref={scrollRef}>
        {visible.map((p) => (
          <CarouselCard key={p.id} product={p} />
        ))}
      </div>
    </section>
  );
}

function CarouselCard({ product: p }: { product: Product }) {
  const { user } = useAuth();
  const [adding, setAdding] = useState(false);
  const [outOfStock, setOutOfStock] = useState(false);
  const [added, setAdded] = useState(0);
  const [limitReached, setLimitReached] = useState(false);

  const handleAddToCart = async (e: React.MouseEvent) => {
    e.preventDefault();
    e.stopPropagation();
    if (!user) { window.location.href = '/auth'; return; }
    setAdding(true);
    try {
      const prod = await api.getProduct(p.slug);
      if (prod.offers && prod.offers.length > 0) {
        const inStock = prod.offers.filter(o => o.stock > 0);
        if (inStock.length === 0) { setOutOfStock(true); return; }
        const cheapest = inStock.reduce((a, b) => a.price < b.price ? a : b);
        try {
          await addToCart(cheapest.id);
        } catch (e: any) {
          if (e.message && e.message.includes('Maximum')) {
            setLimitReached(true);
            setAdding(false);
            return;
          }
          throw e;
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
      <a href={`/products/${p.slug}`} className="carousel-card">
        <div className="carousel-card-img">
          {p.image_url && !p.image_url.includes('cdn.eneba') && !p.image_url.includes('placeholder') ? (
            <img src={p.image_url} alt={p.name} loading="lazy" />
          ) : null}
        </div>
        <div className="carousel-card-body">
          <div className="carousel-card-title">{p.name}</div>
          <span className="product-card-region">Global</span>
          <div className="carousel-card-price-row">
            <span className="product-card-from">From</span>
            <span className="product-card-price">€9.99</span>
          </div>
          <div className="product-card-actions">
            <button className="btn-primary btn-small" onClick={handleAddToCart}
              disabled={adding || outOfStock || added > 0}>
              {outOfStock ? 'Out of stock' : adding ? 'Adding...' : added > 0 ? '✓ Added' : 'Add to cart'}
            </button>
            <a href={`/products/${p.slug}`} className="btn-outline btn-small card-view-offers"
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

function SkeletonBlock() {
  return (
    <section className="homepage-row">
      <div className="section-header">
        <div className="skeleton" style={{ width: '200px', height: '1.2rem' }} />
      </div>
      <div className="carousel-track">
        {Array.from({ length: 4 }, (_, i) => (
          <div key={i} className="carousel-card">
            <div className="skeleton" style={{ height: '140px', width: '220px' }} />
            <div className="skeleton" style={{ height: '0.8rem', width: '80%', marginTop: '0.5rem' }} />
          </div>
        ))}
      </div>
    </section>
  );
}

export function HomeBlock({ block }: HomeBlockProps) {
  if (!block.enabled) return null;

  if (block.type === 'banner') {
    return <BannerBlock slides={block.content as BannerSlide[]} />;
  }

  if (block.type === 'product_list') {
    return <ProductListBlock title={block.title} products={block.content as Product[]} />;
  }

  return null;
}

export function HomeBlockSkeleton() {
  return (
    <>
      <section className="homepage-banner">
        <div className="hero-content">
          <div className="skeleton" style={{ width: '60%', height: '2rem', marginBottom: '0.5rem' }} />
          <div className="skeleton" style={{ width: '100px', height: '2rem' }} />
        </div>
      </section>
      <SkeletonBlock />
      <SkeletonBlock />
    </>
  );
}