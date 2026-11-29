import type { Product } from './client';

export interface BannerSlide {
  image_url: string;
  link: string;
  title: string;
}

export interface HomepageBlock {
  type: 'banner' | 'product_list';
  title: string;
  content: BannerSlide[] | Product[];
  enabled: boolean;
}

export async function fetchHomepage(): Promise<HomepageBlock[]> {
  const base = import.meta.env.VITE_API_URL || 'http://localhost:8080';
  const res = await fetch(`${base}/api/homepage`);
  if (!res.ok) throw new Error('Failed to load homepage');
  return res.json();
}