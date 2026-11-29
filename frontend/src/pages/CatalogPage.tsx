import { useState, useEffect, useCallback } from 'react';
import { api, type ProductsQuery, type PaginatedProducts, type FilterOptions } from '../api/client';
import { ProductGrid } from '../components/ProductGrid';
import { FilterSidebar } from '../components/FilterSidebar';
import { Pagination } from '../components/Pagination';

function activeFilterChips(filters: ProductsQuery): { key: string; label: string }[] {
  const chips: { key: string; label: string }[] = [];
  if (filters.platform) chips.push({ key: 'platform', label: filters.platform });
  if (filters.region) chips.push({ key: 'region', label: filters.region });
  if (filters.type) chips.push({ key: 'type', label: filters.type });
  if (filters.min_price) chips.push({ key: 'min_price', label: `£${filters.min_price}+` });
  if (filters.max_price) chips.push({ key: 'max_price', label: `up to £${filters.max_price}` });
  return chips;
}

export function CatalogPage() {
  const [result, setResult] = useState<PaginatedProducts | null>(null);
  const [options, setOptions] = useState<FilterOptions | null>(null);
  const [loading, setLoading] = useState(true);
  const params = new URLSearchParams(window.location.search);
  const [filters, setFilters] = useState<ProductsQuery>(() => ({
    platform: params.get('platform') || undefined,
    region: params.get('region') || undefined,
    type: params.get('type') || undefined,
    sort: params.get('sort') || undefined,
    page: params.get('page') ? Number(params.get('page')) : 1,
    per_page: 20,
  }));

  useEffect(() => {
    api.getFilterOptions()
      .then(setOptions)
      .catch(() => {});
  }, []);

  const syncURL = useCallback((f: ProductsQuery) => {
    const q = new URLSearchParams();
    if (f.platform) q.set('platform', f.platform);
    if (f.region) q.set('region', f.region);
    if (f.type) q.set('type', f.type);
    if (f.sort) q.set('sort', f.sort);
    if (f.page && f.page > 1) q.set('page', String(f.page));
    const qs = q.toString();
    window.history.replaceState(null, '', qs ? `/store?${qs}` : '/store');
  }, []);

  useEffect(() => {
    setLoading(true);
    syncURL(filters);
    api.listProducts(filters)
      .then(setResult)
      .catch(() => setResult(null))
      .finally(() => setLoading(false));
  }, [filters, syncURL]);

  const handleFilterChange = (newFilters: ProductsQuery) => {
    setFilters(newFilters);
  };

  const chips = activeFilterChips(filters);
  const hasFilters = chips.length > 0;

  return (
    <div className="catalog-page">
      {/* Toolbar: results count left, sort right */}
      <div className="catalog-toolbar">
        <div>
          <span className="catalog-count">
            {result ? `${result.total} product${result.total !== 1 ? 's' : ''} found` : ''}
          </span>
        </div>
        <div className="catalog-toolbar-right">
          <label>Sort</label>
          <select className="catalog-sort" value={filters.sort ?? ''}
            onChange={(e) => setFilters((f) => ({ ...f, sort: e.target.value || undefined, page: 1 }))}>
            <option value="">Default</option>
            {options?.sorts?.map((s) => (
              <option key={s.value} value={s.value}>{s.label}</option>
            ))}
          </select>
        </div>
      </div>

      {/* Active filter chips */}
      {hasFilters && (
        <div className="active-filters">
          {chips.map((chip) => (
            <span key={chip.key} className="filter-chip">
              {chip.label}
              <button className="filter-chip-remove"
                onClick={() => setFilters((f) => ({ ...f, [chip.key]: undefined, page: 1 }))}>
                ✕
              </button>
            </span>
          ))}
          <button className="clear-all" onClick={() => setFilters({})}>Clear all</button>
        </div>
      )}

      <div className="catalog-layout">
        {/* Desktop sidebar */}
        <aside className="catalog-sidebar">
          <FilterSidebar
            options={options}
            filters={filters}
            onFilterChange={handleFilterChange}
          />
        </aside>

        {/* Main content */}
        <div className="catalog-main">
          <ProductGrid products={result?.products ?? []} loading={loading} />
          {result && (
            <Pagination
              page={result.page}
              totalPages={result.total_pages}
              onPageChange={(page) => setFilters((f) => ({ ...f, page }))}
            />
          )}
        </div>
      </div>
    </div>
  );
}