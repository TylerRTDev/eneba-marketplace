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
    return <div className="page"><HomeBlockSkeleton /></div>;
  }

  if (error) {
    return (
      <div className="page">
        <div className="empty-state">
          <h3>Welcome to the Marketplace</h3>
          <p>{error}</p>
          <a href="/store" className="btn-primary" style={{ marginTop: '1rem', display: 'inline-block' }}>
            Browse Store
          </a>
        </div>
      </div>
    );
  }

  if (!blocks.length) {
    return (
      <div className="page">
        <div className="empty-state">
          <h3>Welcome to the Marketplace</h3>
          <p>Start by exploring our catalog.</p>
          <a href="/store" className="btn-primary" style={{ marginTop: '1rem', display: 'inline-block' }}>
            Browse Store
          </a>
        </div>
      </div>
    );
  }

  return (
    <div className="page">
      {blocks.map((block, i) => (
        <HomeBlock key={i} block={block} />
      ))}
    </div>
  );
}