import type { Product } from '../api/client';

interface ProductCardProps {
  product: Product;
  bordered?: boolean;
}

export function ProductCard({ product, bordered }: ProductCardProps) {
  const link = `/products/${product.slug}`;

  const isFakeUrl = (url: string) => url.includes('cdn.eneba') || url.includes('placeholder');

  return (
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
          <a href={`/products/${product.slug}`} className="btn-primary btn-small"
            onClick={(e) => e.stopPropagation()}>
            Add to cart
          </a>
          <a href={`/products/${product.slug}`} className="btn-outline btn-small card-view-offers"
            onClick={(e) => e.stopPropagation()}>
            View offers
          </a>
        </div>
      </div>
    </a>
  );
}