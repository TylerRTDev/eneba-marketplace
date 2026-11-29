import type { HomepageBlock } from '../api/homepage';
import type { BannerSlide } from '../api/homepage';
import type { Product } from '../api/client';

interface HomeBlockProps {
  block: HomepageBlock;
  index: number;
}

function BannerBlock({ slides }: { slides: BannerSlide[] }) {
  const slide = slides[0];
  if (!slide) return null;

  return (
    <section className="homepage-banner">
      <div className="hero-content">
        <h1>{slide.title}</h1>
        <a href={slide.link} className="btn-primary">View Product</a>
      </div>
    </section>
  );
}

function ProductListBlock({ title, products }: { title: string; products: Product[] }) {
  if (!products.length) return null;

  return (
    <section className="homepage-row">
      <div className="section-header">
        <h2>{title}</h2>
        <a href="/store" className="btn-link">Show all →</a>
      </div>
      <div className="homepage-carousel">
        {products.map((p) => (
          <a key={p.id} href={`/products/${p.slug}`} className="product-card product-card-bordered">
            <div className="product-card-image">
              {p.image_url ? (
                <img src={p.image_url} alt={p.name} loading="lazy" />
              ) : (
                <div className="product-card-placeholder" />
              )}
            </div>
            <div className="product-card-platform">
              <span>Steam</span>
            </div>
            <div className="product-card-body">
              <div className="product-card-title">{p.name}</div>
              <div>
                <span className="product-card-region">Global</span>
              </div>
              <div className="product-card-price-row">
                <span className="product-card-from">From</span>
                <span className="product-card-price">€9.99</span>
              </div>
            </div>
          </a>
        ))}
      </div>
    </section>
  );
}

function SkeletonBlock() {
  return (
    <section className="homepage-row">
      <div className="section-header">
        <div className="skeleton" style={{ width: '200px', height: '1.2rem' }} />
      </div>
      <div className="homepage-carousel">
        {Array.from({ length: 4 }, (_, i) => (
          <div key={i} className="product-card product-card-skeleton">
            <div className="product-card-image skeleton" />
            <div className="product-card-platform skeleton" />
            <div className="product-card-body">
              <div className="skeleton" style={{ height: '0.8rem', width: '80%' }} />
            </div>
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