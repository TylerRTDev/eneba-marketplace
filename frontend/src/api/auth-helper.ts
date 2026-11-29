export function getToken(): string | null {
  try {
    const stored = sessionStorage.getItem('auth');
    if (stored) {
      const parsed = JSON.parse(stored);
      return parsed.accessToken || null;
    }
  } catch {
    // ignore
  }
  return null;
}