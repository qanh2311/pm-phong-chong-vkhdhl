import { useEffect, useState } from "react";
import { apiErrorMessage } from "../apiError";
import { apiFetch } from "../apiFetch";

type Country = {
  id: number;
  code: string;
  name: string;
  name_en: string | null;
  is_active: boolean;
};

type CountryStatus = "all" | "active" | "inactive";

export default function CountriesPage() {
  const [countries, setCountries] = useState<Country[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);

  const [search, setSearch] = useState("");
  const [status, setStatus] = useState<CountryStatus>("all");

  useEffect(() => {
    const controller = new AbortController();

    async function loadCountries() {
      setLoading(true);
      setError("");

      try {
        const params = new URLSearchParams();
        const keyword = search.trim();

        if (keyword) {
          params.set("q", keyword);
        }

        params.set("status", status);

        const response = await apiFetch(`/api/countries?${params.toString()}`, {
          signal: controller.signal,
        });

        if (!response.ok) {
          throw new Error(
            await apiErrorMessage(response, "Không thể tải danh sách quốc gia"),
          );
        }

        const data: unknown = await response.json();

        if (!Array.isArray(data)) {
          throw new Error("Dữ liệu API không hợp lệ");
        }

        if (!controller.signal.aborted) {
          setCountries(data as Country[]);
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
        }
      } finally {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      }
    }

    const timer = window.setTimeout(() => {
      void loadCountries();
    }, 300);

    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [refreshKey, search, status]);

  const sortedCountries = [...countries].sort((a, b) => a.id - b.id);

  return (
    <section className="content-card">
      <div className="types-header">
        <div>
          <h2>Danh sách quốc gia</h2>
          <p>Quản lý danh mục quốc gia trong hệ thống VKHDHL.</p>
        </div>

        <div className="types-actions">
          <button
            type="button"
            className="refresh-btn secondary-btn"
            disabled={loading}
            onClick={() => setRefreshKey((key) => key + 1)}
          >
            Làm mới
          </button>
        </div>
      </div>

      <div className="list-filters">
        <label className="filter-field" htmlFor="country-search">
          <span>Tìm kiếm quốc gia</span>
          <input
            id="country-search"
            type="search"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="Nhập mã hoặc tên quốc gia..."
          />
        </label>

        <label className="filter-field" htmlFor="country-status">
          <span>Trạng thái</span>
          <select
            id="country-status"
            value={status}
            onChange={(event) => setStatus(event.target.value as CountryStatus)}
          >
            <option value="all">Tất cả</option>
            <option value="active">Đang hoạt động</option>
            <option value="inactive">Ngừng hoạt động</option>
          </select>
        </label>
      </div>

      {loading && <p>Đang tải dữ liệu...</p>}

      {error && (
        <p className="error-message" role="alert">
          {error}
        </p>
      )}

      {!loading && !error && (
        <>
          <p className="record-count">
            Số quốc gia tìm thấy: <strong>{countries.length}</strong>
          </p>

          <div className="table-scroll">
            <table className="document-types-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Mã quốc gia</th>
                  <th>Tên quốc gia</th>
                  <th>Tên tiếng Anh</th>
                  <th>Trạng thái</th>
                </tr>
              </thead>

              <tbody>
                {sortedCountries.map((country) => (
                  <tr key={country.id}>
                    <td>{country.id}</td>
                    <td>
                      <strong>{country.code}</strong>
                    </td>
                    <td>{country.name}</td>
                    <td>{country.name_en || "—"}</td>
                    <td>
                      {country.is_active ? "Đang hoạt động" : "Ngừng hoạt động"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {countries.length === 0 && (
            <p className="empty-message">
              {search.trim()
                ? "Không tìm thấy quốc gia phù hợp."
                : "Chưa có quốc gia nào."}
            </p>
          )}
        </>
      )}
    </section>
  );
}
