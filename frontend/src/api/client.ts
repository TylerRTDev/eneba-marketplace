const ENV_API = import.meta.env.VITE_API_URL;

function apiURL(path: string): string {
  // On Render (same origin), use relative URLs
  if (ENV_API) return ENV_API + path;
  return path;
}

interface RequestOptions {
  method?: string;
  body?: unknown;
  token?: string;
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
  };

  if (options.token) {
    headers['Authorization'] = `Bearer ${options.token}`;
  }

  const res = await fetch(apiURL(path), {
    method: options.method || 'GET',
    headers,
    body: options.body ? JSON.stringify(options.body) : undefined,
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }

  return res.json();
}

export interface User {
  id: number;
  email: string;
  created_at: string;
}

export interface AuthResponse {
  user: User;
  access_token: string;
  refresh_token: string;
}

export interface Product {
  id: number;
  name: string;
  slug: string;
  description: string;
  category_id: number | null;
  image_url: string;
  created_at: string;
  updated_at: string;
}

export interface Offer {
  id: number;
  seller_id: number;
  seller_name: string;
  price: number;
  region: string;
  platform: string;
  stock: number;
}

export interface ProductWithOffers extends Product {
  offers: Offer[];
}

export interface PaginatedProducts {
  products: Product[];
  total: number;
  page: number;
  per_page: number;
  total_pages: number;
}

export interface Category {
  id: number;
  name: string;
  slug: string;
  parent_id: number | null;
}

export interface SortOption {
  value: string;
  label: string;
}

export interface FilterOptions {
  platforms: string[];
  regions: string[];
  types: Category[];
  sorts: SortOption[];
}

export interface ProductsQuery {
  platform?: string;
  region?: string;
  type?: string;
  min_price?: number;
  max_price?: number;
  sort?: string;
  page?: number;
  per_page?: number;
}

export interface SearchResult {
  id: number;
  name: string;
  slug: string;
  image_url: string;
  min_price: number;
  platforms: string;
  similarity: number;
}

function queryString(params: ProductsQuery): string {
  const parts: string[] = [];
  for (const [key, val] of Object.entries(params)) {
    if (val !== undefined && val !== '' && val !== null) {
      parts.push(`${encodeURIComponent(key)}=${encodeURIComponent(String(val))}`);
    }
  }
  return parts.length ? '?' + parts.join('&') : '';
}

export const api = {
  register: (email: string, password: string) =>
    request<AuthResponse>('/api/auth/register', {
      method: 'POST',
      body: { email, password },
    }),

  login: (email: string, password: string) =>
    request<AuthResponse>('/api/auth/login', {
      method: 'POST',
      body: { email, password },
    }),

  refresh: (refreshToken: string) =>
    request<AuthResponse>('/api/auth/refresh', {
      method: 'POST',
      body: { refresh_token: refreshToken },
    }),

  me: (token: string) =>
    request<User>('/api/auth/me', { token }),

  health: () => request<{ status: string }>('/api/health'),

  listProducts: (query: ProductsQuery) =>
    request<PaginatedProducts>('/api/products' + queryString(query)),

  getProduct: (slug: string) =>
    request<ProductWithOffers>('/api/products/' + slug),

  listCategories: () => request<Category[]>('/api/categories'),

  getFilterOptions: () => request<FilterOptions>('/api/filter-options'),

  search: (q: string) => request<SearchResult[]>('/api/search?q=' + encodeURIComponent(q)),
};