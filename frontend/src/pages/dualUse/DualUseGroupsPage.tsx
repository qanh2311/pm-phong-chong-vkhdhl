import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { apiErrorMessage } from "../../apiError";
import { apiFetch } from "../../apiFetch";
import { isPaginatedResult } from "../../apiPagination";
import PaginationControls from "../../components/common/PaginationControls";

// =====================================
// 1. KIỂU DỮ LIỆU
// =====================================

type DualUseGroup = {
  id: number;
  code: string;
  name: string;
  description: string | null;
  is_active: boolean;
};

type GroupForm = {
  code: string;
  name: string;
  description: string;
  is_active: boolean;
};

const emptyForm: GroupForm = {
  code: "",
  name: "",
  description: "",
  is_active: true,
};

// =====================================
// 2. COMPONENT CHÍNH
// =====================================

export default function DualUseGroupsPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const { id: routeId } = useParams<{ id: string }>();
  // Danh sách và trạng thái
  const [items, setItems] = useState<DualUseGroup[]>([]);
  const [loading, setLoading] = useState(true);
  const [refreshKey, setRefreshKey] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [totalRecords, setTotalRecords] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  // Tìm kiếm và lọc
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState("all");

  // Form thêm / sửa
  const [form, setForm] = useState<GroupForm>(emptyForm);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");

  // Popup xem chi tiết
const [deleteTarget, setDeleteTarget] = useState<DualUseGroup | null>(null);
const [deleting, setDeleting] = useState(false);
const [deleteError, setDeleteError] = useState("");

  const isCreateRoute = location.pathname === "/dual-use-groups/new";
  const isEditRoute = location.pathname.endsWith("/edit");
  const isDetailRoute =
    routeId !== undefined && !isEditRoute && !isCreateRoute;
  const parsedRouteId = routeId === undefined ? NaN : Number(routeId);
  const isValidRouteId =
    routeId !== undefined &&
    /^\d+$/.test(routeId) &&
    Number.isSafeInteger(parsedRouteId) &&
    parsedRouteId > 0;
  const routeGroup = isValidRouteId
    ? items.find((item) => item.id === parsedRouteId)
    : undefined;
  const editingId = isEditRoute && routeGroup ? routeGroup.id : null;
  const formOpen =
    isCreateRoute || (isEditRoute && routeGroup !== undefined);
  const detail = isDetailRoute ? routeGroup ?? null : null;
  const routeMessage =
    routeId === undefined
      ? ""
      : !isValidRouteId
        ? "ID nhóm hàng hóa không hợp lệ. ID phải là số nguyên dương."
        : !loading && !error && !routeGroup
          ? "Không tìm thấy nhóm hàng hóa với ID này."
          : "";

  // =====================================
  // 3. GET - TẢI DANH SÁCH
  // =====================================

  useEffect(() => {
    const controller = new AbortController();

    async function load() {
      setLoading(true);
      setError("");

      try {
        const params = new URLSearchParams({
          search: search.trim(),
          status,
          page: String(page),
          page_size: String(pageSize),
        });
        const response = await apiFetch(`/api/dual-use-groups?${params}`, {
          signal: controller.signal,
        });

        if (!response.ok) {
          const message =
            response.headers.get("content-type")?.split(";")[0].trim() ===
            "text/plain"
              ? (await response.text()).trim()
              : "";
          throw new Error(message || "Không thể tải danh sách nhóm hàng hóa");
        }

        const data: unknown = await response.json();

        if (!isPaginatedResult(data, (item): item is DualUseGroup =>
          typeof item === "object" && item !== null &&
          "id" in item && typeof item.id === "number" &&
          "code" in item && typeof item.code === "string" &&
          "name" in item && typeof item.name === "string" &&
          "is_active" in item && typeof item.is_active === "boolean"
        )) {
          throw new Error("Dữ liệu danh sách nhóm hàng hóa không hợp lệ");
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

    void load();

    return () => controller.abort();
  }, [refreshKey, search, status, page, pageSize]);

  useEffect(() => {
    if (isCreateRoute) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- The URL selects the active form.
      setForm({ ...emptyForm });
      setFormError("");
      setNotice("");
    } else if (isEditRoute && routeGroup) {
      setForm({
        code: routeGroup.code,
        name: routeGroup.name,
        description: routeGroup.description ?? "",
        is_active: routeGroup.is_active,
      });
      setFormError("");
      setNotice("");
    }
  }, [isCreateRoute, isEditRoute, location.pathname, routeGroup]);

  // =====================================
  // 4. TÌM KIẾM VÀ LỌC
  // =====================================

  const filtered = items;

  // =====================================
  // 5. MỞ FORM THÊM / SỬA
  // =====================================

  function openCreate() {
    navigate("/dual-use-groups/new");
  }

  function openEdit(item: DualUseGroup) {
    navigate(`/dual-use-groups/${item.id}/edit`);
  }

  // =====================================
  // 6. POST / PUT - LƯU DỮ LIỆU
  // =====================================

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (saving) return;

    setFormError("");

    const payload = {
      code: form.code.trim().toUpperCase(),
      name: form.name.trim(),
      description: form.description.trim(),
      is_active: form.is_active,
    };

    const editing = editingId !== null;

    setSaving(true);

    try {
      const url = editing
        ? `/api/dual-use-groups/${editingId}`
        : "/api/dual-use-groups";

      const response = await apiFetch(url, {
        method: editing ? "PUT" : "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify(payload),
      });

      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(response, "Không thể lưu nhóm hàng hóa"),
        );
      }

      navigate("/dual-use-groups", { replace: true });

      setNotice(
        editing ? "Cập nhật nhóm thành công." : "Thêm nhóm thành công.",
      );

      setRefreshKey((key) => key + 1);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }


async function deleteGroup() {
  if (!deleteTarget || deleting) return;

  setDeleting(true);
  setDeleteError("");

  try {
    const response = await apiFetch(`/api/dual-use-groups/${deleteTarget.id}`, {
      method: "DELETE",
    });

    if (!response.ok) {
      throw new Error(
        await apiErrorMessage(response, "Không thể xóa nhóm hàng hóa"),
      );
    }

    // Xóa thành công
    setDeleteTarget(null);
    setNotice("Xóa nhóm hàng hóa thành công.");

    // Tải lại danh sách từ PostgreSQL
    setRefreshKey((key) => key + 1);
  } catch (err) {
    setDeleteError(err instanceof Error ? err.message : "Có lỗi xảy ra");
  } finally {
    setDeleting(false);
  }
}


  // =====================================
  // 7. GIAO DIỆN
  // =====================================

  return (
    <section className="content-card">
      {/* HEADER */}
      <div className="types-header">
        <div>
          <h2>Nhóm hàng hóa lưỡng dụng</h2>
          <p>Quản lý danh mục nhóm hàng hóa lưỡng dụng.</p>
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
            + Thêm nhóm
          </button>
        </div>
      </div>

      {/* TÌM KIẾM VÀ LỌC */}
      <div className="list-filters">
        <label className="filter-field">
          Tìm kiếm
          <input
            type="search"
            placeholder="Mã, tên hoặc mô tả..."
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setPage(1);
            }}
          />
        </label>

        <label className="filter-field">
          Trạng thái
          <select value={status} onChange={(e) => {
            setStatus(e.target.value);
            setPage(1);
          }}>
            <option value="all">Tất cả</option>
            <option value="active">Đang sử dụng</option>
            <option value="inactive">Ngừng sử dụng</option>
          </select>
        </label>
      </div>

      {/* THÔNG BÁO */}
      {notice && (
        <p className="success-message" role="status">
          {notice}
        </p>
      )}

      {error && (
        <p className="error-message" role="alert">
          {error}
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
            onClick={() => navigate("/dual-use-groups", { replace: true })}
          >
            Quay về danh sách
          </button>
        </div>
      )}

      {/* DANH SÁCH */}
      {loading ? (
        <p>Đang tải dữ liệu...</p>
      ) : (
        !error && (
          <>
            <p className="record-count">
              Hiển thị <strong>{filtered.length}</strong> / {totalRecords} nhóm
            </p>

            <div className="table-scroll">
              <table className="document-types-table">
                <thead>
                  <tr>
                    <th>STT</th>
                    <th>Mã nhóm</th>
                    <th>Tên nhóm</th>
                    <th>Mô tả</th>
                    <th>Trạng thái</th>
                    <th>Thao tác</th>
                  </tr>
                </thead>

                <tbody>
                  {filtered.map((item, index) => (
                    <tr key={item.id}>
                      <td>{(page - 1) * pageSize + index + 1}</td>
                      <td>{item.code}</td>
                      <td>{item.name}</td>
                      <td>{item.description || "—"}</td>

                      <td>
                        {item.is_active ? "Đang sử dụng" : "Ngừng sử dụng"}
                      </td>

                      <td>
                        <div className="file-actions">
                          <button
                            type="button"
                            className="table-action"
                            onClick={() => navigate(`/dual-use-groups/${item.id}`)}
                          >
                            Chi tiết
                          </button>

                          <button
                            type="button"
                            className="table-action"
                            disabled={saving}
                            onClick={() => openEdit(item)}
                          >
                            Sửa
                          </button>

                          <button
                            type="button"
                            className="delete-file-btn"
                            disabled={saving || deleting}
                            onClick={() => {
                              setDeleteTarget(item);
                              setDeleteError("");
                              setNotice("");
                            }}
                          >
                            Xóa
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            {filtered.length === 0 && (
              <p className="empty-message">Không có nhóm hàng hóa phù hợp.</p>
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

      {/* =====================================
          8. POPUP THÊM / SỬA
      ===================================== */}

      {formOpen && (
        <div className="modal-overlay">
          <form
            className="entry-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="dual-use-form-title"
            onSubmit={(event) => void save(event)}
          >
            <h3 id="dual-use-form-title">
              {editingId === null ? "Thêm nhóm" : "Sửa nhóm"}
            </h3>

            <label htmlFor="dual-code">Mã nhóm *</label>
            <input
              id="dual-code"
              disabled={saving}
              value={form.code}
              onChange={(e) => setForm({ ...form, code: e.target.value })}
            />

            <label htmlFor="dual-name">Tên nhóm *</label>
            <input
              id="dual-name"
              disabled={saving}
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
            />

            <label htmlFor="dual-description">Mô tả</label>
            <textarea
              id="dual-description"
              rows={3}
              disabled={saving}
              value={form.description}
              onChange={(e) =>
                setForm({ ...form, description: e.target.value })
              }
            />

            <label className="wmd-type-checkbox">
              <input
                type="checkbox"
                checked={form.is_active}
                disabled={saving}
                onChange={(e) =>
                  setForm({ ...form, is_active: e.target.checked })
                }
              />
              Đang sử dụng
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
                  navigate("/dual-use-groups", { replace: true })
                }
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

      {/* =====================================
          9. POPUP XEM CHI TIẾT
      ===================================== */}

      {detail && (
        <div className="modal-overlay">
          <div
            className="entry-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="dual-use-detail-title"
          >
            <h3 id="dual-use-detail-title">Chi tiết nhóm hàng hóa</h3>

            <p>
              <strong>Mã nhóm:</strong> {detail.code}
            </p>

            <p>
              <strong>Tên nhóm:</strong> {detail.name}
            </p>

            <p>
              <strong>Mô tả:</strong> {detail.description || "—"}
            </p>

            <p>
              <strong>Trạng thái:</strong>{" "}
              {detail.is_active ? "Đang sử dụng" : "Ngừng sử dụng"}
            </p>

            <div className="form-actions">
              <button
                type="button"
                className="refresh-btn secondary-btn"
                onClick={() =>
                  navigate("/dual-use-groups", { replace: true })
                }
              >
                Đóng
              </button>
            </div>
          </div>
        </div>
      )}

      {deleteTarget && (
        <div className="modal-overlay">
          <div
            className="entry-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="delete-group-title"
          >
            <h3 id="delete-group-title">Xác nhận xóa nhóm</h3>

            <p>
              Bạn có chắc chắn muốn xóa nhóm{" "}
              <strong>{deleteTarget.name}</strong> không?
            </p>

            <p style={{ color: "#dc2626", fontSize: 13 }}>
              Nhóm sẽ bị xóa vĩnh viễn và không thể khôi phục.
            </p>

            {deleteError && (
              <p className="error-message" role="alert">
                {deleteError}
              </p>
            )}

            <div className="form-actions">
              <button
                type="button"
                className="refresh-btn secondary-btn"
                disabled={deleting}
                onClick={() => setDeleteTarget(null)}
              >
                Hủy
              </button>

              <button
                type="button"
                className="delete-file-btn"
                disabled={deleting}
                onClick={() => void deleteGroup()}
              >
                {deleting ? "Đang xóa..." : "Xóa vĩnh viễn"}
              </button>
            </div>
          </div>
        </div>
      )}
    </section>
  );
}
