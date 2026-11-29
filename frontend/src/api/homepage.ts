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

const HOME_API = import.meta.env.VITE_API_URL;

function homeURL(): string {
  return (HOME_API || 'http://192.168.0.11:4000') + '/api/homepage';
}

export async function fetchHomepage(): Promise<HomepageBlock[]> {
  const res = await fetch(homeURL());
  if (!res.ok) throw new Error('Failed to load homepage');
  return res.json();
}