interface PaginationProps {
  page: number;
  totalPages: number;
  onPageChange: (page: number) => void;
}

export function Pagination({ page, totalPages, onPageChange }: PaginationProps) {
  if (totalPages <= 1) return null;

  const pages: (number | string)[] = [];
  const range = 2;

  pages.push(1);
  for (let i = Math.max(2, page - range); i <= Math.min(totalPages - 1, page + range); i++) {
    if (pages[pages.length - 1] !== '...' && i > (pages[pages.length - 1] as number) + 1) {
      pages.push('...');
    }
    pages.push(i);
  }
  if (totalPages > 1) {
    if (pages[pages.length - 1] !== totalPages) {
      if (pages[pages.length - 1] !== '...' && (pages[pages.length - 1] as number) + 1 < totalPages) {
        pages.push('...');
      }
      pages.push(totalPages);
    }
  }

  return (
    <div className="pagination">
      <button
        className="pagination-btn"
        disabled={page <= 1}
        onClick={() => onPageChange(page - 1)}
      >
        ‹ Prev
      </button>

      {pages.map((p, i) =>
        typeof p === 'string' ? (
          <span key={`ellipsis-${i}`} className="pagination-ellipsis">…</span>
        ) : (
          <button
            key={p}
            className={`pagination-btn ${p === page ? 'active' : ''}`}
            onClick={() => onPageChange(p)}
          >
            {p}
          </button>
        )
      )}

      <button
        className="pagination-btn"
        disabled={page >= totalPages}
        onClick={() => onPageChange(page + 1)}
      >
        Next ›
      </button>
    </div>
  );
}