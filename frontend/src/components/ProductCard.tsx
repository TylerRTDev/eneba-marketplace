import type { Product } from '../api/client';

interface ProductCardProps {
  product: Product;
  bordered?: boolean;
}

function placeholderSVG(categoryId: number | null): string {
  const isGift = categoryId === 2;
  var label = isGift ? 'GIFT CARD' : 'GAME';
  var bgColor = isGift ? '5825cc' : '4618ac';
  return '<svg xmlns="http://www.w3.org/2000/svg" width="160" height="120" viewBox="0 0 160 120"><rect width="160" height="120" fill="#2f0f73"/><rect x="25" y="25" width="110" height="70" rx="4" fill="#' + bgColor + '" opacity="0.4"/><text x="80" y="68" text-anchor="middle" fill="#fad318" font-size="9" font-weight="700">' + label + '</text></svg>';
}

export function ProductCard({ product, bordered }: ProductCardProps) {
  const link = `/products/${product.slug}`;
  const placeholder = placeholderSVG(product.category_id);

  const handleImgError = (e: React.SyntheticEvent<HTMLImageElement>) => {
    const target = e.currentTarget;
    target.style.display = 'none';
    target.parentElement!.innerHTML = '<div class="product-card-placeholder">' + placeholder + '</div>';
  };

  return (
    <a href={link} className={`product-card ${bordered ? 'product-card-bordered' : ''}`}>

      <div className="product-card-image">
        <img src={product.image_url || undefined} alt={product.name} loading="lazy"
          onError={handleImgError} />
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