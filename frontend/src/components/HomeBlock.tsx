import type { HomepageBlock } from '../api/homepage';
import type { BannerSlide } from '../api/homepage';
import type { Product } from '../api/client';

interface HomeBlockProps {
  block: HomepageBlock;
}

function BannerBlock({ slides }: { slides: BannerSlide[] }) {
  const slide = slides[0]; // Show first slide for now (carousel would be Task 14)
  if (!slide) return null;

  return (
    <section className="hero homepage-banner">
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
    <section className="section">
      <div className="section-header">
        <h2>{title}</h2>
        <a href="/store" className="btn-link">Show all</a>
      </div>
      <div className="product-grid">
        {products.map((p) => (
          <a key={p.id} href={`/products/${p.slug}`} className="product-card">
            <div className="product-card-image">
              {p.image_url ? (
                <img src={p.image_url} alt={p.name} loading="lazy" />
              ) : (
                <div className="product-card-placeholder" />
              )}
            </div>
            <div className="product-card-body">
              <h3 className="product-card-title">{p.name}</h3>
            </div>
          </a>
        ))}
      </div>
    </section>
  );
}

function SkeletonBlock() {
  return (
    <section className="section">
      <div className="section-header">
        <div className="skeleton" style={{ width: '200px', height: '1.5rem' }} />
      </div>
      <div className="product-grid">
        {Array.from({ length: 4 }, (_, i) => (
          <div key={i} className="product-card product-card-skeleton">
            <div className="product-card-image skeleton" />
            <div className="product-card-body">
              <div className="skeleton" style={{ height: '1rem', width: '80%' }} />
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
      <section className="hero homepage-banner">
        <div className="hero-content">
          <div className="skeleton" style={{ width: '60%', height: '2.5rem', marginBottom: '1rem' }} />
          <div className="skeleton" style={{ width: '120px', height: '2.5rem' }} />
        </div>
      </section>
      <SkeletonBlock />
      <SkeletonBlock />
    </>
  );
}