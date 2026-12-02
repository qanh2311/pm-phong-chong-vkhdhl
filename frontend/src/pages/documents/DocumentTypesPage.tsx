import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { apiFetch } from "../../apiFetch";
import { isPaginatedResult } from "../../apiPagination";
import PaginationControls from "../../components/common/PaginationControls";

type DocumentType = {
  id: number;
  name: string;
  description: string | null;
};

export default function DocumentTypesPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const { id: routeId } = useParams<{ id: string }>();
  const [items, setItems] = useState<DocumentType[]>([]);
  const [loading, setLoading] = useState(true);
  const [refreshKey, setRefreshKey] = useState(0);
  const [searchQuery, setSearchQuery] = useState("");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [totalRecords, setTotalRecords] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [deletingId, setDeletingId] = useState<number | null>(null);
  const isCreateRoute = location.pathname === "/document-types/new";
  const isEditRoute = location.pathname.endsWith("/edit");
  const parsedRouteId = routeId === undefined ? NaN : Number(routeId);
  const isValidRouteId =
    routeId !== undefined &&
    /^\d+$/.test(routeId) &&
    Number.isSafeInteger(parsedRouteId) &&
    parsedRouteId > 0;
  const editingItem = isValidRouteId
    ? items.find((item) => item.id === parsedRouteId)
    : undefined;
  const editingId = editingItem?.id ?? null;
  const formOpen =
    isCreateRoute || (isEditRoute && editingItem !== undefined);
  const routeMessage =
    routeId === undefined || !isEditRoute
      ? ""
      : !isValidRouteId
        ? "ID loại tài liệu không hợp lệ. ID phải là số nguyên dương."
        : !loading && !error && !editingItem
          ? "Không tìm thấy loại tài liệu với ID này."
          : "";

  useEffect(() => {
    const controller = new AbortController();

    async function load() {
      setLoading(true);
      setError("");
      try {
        const params = new URLSearchParams();
        const query = searchQuery.trim();
        if (query) params.set("q", query);
        params.set("page", String(page));
        params.set("page_size", String(pageSize));
        const queryString = params.toString();
        const response = await apiFetch(
          `/api/document-types${queryString ? `?${queryString}` : ""}`,
          {
            signal: controller.signal,
          },
        );
        if (!response.ok) {
          const message =
            response.headers.get("content-type")?.split(";")[0].trim() ===
            "text/plain"
              ? (await response.text()).trim()
              : "";
          throw new Error(message || "Không thể tải loại tài liệu");
        }
        const data: unknown = await response.json();
        if (!isPaginatedResult(data, (item): item is DocumentType =>
          typeof item === "object" && item !== null &&
          "id" in item && typeof item.id === "number" &&
          "name" in item && typeof item.name === "string" &&
          "description" in item && (typeof item.description === "string" || item.description === null)
        )) throw new Error("Dữ liệu API không hợp lệ");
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
    const timer = window.setTimeout(() => void load(), 300);
    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [refreshKey, searchQuery, page, pageSize]);

  useEffect(() => {
    if (isCreateRoute) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- The URL selects the active form.
      setName("");
      setDescription("");
      setFormError("");
      setNotice("");
    } else if (editingItem) {
      setName(editingItem.name);
      setDescription(editingItem.description ?? "");
      setFormError("");
      setNotice("");
    }
  }, [isCreateRoute, location.pathname, editingItem]);

  function openCreate() {
    navigate("/document-types/new");
  }

  function openEdit(item: DocumentType) {
    navigate(`/document-types/${item.id}/edit`);
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving) return;
    setFormError("");
    setNotice("");
    const cleanName = name.trim();
    setSaving(true);
    try {
      const editing = editingId !== null;
      const url = editing
        ? `/api/document-types/${editingId}`
        : "/api/document-types";
      const response = await apiFetch(url, {
        method: editing ? "PUT" : "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          name: cleanName,
          description: description.trim(),
        }),
      });
      if (!response.ok) {
        const detail =
          response.headers.get("content-type")?.split(";")[0].trim() ===
          "text/plain"
            ? (await response.text()).trim()
            : "";
        throw new Error(detail || "Không thể lưu loại tài liệu");
      }
      navigate("/document-types", { replace: true });
      setNotice(
        editing
          ? "Cập nhật loại tài liệu thành công."
          : "Thêm loại tài liệu thành công.",
      );
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }

async function deleteType(item: DocumentType) {
  // 1. Người dùng phải xác nhận.
  if (!window.confirm(`Xóa loại tài liệu "${item.name}"?`)) {
    return;
  }

  setDeletingId(item.id);
  setError("");
  setNotice("");

  try {
    // 2. Gửi DELETE lên Go Backend.
    const response = await apiFetch(`/api/document-types/${item.id}`, {
      method: "DELETE",
    });

    // 3. Hiển thị lỗi nếu đang được sử dụng.
    if (!response.ok) {
      const message =
        response.headers.get("content-type")?.split(";")[0].trim() ===
        "text/plain"
          ? (await response.text()).trim()
          : "";
      throw new Error(message || "Xóa thất bại");
    }

    // 4. Tải lại danh sách.
    setNotice("Xóa loại tài liệu thành công.");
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
          <h2>Danh sách loại tài liệu</h2>
          <p>Quản lý danh mục loại tài liệu kỹ thuật trong hệ thống VKHDHL.</p>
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
            + Thêm loại tài liệu
          </button>
        </div>
      </div>

      {formOpen && (
        <div className="modal-overlay">
          <form className="entry-form" onSubmit={(event) => void save(event)}>
            <h3>
              {editingId !== null ? "Sửa loại tài liệu" : "Thêm loại tài liệu"}
            </h3>

            <label htmlFor="type-name">Tên loại tài liệu</label>
            <input
              id="type-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              disabled={saving}
            />

            <label htmlFor="type-description">Mô tả</label>
            <textarea
              id="type-description"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              rows={3}
              disabled={saving}
            />

            {formError && <p className="error-message">{formError}</p>}

            <div className="form-actions">
              <button type="submit" className="refresh-btn" disabled={saving}>
                {saving ? "Đang lưu..." : editingId !== null ? "Sửa" : "Thêm"}
              </button>

              <button
                type="button"
                className="refresh-btn secondary-btn"
                disabled={saving}
                onClick={() =>
                  navigate("/document-types", { replace: true })
                }
              >
                Hủy
              </button>
            </div>
          </form>
        </div>
      )}
      {routeMessage && (
        <div>
          <p className="error-message" role="alert">
            {routeMessage}
          </p>
          <button
            type="button"
            className="refresh-btn secondary-btn"
            onClick={() => navigate("/document-types", { replace: true })}
          >
            Quay về danh sách
          </button>
        </div>
      )}

      {notice && (
        <p className="success-message" role="status">
          {notice}
        </p>
      )}
      <div className="list-filters">
        <label className="filter-field" htmlFor="document-type-search">
          <span>Tìm loại tài liệu</span>
          <input
            id="document-type-search"
            type="search"
            value={searchQuery}
            onChange={(event) => {
              setSearchQuery(event.target.value);
              setPage(1);
            }}
            placeholder="Nhập tên hoặc mô tả..."
          />
        </label>
        <button
          type="button"
          className="refresh-btn secondary-btn"
          disabled={!searchQuery}
          onClick={() => {
            setSearchQuery("");
            setPage(1);
          }}
        >
          Xóa tìm kiếm
        </button>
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
            Số loại tài liệu tìm thấy: <strong>{totalRecords}</strong>
          </p>
          <div className="table-scroll">
            <table className="document-types-table">
              <thead>
                <tr>
                  <th>STT</th>
                  <th>Tên loại tài liệu</th>
                  <th>Mô tả</th>
                  <th>Thao tác</th>
                </tr>
              </thead>
              <tbody>
                {[...items]
                  .sort((a, b) => b.id - a.id)
                  .map((item, index) => (
                    <tr key={item.id}>
                      <td>{(page - 1) * pageSize + index + 1}</td>
                      <td>{item.name}</td>
                      <td>{item.description || "—"}</td>
                      <td>
                        <div className="file-actions">
                          {/* Nút Sửa */}
                          <button
                            type="button"
                            className="table-action"
                            onClick={() => openEdit(item)}
                            disabled={saving}
                          >
                            Sửa
                          </button>

                          {/* Nút Xóa */}
                          <button
                            type="button"
                            className="delete-file-btn"
                            disabled={deletingId !== null || saving}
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
          {items.length === 0 && (
            <p className="empty-message">
              {searchQuery.trim()
                ? "Không tìm thấy loại tài liệu phù hợp."
                : "Chưa có loại tài liệu nào."}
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
      )}
    </section>
  );
}
