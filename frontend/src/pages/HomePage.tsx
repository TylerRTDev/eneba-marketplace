import { useState, useEffect } from 'react';
import { fetchHomepage, type HomepageBlock } from '../api/homepage';
import { HomeBlock, HomeBlockSkeleton } from '../components/HomeBlock';

export function HomePage() {
  const [blocks, setBlocks] = useState<HomepageBlock[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    setLoading(true);
    setError('');
    fetchHomepage()
      .then(setBlocks)
      .catch(() => setError('Could not load homepage'))
      .finally(() => setLoading(false));
  }, []);

  if (loading) {
    return (
      <main>
        <HomeBlockSkeleton />
      </main>
    );
  }

  if (error) {
    return (
      <div className="empty-state">
        <h3>Welcome to the Marketplace</h3>
        <p>{error}</p>
        <a href="/store" className="btn-primary">Browse Store</a>
      </div>
    );
  }

  if (!blocks.length) {
    return (
      <div className="empty-state">
        <h3>Welcome to the Marketplace</h3>
        <p>Start by exploring our catalog.</p>
        <a href="/store" className="btn-primary">Browse Store</a>
      </div>
    );
  }

  // Render blocks directly — alternating background handled by CSS nth-child
  return (
    <>
      {blocks.map((block, i) => (
        <HomeBlock key={i} block={block} index={i} />
      ))}
    </>
  );
}