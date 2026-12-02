import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { apiErrorMessage } from "../../apiError";
import { apiFetch } from "../../apiFetch";
import { isPaginatedResult } from "../../apiPagination";
import PaginationControls from "../../components/common/PaginationControls";

type LegalDocType = {
  id: number;
  code: string;
  name: string;
  description: string | null;
  is_active: boolean;
};

type LegalDocTypeForm = {
  code: string;
  name: string;
  description: string;
  is_active: boolean;
};

type StatusFilter = "all" | "active" | "inactive";

const emptyForm: LegalDocTypeForm = {
  code: "",
  name: "",
  description: "",
  is_active: true,
};

function isLegalDocType(value: unknown): value is LegalDocType {
  return (
    typeof value === "object" &&
    value !== null &&
    "id" in value &&
    typeof value.id === "number" &&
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

export default function LegalDocTypesPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const { id: routeId } = useParams<{ id: string }>();

  // 1. Danh sách và bộ lọc.
  const [items, setItems] = useState<LegalDocType[]>([]);
  const [loading, setLoading] = useState(true);
  const [refreshKey, setRefreshKey] = useState(0);
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState<StatusFilter>("all");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [totalRecords, setTotalRecords] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  // 2. Dữ liệu chi tiết.
  const [selectedItem, setSelectedItem] = useState<LegalDocType | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailError, setDetailError] = useState("");

  // 3. Form thêm và sửa.
  const [form, setForm] = useState<LegalDocTypeForm>(emptyForm);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [deletingId, setDeletingId] = useState<number | null>(null);

  const isCreateRoute = location.pathname === "/legal-doc-types/new";
  const isEditRoute = location.pathname.endsWith("/edit");
  const isDetailRoute = routeId !== undefined && !isEditRoute;

  const parsedRouteId = routeId === undefined ? NaN : Number(routeId);

  const isValidRouteId =
    routeId !== undefined &&
    /^\d+$/.test(routeId) &&
    Number.isSafeInteger(parsedRouteId) &&
    parsedRouteId > 0;

  const routeItem =
    isValidRouteId && selectedItem?.id === parsedRouteId ? selectedItem : null;
  const formOpen = isCreateRoute || (isEditRoute && routeItem !== null);
  const listLoading = routeId === undefined && loading;

  // 4. GET danh sách loại văn bản pháp lý.
  useEffect(() => {
    if (routeId !== undefined) {
      return;
    }

    const controller = new AbortController();

    async function load() {
      setLoading(true);
      setError("");

      try {
        const params = new URLSearchParams();
        const keyword = search.trim();

        if (keyword) {
          params.set("q", keyword);
        }
        params.set("status", status);
        params.set("page", String(page));
        params.set("page_size", String(pageSize));

        const queryString = params.toString();
        const url = `/api/legal-doc-types${
          queryString ? `?${queryString}` : ""
        }`;

        const response = await apiFetch(url, {
          signal: controller.signal,
        });

        if (!response.ok) {
          throw new Error(
            await apiErrorMessage(
              response,
              "Không thể tải danh sách loại văn bản pháp lý",
            ),
          );
        }

        const data: unknown = await response.json();

        if (!isPaginatedResult(data, isLegalDocType)) {
          throw new Error(
            "Dữ liệu danh sách loại văn bản pháp lý không hợp lệ",
          );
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
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      }
    }

    const timer = window.setTimeout(() => void load(), 300);

    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [routeId, refreshKey, search, status, page, pageSize]);

  // 5. GET chi tiết theo ID.
  // Sử dụng cho cả trang chi tiết và trang sửa.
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
          `/api/legal-doc-types/${parsedRouteId}`,
          { signal: controller.signal },
        );

        if (!response.ok) {
          throw new Error(
            await apiErrorMessage(
              response,
              "Không thể tải thông tin loại văn bản pháp lý",
            ),
          );
        }

        const data: unknown = await response.json();

        if (!isLegalDocType(data)) {
          throw new Error("Dữ liệu chi tiết không hợp lệ");
        }

        if (!controller.signal.aborted) {
          setSelectedItem(data);
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setDetailError(err instanceof Error ? err.message : "Có lỗi xảy ra");
        }
      } finally {
        if (!controller.signal.aborted) {
          setDetailLoading(false);
        }
      }
    }

    void loadDetail();

    return () => controller.abort();
  }, [routeId, isValidRouteId, parsedRouteId]);

  // 6. Đồng bộ dữ liệu vào form khi mở trang thêm hoặc sửa.
  useEffect(() => {
    if (isCreateRoute) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- URL selects the active form.
      setForm({ ...emptyForm });
      setFormError("");
      setNotice("");
    } else if (isEditRoute && routeItem) {
      setForm({
        code: routeItem.code,
        name: routeItem.name,
        description: routeItem.description ?? "",
        is_active: routeItem.is_active,
      });
      setFormError("");
      setNotice("");
    }
  }, [isCreateRoute, isEditRoute, location.pathname, routeItem]);

  const filteredItems = items;

  function openCreate() {
    navigate("/legal-doc-types/new");
  }

  function openDetail(item: LegalDocType) {
    navigate(`/legal-doc-types/${item.id}`);
  }

  function openEdit(item: LegalDocType) {
    navigate(`/legal-doc-types/${item.id}/edit`);
  }

  // 8. POST hoặc PUT.
  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (saving) return;
    if (isEditRoute && !routeItem) return;

    setFormError("");

    const payload: LegalDocTypeForm = {
      code: form.code.trim(),
      name: form.name.trim(),
      description: form.description.trim(),
      is_active: form.is_active,
    };

    // Kiểm tra theo giới hạn của database.
    if (payload.code.length < 2 || payload.code.length > 50) {
      setFormError("Mã loại văn bản phải có từ 2 đến 50 ký tự.");
      return;
    }

    if (payload.name.length < 2 || payload.name.length > 255) {
      setFormError("Tên loại văn bản phải có từ 2 đến 255 ký tự.");
      return;
    }

    const editing = isEditRoute && routeItem !== null;
    const url = editing
      ? `/api/legal-doc-types/${routeItem.id}`
      : "/api/legal-doc-types";

    setSaving(true);

    try {
      const response = await apiFetch(url, {
        method: editing ? "PUT" : "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify(payload),
      });

      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(response, "Không thể lưu loại văn bản pháp lý"),
        );
      }

      navigate("/legal-doc-types", { replace: true });

      setNotice(
        editing
          ? "Cập nhật loại văn bản pháp lý thành công."
          : "Thêm loại văn bản pháp lý thành công.",
      );

      setRefreshKey((key) => key + 1);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }

  // 9. DELETE.
  async function deleteType(item: LegalDocType) {
    if (deletingId !== null) return;

    const confirmed = window.confirm(
      `Bạn có chắc chắn muốn xóa loại văn bản "${item.name}" không?`,
    );

    if (!confirmed) return;

    setDeletingId(item.id);
    setError("");
    setNotice("");

    try {
      const response = await apiFetch(`/api/legal-doc-types/${item.id}`, {
        method: "DELETE",
      });

      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(response, "Không thể xóa loại văn bản pháp lý"),
        );
      }

      setNotice("Xóa loại văn bản pháp lý thành công.");
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setDeletingId(null);
    }
  }

  const invalidRouteMessage =
    routeId !== undefined && !isValidRouteId
      ? "ID loại văn bản pháp lý không hợp lệ. ID phải là số nguyên dương."
      : "";

  return (
    <section className="content-card">
      {/* HEADER */}
      <div className="types-header">
        <div>
          <h2>
            {isDetailRoute
              ? "Chi tiết loại văn bản pháp lý"
              : isEditRoute
                ? "Cập nhật loại văn bản pháp lý"
                : isCreateRoute
                  ? "Thêm loại văn bản pháp lý"
                  : "Danh sách loại văn bản pháp lý"}
          </h2>
          <p>Quản lý danh mục loại văn bản pháp lý trong hệ thống.</p>
        </div>

        <div className="types-actions">
          {isDetailRoute ? (
            <>
              <button
                type="button"
                className="refresh-btn secondary-btn"
                onClick={() => navigate("/legal-doc-types")}
              >
                Quay lại
              </button>

              {routeItem && (
                <button
                  type="button"
                  className="refresh-btn"
                  onClick={() => openEdit(routeItem)}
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
                disabled={listLoading || saving}
                onClick={() => setRefreshKey((key) => key + 1)}
              >
                Làm mới
              </button>

              <button
                type="button"
                className="refresh-btn"
                disabled={listLoading || saving}
                onClick={openCreate}
              >
                + Thêm loại văn bản
              </button>
            </>
          )}
        </div>
      </div>

      {/* THÔNG BÁO */}
      {notice && (
        <p className="success-message" role="status">
          {notice}
        </p>
      )}

      {/* TRANG CHI TIẾT */}
      {isDetailRoute && (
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

          {routeItem && (
            <div>
              <h3>Thông tin loại văn bản pháp lý</h3>

              <table className="document-types-table">
                <tbody>
                  <tr>
                    <th>ID</th>
                    <td>{routeItem.id}</td>
                  </tr>
                  <tr>
                    <th>Mã loại văn bản</th>
                    <td>{routeItem.code}</td>
                  </tr>
                  <tr>
                    <th>Tên loại văn bản</th>
                    <td>{routeItem.name}</td>
                  </tr>
                  <tr>
                    <th>Mô tả</th>
                    <td>{routeItem.description || "—"}</td>
                  </tr>
                  <tr>
                    <th>Trạng thái</th>
                    <td>
                      {routeItem.is_active
                        ? "Đang hoạt động"
                        : "Ngừng hoạt động"}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          )}
        </>
      )}

      {/* DANH SÁCH */}
      {!isDetailRoute && (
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
            <label className="filter-field" htmlFor="legal-doc-type-search">
              Tìm kiếm
              <input
                id="legal-doc-type-search"
                type="search"
                value={search}
                placeholder="Nhập mã hoặc tên loại văn bản..."
                onChange={(event) => {
                  setSearch(event.target.value);
                  setPage(1);
                }}
              />
            </label>

            <label className="filter-field" htmlFor="legal-doc-type-status">
              Trạng thái
              <select
                id="legal-doc-type-status"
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

          {listLoading ? (
            <p>Đang tải dữ liệu...</p>
          ) : (
            !error && (
              <>
                <p className="record-count">
                  Hiển thị <strong>{filteredItems.length}</strong> /{" "}
                  {totalRecords} loại văn bản
                </p>

                <div className="table-scroll">
                  <table className="document-types-table">
                    <thead>
                      <tr>
                        <th>STT</th>
                        <th>Mã loại</th>
                        <th>Tên loại văn bản</th>
                        <th>Mô tả</th>
                        <th>Trạng thái</th>
                        <th>Thao tác</th>
                      </tr>
                    </thead>

                    <tbody>
                      {filteredItems.map((item, index) => (
                        <tr key={item.id}>
                          <td>{(page - 1) * pageSize + index + 1}</td>
                          <td>{item.code}</td>
                          <td>{item.name}</td>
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
                                onClick={() => void deleteType(item)}
                              >
                                {deletingId === item.id ? "Đang xóa..." : "Xóa"}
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
                      ? "Không tìm thấy loại văn bản phù hợp."
                      : "Chưa có loại văn bản pháp lý nào."}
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

      {/* FORM THÊM / SỬA */}
      {formOpen && (
        <div className="modal-overlay">
          <form
            className="entry-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="legal-doc-type-form-title"
            onSubmit={(event) => void save(event)}
          >
            <h3 id="legal-doc-type-form-title">
              {isCreateRoute
                ? "Thêm loại văn bản pháp lý"
                : "Cập nhật loại văn bản pháp lý"}
            </h3>

            <label htmlFor="legal-doc-type-code">Mã loại văn bản *</label>
            <input
              id="legal-doc-type-code"
              value={form.code}
              maxLength={50}
              required
              disabled={saving}
              onChange={(event) =>
                setForm({ ...form, code: event.target.value })
              }
            />

            <label htmlFor="legal-doc-type-name">Tên loại văn bản *</label>
            <input
              id="legal-doc-type-name"
              value={form.name}
              maxLength={255}
              required
              disabled={saving}
              onChange={(event) =>
                setForm({ ...form, name: event.target.value })
              }
            />

            <label htmlFor="legal-doc-type-description">Mô tả</label>
            <textarea
              id="legal-doc-type-description"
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
                onClick={() => navigate("/legal-doc-types", { replace: true })}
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
