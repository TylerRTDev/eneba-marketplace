import { useState, useEffect, useCallback } from 'react';
import { api, type ProductsQuery, type PaginatedProducts, type FilterOptions } from '../api/client';
import { ProductGrid } from '../components/ProductGrid';
import { FilterSidebar } from '../components/FilterSidebar';
import { Pagination } from '../components/Pagination';

export function CatalogPage() {
  const [result, setResult] = useState<PaginatedProducts | null>(null);
  const [options, setOptions] = useState<FilterOptions | null>(null);
  const [loading, setLoading] = useState(true);
  const [mobileFiltersOpen, setMobileFiltersOpen] = useState(false);

  // Read initial filters from URL
  const params = new URLSearchParams(window.location.search);
  const [filters, setFilters] = useState<ProductsQuery>(() => ({
    platform: params.get('platform') || undefined,
    region: params.get('region') || undefined,
    type: params.get('type') || undefined,
    sort: params.get('sort') || undefined,
    page: params.get('page') ? Number(params.get('page')) : 1,
    per_page: 20,
  }));

  // Fetch filter options once
  useEffect(() => {
    api.getFilterOptions()
      .then(setOptions)
      .catch(() => { /* ignore */ });
  }, []);

  // Sync filters to URL
  const syncURL = useCallback((f: ProductsQuery) => {
    const q = new URLSearchParams();
    if (f.platform) q.set('platform', f.platform);
    if (f.region) q.set('region', f.region);
    if (f.type) q.set('type', f.type);
    if (f.sort) q.set('sort', f.sort);
    if (f.page && f.page > 1) q.set('page', String(f.page));
    const qs = q.toString();
    const newURL = qs ? `/store?${qs}` : '/store';
    window.history.replaceState(null, '', newURL);
  }, []);

  // Fetch products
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

  return (
    <div className="catalog-page">
      {/* Mobile filter toggle */}
      <div className="catalog-toolbar">
        <button
          className="btn-primary btn-small"
          onClick={() => setMobileFiltersOpen(true)}
        >
          Filters
        </button>
        <span className="catalog-count">
          {result ? `${result.total} product${result.total !== 1 ? 's' : ''}` : ''}
        </span>
      </div>

      <div className="catalog-layout">
        {/* Desktop sidebar */}
        <aside className="catalog-sidebar-desktop">
          <FilterSidebar
            options={options}
            filters={filters}
            onFilterChange={handleFilterChange}
          />
        </aside>

        {/* Mobile drawer */}
        <aside className="catalog-sidebar-mobile">
          <FilterSidebar
            options={options}
            filters={filters}
            onFilterChange={handleFilterChange}
            mobileOpen={mobileFiltersOpen}
            onClose={() => setMobileFiltersOpen(false)}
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