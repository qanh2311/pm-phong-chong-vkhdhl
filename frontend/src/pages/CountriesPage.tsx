import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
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

type CountryForm = {
  code: string;
  name: string;
  name_en: string;
  is_active: boolean;
};

const emptyForm: CountryForm = {
  code: "",
  name: "",
  name_en: "",
  is_active: true,
};

export default function CountriesPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const { id: routeId } = useParams<{ id: string }>();

  const [countries, setCountries] = useState<Country[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);

  const [search, setSearch] = useState("");
  const [status, setStatus] = useState<CountryStatus>("all");

  const [form, setForm] = useState<CountryForm>(emptyForm);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [deletingId, setDeletingId] = useState<number | null>(null);

  const isCreateRoute = location.pathname === "/countries/new";
  const isEditRoute = location.pathname.endsWith("/edit");
  const parsedRouteId = routeId === undefined ? NaN : Number(routeId);
  const isValidRouteId =
    routeId !== undefined &&
    /^\d+$/.test(routeId) &&
    Number.isSafeInteger(parsedRouteId) &&
    parsedRouteId > 0;
  const routeCountry = isValidRouteId
    ? countries.find((item) => item.id === parsedRouteId)
    : undefined;
  const editingId = isEditRoute && routeCountry ? routeCountry.id : null;
  const formOpen =
    isCreateRoute || (isEditRoute && routeCountry !== undefined);
  const routeMessage =
    routeId === undefined || !isEditRoute
      ? ""
      : !isValidRouteId
        ? "ID quốc gia không hợp lệ. ID phải là số nguyên dương."
        : !loading && !error && !routeCountry
          ? "Không tìm thấy quốc gia với ID này."
          : "";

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

  useEffect(() => {
    if (isCreateRoute) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- The URL selects the active form.
      setForm({ ...emptyForm });
      setFormError("");
      setNotice("");
    } else if (isEditRoute && routeCountry) {
      setForm({
        code: routeCountry.code,
        name: routeCountry.name,
        name_en: routeCountry.name_en ?? "",
        is_active: routeCountry.is_active,
      });
      setFormError("");
      setNotice("");
    }
  }, [isCreateRoute, isEditRoute, location.pathname, routeCountry]);

  const sortedCountries = [...countries].sort((a, b) => a.id - b.id);

  function openCreate() {
    navigate("/countries/new");
  }

  function openEdit(country: Country) {
    navigate(`/countries/${country.id}/edit`);
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving) return;

    setFormError("");
    setNotice("");

    const code = form.code.trim().toUpperCase();
    const name = form.name.trim();

    if (!/^[A-Z]{2}$/.test(code)) {
      setFormError("Mã quốc gia phải gồm đúng 2 chữ cái tiếng Anh (A-Z).");
      return;
    }
    if (name.length < 2 || name.length > 255) {
      setFormError("Tên quốc gia phải có từ 2 đến 255 ký tự.");
      return;
    }
    if (form.name_en.trim().length > 255) {
      setFormError("Tên tiếng Anh không được vượt quá 255 ký tự.");
      return;
    }

    const editing = editingId !== null;
    setSaving(true);

    try {
      const response = await apiFetch(
        editing ? `/api/countries/${editingId}` : "/api/countries",
        {
          method: editing ? "PUT" : "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            code,
            name,
            name_en: form.name_en.trim(),
            is_active: form.is_active,
          }),
        },
      );

      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(response, "Không thể lưu thông tin quốc gia"),
        );
      }

      navigate("/countries", { replace: true });
      setNotice(
        editing
          ? "Cập nhật quốc gia thành công."
          : "Thêm quốc gia thành công.",
      );
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }

  async function deleteCountry(country: Country) {
    if (
      deletingId !== null ||
      !window.confirm(`Xóa quốc gia "${country.name}"?`)
    ) {
      return;
    }

    setDeletingId(country.id);
    setError("");
    setNotice("");

    try {
      const response = await apiFetch(`/api/countries/${country.id}`, {
        method: "DELETE",
      });

      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(response, "Không thể xóa quốc gia"),
        );
      }

      setNotice("Xóa quốc gia thành công.");
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setDeletingId(null);
    }
  }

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
          <button
            type="button"
            className="refresh-btn"
            disabled={saving}
            onClick={openCreate}
          >
            + Thêm quốc gia
          </button>
        </div>
      </div>

      {notice && (
        <p className="success-message" role="status">
          {notice}
        </p>
      )}

      {routeMessage && (
        <div>
          <p className="error-message" role="alert">
            {routeMessage}
          </p>
          <button
            type="button"
            className="refresh-btn secondary-btn"
            onClick={() => navigate("/countries", { replace: true })}
          >
            Quay về danh sách
          </button>
        </div>
      )}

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
                  <th>STT</th>
                  <th>Mã quốc gia</th>
                  <th>Tên quốc gia</th>
                  <th>Tên tiếng Anh</th>
                  <th>Trạng thái</th>
                  <th>Thao tác</th>
                </tr>
              </thead>

              <tbody>
                {sortedCountries.map((country, index) => (
                  <tr key={country.id}>
                    <td>{index + 1}</td>
                    <td>
                      <strong>{country.code}</strong>
                    </td>
                    <td>{country.name}</td>
                    <td>{country.name_en || "—"}</td>
                    <td>
                      {country.is_active ? "Đang hoạt động" : "Ngừng hoạt động"}
                    </td>
                    <td>
                      <div className="file-actions">
                        <button
                          type="button"
                          className="table-action"
                          disabled={saving || deletingId !== null}
                          onClick={() => openEdit(country)}
                        >
                          Sửa
                        </button>
                        <button
                          type="button"
                          className="delete-file-btn"
                          disabled={saving || deletingId !== null}
                          onClick={() => void deleteCountry(country)}
                        >
                          {deletingId === country.id ? "Đang xóa..." : "Xóa"}
                        </button>
                      </div>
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

      {formOpen && (
        <div className="modal-overlay">
          <form
            className="entry-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="country-form-title"
            onSubmit={(event) => void save(event)}
          >
            <h3 id="country-form-title">
              {editingId === null ? "Thêm quốc gia" : "Sửa quốc gia"}
            </h3>

            <label htmlFor="country-code">Mã quốc gia (alpha-2) *</label>
            <input
              id="country-code"
              value={form.code}
              maxLength={2}
              disabled={saving}
              placeholder="Ví dụ: VN"
              onChange={(event) =>
                setForm({ ...form, code: event.target.value.toUpperCase() })
              }
            />

            <label htmlFor="country-name">Tên quốc gia *</label>
            <input
              id="country-name"
              value={form.name}
              maxLength={255}
              disabled={saving}
              onChange={(event) =>
                setForm({ ...form, name: event.target.value })
              }
            />

            <label htmlFor="country-name-en">Tên tiếng Anh</label>
            <input
              id="country-name-en"
              value={form.name_en}
              maxLength={255}
              disabled={saving}
              onChange={(event) =>
                setForm({ ...form, name_en: event.target.value })
              }
            />

            <label className="wmd-type-checkbox">
              <input
                type="checkbox"
                checked={form.is_active}
                disabled={saving}
                onChange={(event) =>
                  setForm({ ...form, is_active: event.target.checked })
                }
              />
              Đang hoạt động
            </label>

            {formError && (
              <p className="error-message" role="alert">
                {formError}
              </p>
            )}

            <div className="form-actions">
              <button
                type="button"
                className="refresh-btn secondary-btn"
                disabled={saving}
                onClick={() => navigate("/countries", { replace: true })}
              >
                Hủy
              </button>
              <button type="submit" className="refresh-btn" disabled={saving}>
                {saving
                  ? "Đang lưu..."
                  : editingId === null
                    ? "Thêm"
                    : "Lưu thay đổi"}
              </button>
            </div>
          </form>
        </div>
      )}
    </section>
  );
}
