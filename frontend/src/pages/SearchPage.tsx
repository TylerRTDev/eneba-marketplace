import { useState, useEffect } from 'react';
import { type SearchResult } from '../api/client';
import { ProductGrid } from '../components/ProductGrid';
import type { Product } from '../api/client';

// SearchResult from the API doesn't match Product, so we bridge them
function toProducts(results: SearchResult[]): Product[] {
  return results.map((r) => ({
    id: r.id,
    name: r.name,
    slug: r.slug,
    description: '',
    category_id: null,
    image_url: r.image_url,
    created_at: '',
    updated_at: '',
  }));
}

export function SearchPage() {
  const params = new URLSearchParams(window.location.search);
  const query = params.get('q') || '';
  const [results, setResults] = useState<SearchResult[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!query) return;

    setLoading(true);
    setError('');

    // Use the raw fetch to avoid the client's typed response issue
    const base = import.meta.env.VITE_API_URL || 'http://localhost:8080';
    fetch(`${base}/api/search?q=${encodeURIComponent(query)}`)
      .then((res) => {
        if (!res.ok) throw new Error('Search failed');
        return res.json();
      })
      .then((data: SearchResult[]) => setResults(data))
      .catch(() => setError('Search failed. Please try again.'))
      .finally(() => setLoading(false));
  }, [query]);

  return (
    <div className="page">
      <div className="search-header">
        <h1>Search results for "{query}"</h1>
        <p className="text-muted">
          {loading ? 'Searching...' : `${results.length} result${results.length !== 1 ? 's' : ''}`}
        </p>
      </div>

      {error && (
        <div className="empty-state">
          <p>{error}</p>
        </div>
      )}

      <ProductGrid products={toProducts(results)} loading={loading} />
    </div>
  );
}