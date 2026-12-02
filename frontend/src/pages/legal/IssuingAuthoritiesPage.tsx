import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { apiErrorMessage } from "../../apiError";
import { apiFetch } from "../../apiFetch";
import { isPaginatedResult } from "../../apiPagination";
import PaginationControls from "../../components/common/PaginationControls";

type IssuingAuthority = {
  id: number;
  country_id: number | null;
  country_name: string | null;
  code: string;
  name: string;
  description: string | null;
  is_active: boolean;
};

type Country = {
  id: number;
  code: string;
  name: string;
  is_active: boolean;
};

type AuthorityForm = {
  country_id: string;
  code: string;
  name: string;
  description: string;
  is_active: boolean;
};

type StatusFilter = "all" | "active" | "inactive";

const emptyForm: AuthorityForm = {
  country_id: "",
  code: "",
  name: "",
  description: "",
  is_active: true,
};

function isAuthority(value: unknown): value is IssuingAuthority {
  return (
    typeof value === "object" &&
    value !== null &&
    "id" in value &&
    typeof value.id === "number" &&
    "country_id" in value &&
    (typeof value.country_id === "number" || value.country_id === null) &&
    "country_name" in value &&
    (typeof value.country_name === "string" || value.country_name === null) &&
    "code" in value &&
    typeof value.code === "string" &&
    "name" in value &&
    typeof value.name === "string" &&
    "description" in value &&
    (typeof value.description === "string" || value.description === null) &&
    "is_active" in value &&
    typeof value.is_active === "boolean"
  );
}

function isCountry(value: unknown): value is Country {
  return (
    typeof value === "object" &&
    value !== null &&
    "id" in value &&
    typeof value.id === "number" &&
    "code" in value &&
    typeof value.code === "string" &&
    "name" in value &&
    typeof value.name === "string" &&
    "is_active" in value &&
    typeof value.is_active === "boolean"
  );
}

function textLength(value: string) {
  return Array.from(value).length;
}

export default function IssuingAuthoritiesPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const { id: routeId } = useParams<{ id: string }>();

  const [items, setItems] = useState<IssuingAuthority[]>([]);
  const [countries, setCountries] = useState<Country[]>([]);
  const [loading, setLoading] = useState(true);
  const [countriesLoading, setCountriesLoading] = useState(true);
  const [refreshKey, setRefreshKey] = useState(0);
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState<StatusFilter>("all");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [totalRecords, setTotalRecords] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [error, setError] = useState("");
  const [countriesError, setCountriesError] = useState("");
  const [notice, setNotice] = useState("");

  const [selectedItem, setSelectedItem] = useState<IssuingAuthority | null>(
    null,
  );
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailError, setDetailError] = useState("");

  const [form, setForm] = useState<AuthorityForm>(emptyForm);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [deletingId, setDeletingId] = useState<number | null>(null);

  const isCreateRoute = location.pathname === "/issuing-authorities/new";
  const isEditRoute = location.pathname.endsWith("/edit");
  const isDetailRoute =
    routeId !== undefined && !isEditRoute && !isCreateRoute;
  const parsedRouteId = routeId === undefined ? NaN : Number(routeId);
  const isValidRouteId =
    routeId !== undefined &&
    /^\d+$/.test(routeId) &&
    Number.isSafeInteger(parsedRouteId) &&
    parsedRouteId > 0;
  const routeAuthority =
    isValidRouteId && selectedItem?.id === parsedRouteId ? selectedItem : null;
  const formOpen =
    isCreateRoute || (isEditRoute && routeAuthority !== null);

  useEffect(() => {
    const controller = new AbortController();

    async function loadAuthorities() {
      setLoading(true);
      setError("");

      try {
        const params = new URLSearchParams();
        const keyword = search.trim();
        if (keyword) params.set("q", keyword);
        params.set("status", status);
        params.set("page", String(page));
        params.set("page_size", String(pageSize));

        const query = params.toString();
        const response = await apiFetch(
          `/api/issuing-authorities${query ? `?${query}` : ""}`,
          { signal: controller.signal },
        );

        if (!response.ok) {
          throw new Error(
            await apiErrorMessage(
              response,
              "Không thể tải danh sách cơ quan ban hành",
            ),
          );
        }

        const data: unknown = await response.json();
        if (!isPaginatedResult(data, isAuthority)) {
          throw new Error("Dữ liệu danh sách cơ quan ban hành không hợp lệ");
        }

        if (!controller.signal.aborted) {
          setItems(data.data);
          setTotalRecords(data.pagination.total_records);
          setTotalPages(data.pagination.total_pages);
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
        }
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }

    const timer = window.setTimeout(() => void loadAuthorities(), 300);
    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [refreshKey, search, status, page, pageSize]);

  useEffect(() => {
    const controller = new AbortController();

    async function loadCountries() {
      setCountriesLoading(true);
      setCountriesError("");

      try {
        const response = await apiFetch("/api/countries?status=active&reference=true", {
          signal: controller.signal,
        });
        if (!response.ok) {
          throw new Error(
            await apiErrorMessage(response, "Không thể tải danh sách quốc gia"),
          );
        }

        const data: unknown = await response.json();
        if (!Array.isArray(data) || !data.every(isCountry)) {
          throw new Error("Dữ liệu danh sách quốc gia không hợp lệ");
        }

        if (!controller.signal.aborted) {
          setCountries(data.filter((country) => country.is_active));
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setCountriesError(
            err instanceof Error ? err.message : "Có lỗi xảy ra",
          );
        }
      } finally {
        if (!controller.signal.aborted) setCountriesLoading(false);
      }
    }

    void loadCountries();
    return () => controller.abort();
  }, []);

  useEffect(() => {
    if (routeId === undefined || !isValidRouteId) {
      return;
    }

    const controller = new AbortController();

    async function loadDetail() {
      setDetailLoading(true);
      setDetailError("");

      try {
        const response = await apiFetch(
          `/api/issuing-authorities/${parsedRouteId}`,
          { signal: controller.signal },
        );
        if (!response.ok) {
          throw new Error(
            await apiErrorMessage(
              response,
              "Không thể tải thông tin cơ quan ban hành",
            ),
          );
        }

        const data: unknown = await response.json();
        if (!isAuthority(data)) {
          throw new Error("Dữ liệu chi tiết cơ quan ban hành không hợp lệ");
        }

        if (!controller.signal.aborted) setSelectedItem(data);
      } catch (err) {
        if (!controller.signal.aborted) {
          setDetailError(err instanceof Error ? err.message : "Có lỗi xảy ra");
        }
      } finally {
        if (!controller.signal.aborted) setDetailLoading(false);
      }
    }

    void loadDetail();
    return () => controller.abort();
  }, [routeId, isValidRouteId, parsedRouteId]);

  useEffect(() => {
    if (isCreateRoute) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- URL selects the active form.
      setForm({ ...emptyForm });
      setFormError("");
      setNotice("");
    } else if (isEditRoute && routeAuthority) {
      setForm({
        country_id:
          routeAuthority.country_id === null
            ? ""
            : String(routeAuthority.country_id),
        code: routeAuthority.code,
        name: routeAuthority.name,
        description: routeAuthority.description ?? "",
        is_active: routeAuthority.is_active,
      });
      setFormError("");
      setNotice("");
    }
  }, [isCreateRoute, isEditRoute, location.pathname, routeAuthority]);

  const filteredItems = items;

  function openCreate() {
    navigate("/issuing-authorities/new");
  }

  function openDetail(item: IssuingAuthority) {
    navigate(`/issuing-authorities/${item.id}`);
  }

  function openEdit(item: IssuingAuthority) {
    navigate(`/issuing-authorities/${item.id}/edit`);
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving || (isEditRoute && !routeAuthority)) return;

    setFormError("");
    setNotice("");

    const code = form.code.trim();
    const name = form.name.trim();
    const description = form.description.trim();
    if (textLength(code) < 2 || textLength(code) > 50) {
      setFormError("Mã cơ quan ban hành phải có từ 2 đến 50 ký tự.");
      return;
    }
    if (textLength(name) < 2 || textLength(name) > 255) {
      setFormError("Tên cơ quan ban hành phải có từ 2 đến 255 ký tự.");
      return;
    }

    const editing = isEditRoute && routeAuthority !== null;
    setSaving(true);

    try {
      const response = await apiFetch(
        editing
          ? `/api/issuing-authorities/${routeAuthority.id}`
          : "/api/issuing-authorities",
        {
          method: editing ? "PUT" : "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            country_id: form.country_id ? Number(form.country_id) : null,
            code,
            name,
            description,
            is_active: form.is_active,
          }),
        },
      );

      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(response, "Không thể lưu cơ quan ban hành"),
        );
      }

      navigate("/issuing-authorities", { replace: true });
      setNotice(
        editing
          ? "Cập nhật cơ quan ban hành thành công."
          : "Thêm cơ quan ban hành thành công.",
      );
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }

  async function deleteAuthority(item: IssuingAuthority) {
    if (deletingId !== null) return;
    if (
      !window.confirm(
        `Xóa cơ quan ban hành "${item.name}"?\n` +
          "Không thể xóa nếu cơ quan này đang được văn bản pháp lý sử dụng.",
      )
    ) {
      return;
    }

    setDeletingId(item.id);
    setError("");
    setNotice("");

    try {
      const response = await apiFetch(`/api/issuing-authorities/${item.id}`, {
        method: "DELETE",
      });
      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(response, "Không thể xóa cơ quan ban hành"),
        );
      }

      setNotice("Xóa cơ quan ban hành thành công.");
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setDeletingId(null);
    }
  }

  const invalidRouteMessage =
    routeId !== undefined && !isValidRouteId
      ? "ID cơ quan ban hành không hợp lệ. ID phải là số nguyên dương."
      : "";

  return (
    <section className="content-card">
      <div className="types-header">
        <div>
          <h2>
            {isDetailRoute
              ? "Chi tiết cơ quan ban hành"
              : isEditRoute
                ? "Cập nhật cơ quan ban hành"
                : isCreateRoute
                  ? "Thêm cơ quan ban hành"
                  : "Danh sách cơ quan ban hành"}
          </h2>
          <p>Quản lý cơ quan ban hành văn bản pháp lý trong hệ thống.</p>
        </div>

        <div className="types-actions">
          {isDetailRoute ? (
            <>
              <button
                type="button"
                className="refresh-btn secondary-btn"
                onClick={() => navigate("/issuing-authorities")}
              >
                Quay lại
              </button>
              {routeAuthority && (
                <button
                  type="button"
                  className="refresh-btn"
                  onClick={() => openEdit(routeAuthority)}
                >
                  Sửa thông tin
                </button>
              )}
            </>
          ) : (
            <>
              <button
                type="button"
                className="refresh-btn secondary-btn"
                disabled={loading || saving}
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
                + Thêm cơ quan ban hành
              </button>
            </>
          )}
        </div>
      </div>

      {notice && (
        <p className="success-message" role="status">
          {notice}
        </p>
      )}

      {isDetailRoute ? (
        <>
          {invalidRouteMessage && (
            <p className="error-message" role="alert">
              {invalidRouteMessage}
            </p>
          )}
          {isValidRouteId && detailLoading && <p>Đang tải thông tin...</p>}
          {isValidRouteId && detailError && (
            <p className="error-message" role="alert">
              {detailError}
            </p>
          )}
          {routeAuthority && (
            <div className="table-scroll">
              <table className="document-types-table">
                <tbody>
                  <tr>
                    <th>ID</th>
                    <td>{routeAuthority.id}</td>
                  </tr>
                  <tr>
                    <th>Mã cơ quan</th>
                    <td>{routeAuthority.code}</td>
                  </tr>
                  <tr>
                    <th>Tên cơ quan</th>
                    <td>{routeAuthority.name}</td>
                  </tr>
                  <tr>
                    <th>Quốc gia</th>
                    <td>
                      {routeAuthority.country_name ??
                        (routeAuthority.country_id
                          ? `Quốc gia #${routeAuthority.country_id}`
                          : "Tổ chức quốc tế")}
                    </td>
                  </tr>
                  <tr>
                    <th>Mô tả</th>
                    <td>{routeAuthority.description || "—"}</td>
                  </tr>
                  <tr>
                    <th>Trạng thái</th>
                    <td>
                      {routeAuthority.is_active
                        ? "Đang hoạt động"
                        : "Ngừng hoạt động"}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          )}
        </>
      ) : (
        <>
          {invalidRouteMessage && (
            <p className="error-message" role="alert">
              {invalidRouteMessage}
            </p>
          )}
          {isEditRoute && isValidRouteId && detailLoading && (
            <p>Đang tải thông tin cần chỉnh sửa...</p>
          )}
          {isEditRoute && isValidRouteId && detailError && (
            <p className="error-message" role="alert">
              {detailError}
            </p>
          )}
          {error && (
            <p className="error-message" role="alert">
              {error}
            </p>
          )}

          <div className="list-filters">
            <label className="filter-field" htmlFor="issuing-authority-search">
              Tìm kiếm
              <input
                id="issuing-authority-search"
                type="search"
                value={search}
                placeholder="Mã, tên cơ quan hoặc quốc gia..."
                onChange={(event) => {
                  setSearch(event.target.value);
                  setPage(1);
                }}
              />
            </label>

            <label className="filter-field" htmlFor="issuing-authority-status">
              Trạng thái
              <select
                id="issuing-authority-status"
                value={status}
                onChange={(event) => {
                  setStatus(event.target.value as StatusFilter);
                  setPage(1);
                }}
              >
                <option value="all">Tất cả</option>
                <option value="active">Đang hoạt động</option>
                <option value="inactive">Ngừng hoạt động</option>
              </select>
            </label>
            <button
              type="button"
              className="refresh-btn secondary-btn"
              disabled={!search && status === "all"}
              onClick={() => {
                setSearch("");
                setStatus("all");
                setPage(1);
              }}
            >
              Xóa bộ lọc
            </button>
          </div>

          {loading ? (
            <p>Đang tải dữ liệu...</p>
          ) : (
            !error && (
              <>
                <p className="record-count">
                  Hiển thị <strong>{filteredItems.length}</strong> /{" "}
                  {totalRecords} cơ quan ban hành
                </p>
                <div className="table-scroll">
                  <table className="document-types-table">
                    <thead>
                      <tr>
                        <th>STT</th>
                        <th>Mã cơ quan</th>
                        <th>Tên cơ quan ban hành</th>
                        <th>Quốc gia</th>
                        <th>Mô tả</th>
                        <th>Trạng thái</th>
                        <th>Thao tác</th>
                      </tr>
                    </thead>
                    <tbody>
                      {filteredItems.map((item, index) => (
                        <tr key={item.id}>
                          <td>{(page - 1) * pageSize + index + 1}</td>
                          <td>
                            <strong>{item.code}</strong>
                          </td>
                          <td>{item.name}</td>
                          <td>
                            {item.country_name ??
                              (item.country_id
                                ? `Quốc gia #${item.country_id}`
                                : "Tổ chức quốc tế")}
                          </td>
                          <td>{item.description || "—"}</td>
                          <td>
                            {item.is_active
                              ? "Đang hoạt động"
                              : "Ngừng hoạt động"}
                          </td>
                          <td>
                            <div className="file-actions">
                              <button
                                type="button"
                                className="table-action"
                                onClick={() => openDetail(item)}
                              >
                                Chi tiết
                              </button>
                              <button
                                type="button"
                                className="table-action"
                                disabled={saving || deletingId !== null}
                                onClick={() => openEdit(item)}
                              >
                                Sửa
                              </button>
                              <button
                                type="button"
                                className="delete-file-btn"
                                disabled={saving || deletingId !== null}
                                onClick={() => void deleteAuthority(item)}
                              >
                                {deletingId === item.id
                                  ? "Đang xóa..."
                                  : "Xóa"}
                              </button>
                            </div>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                {filteredItems.length === 0 && (
                  <p className="empty-message">
                    {search.trim() || status !== "all"
                      ? "Không tìm thấy cơ quan ban hành phù hợp."
                      : "Chưa có cơ quan ban hành nào."}
                  </p>
                )}
                <PaginationControls
                  page={page}
                  pageSize={pageSize}
                  totalRecords={totalRecords}
                  totalPages={totalPages}
                  loading={loading}
                  onPageChange={setPage}
                  onPageSizeChange={(size) => {
                    setPageSize(size);
                    setPage(1);
                  }}
                />
              </>
            )
          )}
        </>
      )}

      {formOpen && (
        <div className="modal-overlay">
          <form
            className="entry-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="issuing-authority-form-title"
            onSubmit={(event) => void save(event)}
          >
            <h3 id="issuing-authority-form-title">
              {isCreateRoute
                ? "Thêm cơ quan ban hành"
                : "Cập nhật cơ quan ban hành"}
            </h3>

            <label htmlFor="issuing-authority-code">Mã cơ quan *</label>
            <input
              id="issuing-authority-code"
              value={form.code}
              maxLength={50}
              required
              disabled={saving}
              onChange={(event) =>
                setForm({ ...form, code: event.target.value })
              }
            />

            <label htmlFor="issuing-authority-name">Tên cơ quan *</label>
            <input
              id="issuing-authority-name"
              value={form.name}
              maxLength={255}
              required
              disabled={saving}
              onChange={(event) =>
                setForm({ ...form, name: event.target.value })
              }
            />

            <label htmlFor="issuing-authority-country">
              Quốc gia (để trống với tổ chức quốc tế)
            </label>
            <select
              id="issuing-authority-country"
              value={
                countries.some(
                  (country) => country.id === Number(form.country_id),
                )
                  ? form.country_id
                  : ""
              }
              disabled={saving || countriesLoading}
              onChange={(event) =>
                setForm({ ...form, country_id: event.target.value })
              }
            >
              <option value="">Tổ chức quốc tế / không áp dụng</option>
              {countries.map((country) => (
                <option key={country.id} value={country.id}>
                  {country.name} ({country.code})
                </option>
              ))}
            </select>
            {countriesLoading && <p>Đang tải danh sách quốc gia...</p>}
            {countriesError && (
              <p className="error-message" role="alert">
                {countriesError}
              </p>
            )}

            <label htmlFor="issuing-authority-description">Mô tả</label>
            <textarea
              id="issuing-authority-description"
              value={form.description}
              rows={3}
              disabled={saving}
              onChange={(event) =>
                setForm({ ...form, description: event.target.value })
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
                onClick={() =>
                  navigate("/issuing-authorities", { replace: true })
                }
              >
                Hủy
              </button>
              <button type="submit" className="refresh-btn" disabled={saving}>
                {saving
                  ? "Đang lưu..."
                  : isCreateRoute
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
