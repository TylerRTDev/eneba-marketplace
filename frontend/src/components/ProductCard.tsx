import type { Product } from '../api/client';

interface ProductCardProps {
  product: Product;
  priceRange?: string;
  platform?: string;
}

export function ProductCard({ product, priceRange, platform }: ProductCardProps) {
  const link = `/products/${product.slug}`;

  return (
    <a href={link} className="product-card">
      <div className="product-card-image">
        {product.image_url ? (
          <img src={product.image_url} alt={product.name} loading="lazy" />
        ) : (
          <div className="product-card-placeholder" />
        )}
      </div>
      <div className="product-card-body">
        <h3 className="product-card-title">{product.name}</h3>
        <div className="product-card-meta">
          {platform && <span className="product-card-platform">{platform}</span>}
          {priceRange && <span className="product-card-price">{priceRange}</span>}
        </div>
      </div>
    </a>
  );
}