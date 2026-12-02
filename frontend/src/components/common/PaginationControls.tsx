import { useEffect } from "react";

type PaginationControlsProps = {
  page: number;
  pageSize: number;
  totalRecords: number;
  totalPages: number;
  loading: boolean;
  onPageChange: (page: number) => void;
  onPageSizeChange: (pageSize: number) => void;
};

export default function PaginationControls({
  page,
  pageSize,
  totalRecords,
  totalPages,
  loading,
  onPageChange,
  onPageSizeChange,
}: PaginationControlsProps) {
  const lastPage = Math.max(totalPages, 1);

  useEffect(() => {
    if (!loading && page > lastPage) onPageChange(lastPage);
  }, [loading, page, lastPage, onPageChange]);

  const start = totalRecords === 0 ? 0 : (page - 1) * pageSize + 1;
  const end = Math.min(page * pageSize, totalRecords);
  const pageNumbers = new Set<number>([1, lastPage]);
  for (let candidate = page - 1; candidate <= page + 1; candidate += 1) {
    if (candidate > 1 && candidate < lastPage) pageNumbers.add(candidate);
  }
  const orderedPages = [...pageNumbers].sort((a, b) => a - b);

  return (
    <div className="pagination-controls" aria-label="Phân trang">
      <span className="pagination-summary">
        {loading ? "Đang tải..." : `${start}-${end} / ${totalRecords} bản ghi`}
      </span>
      <label className="pagination-size">
        Mỗi trang
        <select
          value={pageSize}
          disabled={loading}
          onChange={(event) => onPageSizeChange(Number(event.target.value))}
          aria-label="Số bản ghi mỗi trang"
        >
          {[10, 20, 50].map((size) => (
            <option key={size} value={size}>{size}</option>
          ))}
        </select>
      </label>
      <button
        type="button"
        className="refresh-btn secondary-btn pagination-button"
        disabled={loading || page <= 1}
        onClick={() => onPageChange(page - 1)}
      >
        Trước
      </button>
      <div className="pagination-pages">
        {orderedPages.map((number, index) => (
          <span key={number} className="pagination-page-wrap">
            {index > 0 && number - orderedPages[index - 1] > 1 && <span aria-hidden="true">…</span>}
            <button
              type="button"
              className={`refresh-btn pagination-page${number === page ? " active" : ""}`}
              disabled={loading}
              aria-current={number === page ? "page" : undefined}
              onClick={() => onPageChange(number)}
            >
              {number}
            </button>
          </span>
        ))}
      </div>
      <button
        type="button"
        className="refresh-btn secondary-btn pagination-button"
        disabled={loading || page >= lastPage}
        onClick={() => onPageChange(page + 1)}
      >
        Sau
      </button>
    </div>
  );
}
