import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { apiErrorMessage } from "../../apiError";
import { apiFetch } from "../../apiFetch";
import { isPaginatedResult } from "../../apiPagination";
import PaginationControls from "../../components/common/PaginationControls";

// 1. Kiểu dữ liệu API và form.
type WMDType = {
  id: number;
  group_id: number;
  group_name: string;
  code: string;
  name: string;
  other_names: string | null;
  info: string | null;
  characteristics: string | null;
  is_active: boolean;
};
type WMDGroup = {
  id: number;
  name: string;
  is_active: boolean;
};

function isWMDGroup(value: unknown): value is WMDGroup {
  return (
    typeof value === "object" &&
    value !== null &&
    "id" in value &&
    typeof value.id === "number" &&
    "name" in value &&
    typeof value.name === "string" &&
    "is_active" in value &&
    typeof value.is_active === "boolean"
  );
}

type TypeForm = {
  group_id: number;
  code: string;
  name: string;
  other_names: string;
  info: string;
  characteristics: string;
  is_active: boolean;
};

const emptyForm: TypeForm = {
  group_id: 0,
  code: "",
  name: "",
  other_names: "",
  info: "",
  characteristics: "",
  is_active: true,
};

const textFields = [
  { key: "code", label: "Mã loại *" },
  { key: "name", label: "Tên loại *" },
  { key: "other_names", label: "Tên gọi khác" },
] as const;
const longFields = [
  { key: "info", label: "Thông tin giới thiệu" },
  { key: "characteristics", label: "Đặc điểm" },
] as const;

export default function WMDTypesPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const { id: routeId } = useParams<{ id: string }>();
  // 2. Dữ liệu và trạng thái chung.
  const [items, setItems] = useState<WMDType[]>([]);
  const [groups, setGroups] = useState<WMDGroup[]>([]);
  const [loading, setLoading] = useState(true);
  const [refreshKey, setRefreshKey] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [totalRecords, setTotalRecords] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [filters, setFilters] = useState({
    search: "",
    group: "",
    status: "all",
  });

  const [form, setForm] = useState<TypeForm>(emptyForm);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [deleteTarget, setDeleteTarget] = useState<WMDType | null>(null);
  const [deletingId, setDeletingId] = useState<number | null>(null);
  const [deleteError, setDeleteError] = useState("");

  // 3. GET danh sách loại và nhóm VKHDHL.
  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      setLoading(true);
      setError("");
      try {
        const params = new URLSearchParams({
          search: filters.search.trim(),
          group_id: filters.group,
          status: filters.status,
          page: String(page),
          page_size: String(pageSize),
        });
        const [typesRes, groupsRes] = await Promise.all([
          apiFetch(`/api/wmd-types?${params}`, { signal: controller.signal }),
          apiFetch("/api/wmd-groups?reference=true", { signal: controller.signal }),
        ]);
        if (!typesRes.ok) {
          const message =
            typesRes.headers.get("content-type")?.split(";")[0].trim() ===
            "text/plain"
              ? (await typesRes.text()).trim()
              : "";
          throw new Error(message || "Không thể tải danh sách loại VKHDHL");
        }
        if (!groupsRes.ok) {
          const message =
            groupsRes.headers.get("content-type")?.split(";")[0].trim() ===
            "text/plain"
              ? (await groupsRes.text()).trim()
              : "";
          throw new Error(message || "Không thể tải danh sách nhóm VKHDHL");
        }
        const types: unknown = await typesRes.json();
        const groupList: unknown = await groupsRes.json();
        if (
          !isPaginatedResult(types, (item): item is WMDType =>
            typeof item === "object" && item !== null &&
            "id" in item && typeof item.id === "number" &&
            "group_id" in item && typeof item.group_id === "number" &&
            "group_name" in item && typeof item.group_name === "string" &&
            "code" in item && typeof item.code === "string" &&
            "name" in item && typeof item.name === "string" &&
            "is_active" in item && typeof item.is_active === "boolean"
          ) ||
          !Array.isArray(groupList) ||
          !groupList.every(isWMDGroup)
        ) {
          throw new Error("Dữ liệu API không hợp lệ");
        }
        if (!controller.signal.aborted) {
          setItems(types.data);
          setGroups(groupList);
          setTotalRecords(types.pagination.total_records);
          setTotalPages(types.pagination.total_pages);
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
        }
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }
    void load();
    return () => controller.abort();
  }, [refreshKey, filters.search, filters.group, filters.status, page, pageSize]);

  // 4. Lọc trên dữ liệu đã tải. STT không phải ID database.
  const filtered = items;
  const isCreateRoute = location.pathname === "/wmd-types/new";
  const isEditRoute = location.pathname.endsWith("/edit");
  const isDetailRoute =
    routeId !== undefined && !isEditRoute && !isCreateRoute;
  const parsedRouteId = routeId === undefined ? NaN : Number(routeId);
  const isValidRouteId =
    routeId !== undefined &&
    /^\d+$/.test(routeId) &&
    Number.isSafeInteger(parsedRouteId) &&
    parsedRouteId > 0;
  const routeType = isValidRouteId
    ? items.find((item) => item.id === parsedRouteId)
    : undefined;
  const editor: number | "create" | null = isCreateRoute
    ? "create"
    : isEditRoute && routeType
      ? routeType.id
      : null;
  const currentType =
    editor !== "create" && editor !== null ? routeType : undefined;
  const viewingItem = isDetailRoute ? routeType ?? null : null;
  const routeMessage =
    routeId === undefined
      ? ""
      : !isValidRouteId
        ? "ID loại VKHDHL không hợp lệ. ID phải là số nguyên dương."
        : !loading && !error && !routeType
          ? "Không tìm thấy loại VKHDHL với ID này."
          : "";
  const formGroups = [
    ...groups.filter(
      (group) =>
        group.is_active ||
        (editor !== "create" && editor !== null && group.id === form.group_id),
    ),
    ...(currentType && !groups.some((group) => group.id === currentType.group_id)
      ? [
          {
            id: currentType.group_id,
            name: currentType.group_name,
            is_active: false,
          },
        ]
      : []),
  ];

  useEffect(() => {
    if (isCreateRoute) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- The URL selects the active form.
      setForm({ ...emptyForm });
      setFormError("");
      setNotice("");
    } else if (isEditRoute && routeType) {
      setForm({
        group_id: routeType.group_id,
        code: routeType.code,
        name: routeType.name,
        other_names: routeType.other_names ?? "",
        info: routeType.info ?? "",
        characteristics: routeType.characteristics ?? "",
        is_active: routeType.is_active,
      });
      setFormError("");
      setNotice("");
    }
  }, [isCreateRoute, isEditRoute, location.pathname, routeType]);

  function openCreate() {
    navigate("/wmd-types/new");
  }

  function openEdit(item: WMDType) {
    navigate(`/wmd-types/${item.id}/edit`);
  }

  async function deleteType() {
    if (!deleteTarget || deletingId !== null) return;

    setDeletingId(deleteTarget.id);
    setDeleteError("");

    try {
      const response = await apiFetch(`/api/wmd-types/${deleteTarget.id}`, {
        method: "DELETE",
      });
      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(response, "Không thể xóa loại VKHDHL"),
        );
      }

      setDeleteTarget(null);
      setNotice("Xóa loại VKHDHL thành công.");
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setDeleteError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setDeletingId(null);
    }
  }

  // 5. Chung một form cho POST (thêm) và PUT (sửa).
  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (editor === null || saving) return;
    setFormError("");

    const payload: TypeForm = {
      ...form,
      code: form.code.trim().toUpperCase(),
      name: form.name.trim(),
      other_names: form.other_names.trim(),
      info: form.info.trim(),
      characteristics: form.characteristics.trim(),
    };
    const editing = editor !== "create";
    setSaving(true);
    try {
      const response = await apiFetch(
        editing ? "/api/wmd-types/" + editor : "/api/wmd-types",
        {
          method: editing ? "PUT" : "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        },
      );
      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(response, "Không thể lưu loại VKHDHL"),
        );
      }
      navigate("/wmd-types", { replace: true });
      setNotice(editing ? "Cập nhật thành công." : "Thêm loại thành công.");
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }

  // 6. Giao diện: danh sách, bộ lọc và hai popup.
  return (
    <section className="content-card">
      <div className="types-header">
        <div>
          <h2>Danh sách loại VKHDHL</h2>
          <p>Quản lý các loại vũ khí hủy diệt hàng loạt.</p>
        </div>
        <div className="types-actions">
          <button
            className="refresh-btn secondary-btn"
            type="button"
            disabled={loading || saving}
            onClick={() => setRefreshKey((key) => key + 1)}
          >
            Làm mới
          </button>
          <button
            className="refresh-btn"
            type="button"
            disabled={loading || saving || !groups.some((group) => group.is_active)}
            onClick={openCreate}
          >
            + Thêm loại VKHDHL
          </button>
        </div>
      </div>

      <div className="list-filters">
        <label className="filter-field">
          Tìm kiếm
          <input
            type="search"
            value={filters.search}
            placeholder="Mã, tên loại hoặc nhóm..."
            onChange={(e) => {
              setFilters({ ...filters, search: e.target.value });
              setPage(1);
            }}
          />
        </label>
        <label className="filter-field">
          Nhóm phân loại
          <select
            value={filters.group}
            onChange={(e) => {
              setFilters({ ...filters, group: e.target.value });
              setPage(1);
            }}
          >
            <option value="">Tất cả nhóm</option>
            {groups.map((group) => (
              <option key={group.id} value={group.id}>
                {group.name}
              </option>
            ))}
          </select>
        </label>
        <label className="filter-field">
          Trạng thái
          <select
            value={filters.status}
            onChange={(e) => {
              setFilters({ ...filters, status: e.target.value });
              setPage(1);
            }}
          >
            <option value="all">Tất cả</option>
            <option value="active">Đang sử dụng</option>
            <option value="inactive">Ngừng sử dụng</option>
          </select>
        </label>
      </div>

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
            onClick={() => navigate("/wmd-types", { replace: true })}
          >
            Quay về danh sách
          </button>
        </div>
      )}
      {loading ? (
        <p>Đang tải dữ liệu...</p>
      ) : (
        !error && (
          <>
            <p className="record-count">
              Hiển thị <strong>{filtered.length}</strong> / {totalRecords} loại
            </p>
            <div className="table-scroll responsive-cards">
              <table className="document-types-table">
                <thead>
                  <tr>
                    <th>STT</th>
                    <th>Mã loại</th>
                    <th>Tên loại</th>
                    <th>Nhóm</th>
                    <th>Tên khác</th>
                    <th>Trạng thái</th>
                    <th>Thao tác</th>
                  </tr>
                </thead>
                <tbody>
                  {filtered.map((item, index) => (
                    <tr key={item.id}>
                      <td data-label="STT">{(page - 1) * pageSize + index + 1}</td>
                      <td data-label="Mã loại">{item.code}</td>
                      <td data-label="Tên loại">{item.name}</td>
                      <td data-label="Nhóm">{item.group_name}</td>
                      <td data-label="Tên khác">{item.other_names || "—"}</td>
                      <td data-label="Trạng thái">
                        {item.is_active ? "Đang sử dụng" : "Ngừng sử dụng"}
                      </td>
                      <td data-label="Thao tác">
                        <div className="file-actions">
                          <button
                            className="table-action"
                            type="button"
                            onClick={() => navigate(`/wmd-types/${item.id}`)}
                          >
                            Chi tiết
                          </button>
                          <button
                            className="table-action"
                            type="button"
                            disabled={saving || deletingId !== null}
                            onClick={() => openEdit(item)}
                          >
                            Sửa
                          </button>
                          <button
                            className="delete-file-btn"
                            type="button"
                            disabled={saving || deletingId !== null}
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
            {filtered.length === 0 && (
              <p className="empty-message">Không có dữ liệu phù hợp.</p>
            )}
            {!groups.some((group) => group.is_active) && (
              <p className="empty-message">
                Hãy tạo hoặc kích hoạt nhóm VKHDHL trước khi thêm loại.
              </p>
            )}
          </>
        )
      )}

      {editor !== null && (
        <div className="modal-overlay">
          <form
            className="entry-form wmd-type-form"
            onSubmit={(e) => void save(e)}
          >
            <h3>
              {editor === "create" ? "Thêm loại VKHDHL" : "Sửa loại VKHDHL"}
            </h3>
            <label htmlFor="wmd-group">Nhóm phân loại *</label>
            <select
              id="wmd-group"
              disabled={saving}
              value={form.group_id || ""}
              onChange={(e) =>
                setForm({ ...form, group_id: Number(e.target.value) })
              }
            >
              <option value="">-- Chọn nhóm --</option>
              {formGroups.map((group) => (
                <option
                  key={group.id}
                  value={group.id}
                  disabled={!group.is_active}
                >
                  {group.name}
                  {!group.is_active
                    ? groups.some((item) => item.id === group.id)
                      ? " (nhóm hiện tại - ngừng sử dụng)"
                      : " (nhóm hiện tại - không còn trong danh mục)"
                    : ""}
                </option>
              ))}
            </select>

            {textFields.map((field) => (
              <div key={field.key}>
                <label htmlFor={"wmd-" + field.key}>{field.label}</label>
                <input
                  id={"wmd-" + field.key}
                  style={{ marginTop: 8 }}
                  value={form[field.key]}
                  disabled={saving}
                  onChange={(e) =>
                    setForm({ ...form, [field.key]: e.target.value })
                  }
                />
              </div>
            ))}
            {longFields.map((field) => (
              <div key={field.key}>
                <label htmlFor={"wmd-" + field.key}>{field.label}</label>
                <textarea
                  id={"wmd-" + field.key}
                  style={{ marginTop: 8 }}
                  value={form[field.key]}
                  rows={3}
                  disabled={saving}
                  onChange={(e) =>
                    setForm({ ...form, [field.key]: e.target.value })
                  }
                />
              </div>
            ))}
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
                className="refresh-btn secondary-btn"
                type="button"
                disabled={saving}
                onClick={() => navigate("/wmd-types", { replace: true })}
              >
                Hủy
              </button>
              <button className="refresh-btn" type="submit" disabled={saving}>
                {saving
                  ? "Đang lưu..."
                  : editor === "create"
                    ? "Thêm loại"
                    : "Lưu thay đổi"}
              </button>
            </div>
          </form>
        </div>
      )}

      {viewingItem && (
        <div className="modal-overlay">
          <div
            className="entry-form wmd-type-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="wmd-detail-title"
          >
            <h3 id="wmd-detail-title">Chi tiết loại VKHDHL</h3>
            <p>
              <strong>Mã:</strong> {viewingItem.code}
            </p>
            <p>
              <strong>Tên:</strong> {viewingItem.name}
            </p>
            <p>
              <strong>Nhóm:</strong> {viewingItem.group_name}
            </p>
            <p>
              <strong>Tên khác:</strong> {viewingItem.other_names || "—"}
            </p>
            <p>
              <strong>Thông tin:</strong> {viewingItem.info || "—"}
            </p>
            <p>
              <strong>Đặc điểm:</strong> {viewingItem.characteristics || "—"}
            </p>
            <p>
              <strong>Trạng thái:</strong>{" "}
              {viewingItem.is_active ? "Đang sử dụng" : "Ngừng sử dụng"}
            </p>
            <div className="form-actions">
              <button
                type="button"
                className="refresh-btn secondary-btn"
                onClick={() => navigate("/wmd-types", { replace: true })}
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
            className="entry-form wmd-type-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="delete-wmd-type-title"
          >
            <h3 id="delete-wmd-type-title">Xác nhận xóa loại VKHDHL</h3>
            <p>
              Bạn có chắc chắn muốn xóa loại{" "}
              <strong>{deleteTarget.name}</strong> ({deleteTarget.code}) không?
            </p>
            <p style={{ color: "#dc2626", fontSize: 13 }}>
              Loại VKHDHL sẽ bị xóa vĩnh viễn và không thể khôi phục.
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
                disabled={deletingId !== null}
                onClick={() => setDeleteTarget(null)}
              >
                Hủy
              </button>
              <button
                type="button"
                className="delete-file-btn"
                disabled={deletingId !== null}
                onClick={() => void deleteType()}
              >
                {deletingId !== null ? "Đang xóa..." : "Xóa vĩnh viễn"}
              </button>
            </div>
          </div>
        </div>
      )}
    </section>
  );
}
