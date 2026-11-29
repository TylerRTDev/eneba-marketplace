import { ProductCard } from './ProductCard';
import type { Product } from '../api/client';

interface ProductGridProps {
  products: Product[];
  loading?: boolean;
}

function SkeletonCard() {
  return (
    <div className="product-card product-card-skeleton">
      <div className="product-card-image skeleton" />
      <div className="product-card-body">
        <div className="skeleton skeleton-text" />
        <div className="skeleton skeleton-text-short" />
      </div>
    </div>
  );
}

export function ProductGrid({ products, loading }: ProductGridProps) {
  if (loading) {
    return (
      <div className="product-grid">
        {Array.from({ length: 8 }, (_, i) => (
          <SkeletonCard key={i} />
        ))}
      </div>
    );
  }

  if (!products.length) {
    return (
      <div className="empty-state">
        <h3>No products found</h3>
        <p>Try adjusting your filters or search term.</p>
      </div>
    );
  }

  return (
    <div className="product-grid">
      {products.map((p) => (
        <ProductCard key={p.id} product={p} />
      ))}
    </div>
  );
}