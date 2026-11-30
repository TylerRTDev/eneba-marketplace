import { useState, type FormEvent } from 'react';
import type { FilterOptions, ProductsQuery } from '../api/client';

interface FilterSidebarProps {
  options: FilterOptions | null;
  filters: ProductsQuery;
  onFilterChange: (filters: ProductsQuery) => void;
}

function CollapsibleSection({ title, items, selected, onSelect }: {
  title: string;
  items: { value: string; label: string }[];
  selected?: string;
  onSelect: (value: string | undefined) => void;
}) {
  const [open, setOpen] = useState(false);

  if (!items.length) return null;

  return (
    <div className="filter-section">
      <button className="filter-section-toggle" onClick={() => setOpen(!open)}>
        {title}
        <span className="count">{items.length}</span>
      </button>
      {items.map((item) => (
        <div key={item.value} className="filter-item"
          onClick={() => onSelect(selected === item.value ? undefined : item.value)}
          style={{ fontWeight: selected === item.value ? 700 : 400, color: selected === item.value ? 'var(--accent)' : undefined }}>
          <span>{item.label}</span>
        </div>
      ))}
    </div>
  );
}

export function FilterSidebar({ options, filters, onFilterChange }: FilterSidebarProps) {
  const [collapsed, setCollapsed] = useState(false);
  const [minPrice, setMinPrice] = useState(filters.min_price ?? '');
  const [maxPrice, setMaxPrice] = useState(filters.max_price ?? '');

  const setFilter = (key: keyof ProductsQuery, value: string | undefined) => {
    onFilterChange({ ...filters, [key]: value || undefined, page: 1 });
  };

  const applyPrice = (e: FormEvent) => {
    e.preventDefault();
    onFilterChange({
      ...filters,
      min_price: minPrice ? Number(minPrice) : undefined,
      max_price: maxPrice ? Number(maxPrice) : undefined,
      page: 1,
    });
  };

  return (
    <div className="filter-sidebar">
      <div className="filter-header">
        <h3>Filters</h3>
        <button className="filter-collapse-btn" onClick={() => setCollapsed(!collapsed)}>
          {collapsed ? 'Show filters' : 'Hide filters'}
        </button>
      </div>

      {!collapsed && <><CollapsibleSection
        title="Platform"
        items={options?.platforms?.map((p) => ({ value: p, label: p })) ?? []}
        selected={filters.platform}
        onSelect={(v) => setFilter('platform', v)}
      />

      <CollapsibleSection
        title="Region"
        items={options?.regions?.map((r) => ({ value: r, label: r })) ?? []}
        selected={filters.region}
        onSelect={(v) => setFilter('region', v)}
      />

      <CollapsibleSection
        title="Type"
        items={options?.types?.map((t) => ({ value: t.slug, label: t.name })) ?? []}
        selected={filters.type}
        onSelect={(v) => setFilter('type', v)}
      />

      <div className="filter-section">
        <button className="filter-section-toggle">Price range</button>
        <form onSubmit={applyPrice} style={{ display: 'flex', gap: '0.2rem', marginTop: '0.5rem', flexWrap: 'wrap' }}>
          <input type="number" min="0" step="0.01" placeholder="Min" value={minPrice}
            onChange={(e) => setMinPrice(e.target.value)}
            style={{ width: '55px', padding: '0.3rem 0.35rem', border: '1px solid var(--border)', background: 'transparent', color: 'var(--text-primary)', fontSize: '0.78rem' }} />
          <span style={{ color: 'var(--text-muted)', lineHeight: '24px' }}>—</span>
          <input type="number" min="0" step="0.01" placeholder="Max" value={maxPrice}
            onChange={(e) => setMaxPrice(e.target.value)}
            style={{ width: '55px', padding: '0.3rem 0.35rem', border: '1px solid var(--border)', background: 'transparent', color: 'var(--text-primary)', fontSize: '0.78rem' }} />
          <button type="submit" className="btn-primary btn-small" style={{ padding: '0.3rem 0.5rem', fontSize: '0.72rem' }}>Apply</button>
        </form>
      </div>
      </>}
    </div>
  );
}