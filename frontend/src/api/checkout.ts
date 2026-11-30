import { getToken } from './auth-helper';

const ENV_API = import.meta.env.VITE_API_URL;

function apiURL(path: string): string {
  if (ENV_API) return ENV_API + path;
  return path;
}

export interface CartItem {
  id: number;
  offer_id: number;
  product_id: number;
  product_name: string;
  seller_name: string;
  price: number;
  platform: string;
  region: string;
  quantity: number;
}

interface CartResponse {
  items: CartItem[];
  total: number;
}

export interface OrderItem {
  id: number;
  product_name: string;
  price_at_purchase: number;
  digital_key: string;
}

export interface Order {
  id: number;
  user_id: number;
  total: number;
  status: string;
  items: OrderItem[];
  created_at: string;
  updated_at: string;
}

async function authFetch(path: string, options: RequestInit = {}): Promise<Response> {
  const token = getToken();
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string> || {}),
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }
  return fetch(apiURL(path), { ...options, headers });
}

export async function fetchCart(): Promise<CartResponse> {
  const res = await authFetch('/api/cart');
  if (!res.ok) throw new Error('Failed to load cart');
  return res.json();
}

export async function addToCart(offerId: number): Promise<CartItem> {
  const res = await authFetch('/api/cart/add', {
    method: 'POST',
    body: JSON.stringify({ offer_id: offerId }),
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Failed to add' }));
    throw new Error(err.error);
  }
  return res.json();
}

export async function removeCartItem(itemId: number): Promise<void> {
  const res = await authFetch('/api/cart/items/' + itemId, {
    method: 'DELETE',
  });
  if (!res.ok) throw new Error('Failed to remove item');
}

export async function cartIncrement(itemId: number): Promise<void> {
  await authFetch('/api/cart/items/' + itemId + '/increment', { method: 'POST' });
}

export async function cartDecrement(itemId: number): Promise<void> {
  await authFetch('/api/cart/items/' + itemId + '/decrement', { method: 'POST' });
}

export interface CheckoutSession {
  session_id: string;
  url: string;
}

export async function createCheckoutSession(): Promise<CheckoutSession> {
  const res = await authFetch('/api/checkout', {
    method: 'POST',
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Checkout failed' }));
    throw new Error(err.error);
  }
  return res.json();
}

export async function fetchOrders(): Promise<Order[]> {
  const res = await authFetch('/api/orders');
  if (!res.ok) throw new Error('Failed to load orders');
  return res.json();
}

export async function fetchOrder(id: number): Promise<Order> {
  const res = await authFetch('/api/orders/' + id);
  if (!res.ok) throw new Error('Order not found');
  return res.json();
}