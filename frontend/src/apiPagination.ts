export type PaginationInfo = {
  page: number;
  page_size: number;
  total_records: number;
  total_pages: number;
};

export type PaginatedResult<T> = {
  data: T[];
  pagination: PaginationInfo;
};

export function isPaginatedResult<T>(
  value: unknown,
  isItem: (item: unknown) => item is T,
): value is PaginatedResult<T> {
  if (typeof value !== "object" || value === null) return false;
  const result = value as Record<string, unknown>;
  if (!Array.isArray(result.data) || !result.data.every(isItem)) return false;
  if (typeof result.pagination !== "object" || result.pagination === null) {
    return false;
  }
  const pagination = result.pagination as Record<string, unknown>;
  return (
    Number.isInteger(pagination.page) &&
    Number.isInteger(pagination.page_size) &&
    Number.isInteger(pagination.total_records) &&
    Number.isInteger(pagination.total_pages)
  );
}
