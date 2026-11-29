import { useState, type FormEvent } from 'react';
import type { FilterOptions, ProductsQuery } from '../api/client';

interface FilterSidebarProps {
  options: FilterOptions | null;
  filters: ProductsQuery;
  onFilterChange: (filters: ProductsQuery) => void;
  mobileOpen?: boolean;
  onClose?: () => void;
}

export function FilterSidebar({ options, filters, onFilterChange, mobileOpen, onClose }: FilterSidebarProps) {
  const [minPrice, setMinPrice] = useState(filters.min_price ?? '');
  const [maxPrice, setMaxPrice] = useState(filters.max_price ?? '');

  const setFilter = (key: keyof ProductsQuery, value: string | undefined) => {
    onFilterChange({ ...filters, [key]: value || undefined, page: 1 });
  };

  const handlePriceSubmit = (e: FormEvent) => {
    e.preventDefault();
    onFilterChange({
      ...filters,
      min_price: minPrice ? Number(minPrice) : undefined,
      max_price: maxPrice ? Number(maxPrice) : undefined,
      page: 1,
    });
  };

  const clearFilters = () => {
    setMinPrice('');
    setMaxPrice('');
    onFilterChange({});
  };

  const hasActiveFilter = filters.platform || filters.region || filters.type || filters.min_price || filters.max_price;

  const content = (
    <div className="filter-sidebar">
      <div className="filter-header">
        <h3>Filters</h3>
        {onClose && (
          <button className="filter-close" onClick={onClose} aria-label="Close filters">
            ✕
          </button>
        )}
      </div>

      {hasActiveFilter && (
        <button onClick={clearFilters} className="btn-link filter-clear">
          Clear all filters
        </button>
      )}

      {/* Sort */}
      {options?.sorts && (
        <div className="filter-group">
          <label>Sort by</label>
          <select
            value={filters.sort ?? ''}
            onChange={(e) => setFilter('sort', e.target.value || undefined)}
          >
            <option value="">Default</option>
            {options.sorts.map((s) => (
              <option key={s.value} value={s.value}>{s.label}</option>
            ))}
          </select>
        </div>
      )}

      {/* Platform */}
      {options?.platforms && options.platforms.length > 0 && (
        <div className="filter-group">
          <label>Platform</label>
          <select
            value={filters.platform ?? ''}
            onChange={(e) => setFilter('platform', e.target.value || undefined)}
          >
            <option value="">All platforms</option>
            {options.platforms.map((p) => (
              <option key={p} value={p}>{p}</option>
            ))}
          </select>
        </div>
      )}

      {/* Region */}
      {options?.regions && options.regions.length > 0 && (
        <div className="filter-group">
          <label>Region</label>
          <select
            value={filters.region ?? ''}
            onChange={(e) => setFilter('region', e.target.value || undefined)}
          >
            <option value="">All regions</option>
            {options.regions.map((r) => (
              <option key={r} value={r}>{r}</option>
            ))}
          </select>
        </div>
      )}

      {/* Type / Category */}
      {options?.types && options.types.length > 0 && (
        <div className="filter-group">
          <label>Type</label>
          <select
            value={filters.type ?? ''}
            onChange={(e) => setFilter('type', e.target.value || undefined)}
          >
            <option value="">All types</option>
            {options.types.map((t) => (
              <option key={t.slug} value={t.slug}>{t.name}</option>
            ))}
          </select>
        </div>
      )}

      {/* Price range */}
      <div className="filter-group">
        <label>Price range</label>
        <form onSubmit={handlePriceSubmit} className="price-range">
          <input
            type="number"
            min="0"
            step="0.01"
            placeholder="Min"
            value={minPrice}
            onChange={(e) => setMinPrice(e.target.value)}
          />
          <span>—</span>
          <input
            type="number"
            min="0"
            step="0.01"
            placeholder="Max"
            value={maxPrice}
            onChange={(e) => setMaxPrice(e.target.value)}
          />
          <button type="submit" className="btn-primary btn-small">Apply</button>
        </form>
      </div>
    </div>
  );

  if (mobileOpen) {
    return (
      <>
        <div className="filter-overlay" onClick={onClose} />
        <div className="filter-drawer open">{content}</div>
      </>
    );
  }

  return content;
}