import type { Product } from '../api/client';

interface ProductCardProps {
  product: Product;
  bordered?: boolean;
}

function placeholderSVG(): string {
  return '<svg xmlns="http://www.w3.org/2000/svg" width="160" height="120" viewBox="0 0 160 120"><rect width="160" height="120" fill="#2f0f73"/><rect x="40" y="30" width="80" height="60" rx="4" fill="#4618ac" opacity="0.4"/><text x="80" y="65" text-anchor="middle" fill="#fad318" font-size="10" font-weight="700">GAME</text></svg>';
}

export function ProductCard({ product, bordered }: ProductCardProps) {
  const link = `/products/${product.slug}`;
  const placeholder = placeholderSVG();

  return (
    <a href={link} className={`product-card ${bordered ? 'product-card-bordered' : ''}`}>

      <div className="product-card-image">
        {product.image_url ? (
          <img src={product.image_url} alt={product.name} loading="lazy" />
        ) : (
          <div className="product-card-placeholder">{placeholder}</div>
        )}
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
      </div>
    </a>
  );
}