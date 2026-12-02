import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { apiErrorMessage } from "../../apiError";
import { apiFetch } from "../../apiFetch";
import {
  isPaginatedResult,
  type PaginatedResult,
} from "../../apiPagination";
import PaginationControls from "../../components/common/PaginationControls";

// ========================================
// 1. TYPES
// ========================================

type DualUseGood = {
  id: number;
  group_id: number;
  group_name: string;
  code: string;
  name: string;
  other_names: string | null;
  hs_code: string | null;
  description: string | null;
  specifications: string | null;
  is_active: boolean;
  wmd_type_ids: number[];
};

type DualUseGoodStatusCounts = {
  total: number;
  active: number;
  inactive: number;
};

type DualUseGoodsPage = PaginatedResult<DualUseGood> & {
  status_counts: DualUseGoodStatusCounts;
};

function isDualUseGood(value: unknown): value is DualUseGood {
  return (
    typeof value === "object" &&
    value !== null &&
    "id" in value &&
    typeof value.id === "number" &&
    "group_id" in value &&
    typeof value.group_id === "number" &&
    "code" in value &&
    typeof value.code === "string" &&
    "name" in value &&
    typeof value.name === "string" &&
    "is_active" in value &&
    typeof value.is_active === "boolean" &&
    "wmd_type_ids" in value &&
    Array.isArray(value.wmd_type_ids)
  );
}

function isDualUseGoodsPage(value: unknown): value is DualUseGoodsPage {
  if (!isPaginatedResult(value, isDualUseGood)) return false;
  if (!("status_counts" in value) || typeof value.status_counts !== "object" || value.status_counts === null) {
    return false;
  }
  const counts = value.status_counts;
  return (
    "total" in counts &&
    Number.isInteger(counts.total) &&
    "active" in counts &&
    Number.isInteger(counts.active) &&
    "inactive" in counts &&
    Number.isInteger(counts.inactive)
  );
}

type WMDType = {
  id: number;
  group_id: number;
  group_name: string;
  code: string;
  name: string;
  is_active: boolean;
};

function isWMDType(value: unknown): value is WMDType {
  return (
    typeof value === "object" &&
    value !== null &&
    "id" in value &&
    typeof value.id === "number" &&
    "group_id" in value &&
    typeof value.group_id === "number" &&
    "group_name" in value &&
    typeof value.group_name === "string" &&
    "code" in value &&
    typeof value.code === "string" &&
    "name" in value &&
    typeof value.name === "string" &&
    "is_active" in value &&
    typeof value.is_active === "boolean"
  );
}

type DualUseGroup = {
  id: number;
  code: string;
  name: string;
  is_active: boolean;
};

function isDualUseGroup(value: unknown): value is DualUseGroup {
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

type GoodForm = {
  group_id: string;
  code: string;
  name: string;
  other_names: string;
  hs_code: string;
  description: string;
  specifications: string;
  is_active: boolean;
};

type FormMode = "create" | "edit";

const emptyForm: GoodForm = {
  group_id: "",
  code: "",
  name: "",
  other_names: "",
  hs_code: "",
  description: "",
  specifications: "",
  is_active: true,
};

// ========================================
// 2. COMPONENT
// ========================================

export default function DualUseGoodsPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const { id: routeId } = useParams<{ id: string }>();
  // Danh sách hàng hóa
  const [goods, setGoods] = useState<DualUseGood[]>([]);
  const [groups, setGroups] = useState<DualUseGroup[]>([]);
  const [wmdTypes, setWMDTypes] = useState<WMDType[]>([]);
  const [wmdTypesLoading, setWMDTypesLoading] = useState(true);
  const [wmdTypesError, setWMDTypesError] = useState("");

  // Loading và lỗi
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [groupError, setGroupError] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [totalRecords, setTotalRecords] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [statusCounts, setStatusCounts] = useState<DualUseGoodStatusCounts>({
    total: 0,
    active: 0,
    inactive: 0,
  });

  // Tìm kiếm và bộ lọc
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState("all");
  const [groupId, setGroupId] = useState("all");

  // Popup chi tiết
  // Popup thêm / sửa
  const [form, setForm] = useState<GoodForm>({ ...emptyForm });
  const [formError, setFormError] = useState("");
  const [saving, setSaving] = useState(false);
  const [selectedWMDTypeIDs, setSelectedWMDTypeIDs] = useState<number[]>([]);
  const [wmdTypeGroupFilter, setWMDTypeGroupFilter] = useState("all");

  // Popup xóa
  const [deleteTarget, setDeleteTarget] = useState<DualUseGood | null>(null);
  const [deleteError, setDeleteError] = useState("");
  const [deleting, setDeleting] = useState(false);

  const isCreateRoute = location.pathname === "/dual-use-goods/new";
  const isEditRoute = location.pathname.endsWith("/edit");
  const isDetailRoute =
    routeId !== undefined && !isEditRoute && !isCreateRoute;
  const parsedRouteId = routeId === undefined ? NaN : Number(routeId);
  const isValidRouteId =
    routeId !== undefined &&
    /^\d+$/.test(routeId) &&
    Number.isSafeInteger(parsedRouteId) &&
    parsedRouteId > 0;
  const routeGood = isValidRouteId
    ? goods.find((item) => item.id === parsedRouteId)
    : undefined;
  const formMode: FormMode | null = isCreateRoute
    ? "create"
    : isEditRoute && routeGood
      ? "edit"
      : null;
  const editingId = formMode === "edit" ? routeGood?.id ?? null : null;
  const detail = isDetailRoute ? routeGood ?? null : null;
  const routeMessage =
    routeId === undefined
      ? ""
      : !isValidRouteId
        ? "ID hàng hóa không hợp lệ. ID phải là số nguyên dương."
        : !loading && !error && !routeGood
          ? "Không tìm thấy hàng hóa với ID này."
          : "";

  // ========================================
  // 3. GET - DANH SÁCH HÀNG HÓA
  // ========================================

  useEffect(() => {
    const controller = new AbortController();

    async function loadGoods() {
      setLoading(true);
      setError("");

      try {
        const params = new URLSearchParams({
          search: search.trim(),
          group_id: groupId === "all" ? "" : groupId,
          status,
          page: String(page),
          page_size: String(pageSize),
        });
        const response = await apiFetch(`/api/dual-use-goods?${params}`, {
          signal: controller.signal,
        });

        if (!response.ok) {
          throw new Error("Không thể tải danh sách hàng hóa");
        }

        const data: unknown = await response.json();

        if (!isDualUseGoodsPage(data)) {
          throw new Error("Dữ liệu danh sách hàng hóa không hợp lệ");
        }

        if (!controller.signal.aborted) {
          setGoods(data.data);
          setTotalRecords(data.pagination.total_records);
          setTotalPages(data.pagination.total_pages);
          setStatusCounts(data.status_counts);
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

    void loadGoods();

    return () => controller.abort();
  }, [refreshKey, search, groupId, status, page, pageSize]);

  useEffect(() => {
    if (isCreateRoute) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- The URL selects the active form.
      setForm({ ...emptyForm });
      setSelectedWMDTypeIDs([]);
      setWMDTypeGroupFilter("all");
      setFormError("");
    } else if (isEditRoute && routeGood) {
      setForm({
        group_id: String(routeGood.group_id),
        code: routeGood.code,
        name: routeGood.name,
        other_names: routeGood.other_names ?? "",
        hs_code: routeGood.hs_code ?? "",
        description: routeGood.description ?? "",
        specifications: routeGood.specifications ?? "",
        is_active: routeGood.is_active,
      });
      setSelectedWMDTypeIDs(
        Array.from(new Set(routeGood.wmd_type_ids ?? [])),
      );
      setWMDTypeGroupFilter("all");
      setFormError("");
    }
  }, [isCreateRoute, isEditRoute, location.pathname, routeGood]);

  // ========================================
  // 4. GET - DANH SÁCH LOẠI VKHDHL
  // ========================================

  useEffect(() => {
    const controller = new AbortController();

    async function loadWMDTypes() {
      setWMDTypesLoading(true);
      setWMDTypesError("");

      try {
        const response = await apiFetch("/api/wmd-types?reference=true", {
          signal: controller.signal,
        });

        if (!response.ok) {
          throw new Error(
            await apiErrorMessage(response, "Không thể tải danh sách loại VKHDHL"),
          );
        }

        const data: unknown = await response.json();
        if (!Array.isArray(data) || !data.every(isWMDType)) {
          throw new Error("Dữ liệu loại VKHDHL không hợp lệ");
        }

        if (!controller.signal.aborted) {
          setWMDTypes(data);
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setWMDTypes([]);
          setWMDTypesError(
            err instanceof Error ? err.message : "Có lỗi xảy ra",
          );
        }
      } finally {
        if (!controller.signal.aborted) {
          setWMDTypesLoading(false);
        }
      }
    }

    void loadWMDTypes();
    return () => controller.abort();
  }, [refreshKey]);

  // ========================================
  // 4. GET - DANH SÁCH NHÓM HÀNG HÓA
  // ========================================

  useEffect(() => {
    const controller = new AbortController();

    async function loadGroups() {
      setGroupError("");

      try {
        const response = await apiFetch("/api/dual-use-groups?reference=true", {
          signal: controller.signal,
        });

        if (!response.ok) {
          throw new Error("Không thể tải danh sách nhóm hàng hóa");
        }

        const data: unknown = await response.json();

        if (!Array.isArray(data) || !data.every(isDualUseGroup)) {
          throw new Error("Dữ liệu nhóm hàng hóa không hợp lệ");
        }

        if (!controller.signal.aborted) {
          setGroups(data);
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setGroups([]);
          setGroupError(err instanceof Error ? err.message : "Có lỗi xảy ra");
        }
      }
    }

    void loadGroups();

    return () => controller.abort();
  }, [refreshKey]);

  // ========================================
  // 5. THỐNG KÊ
  // ========================================

  const total = totalRecords;
  const overallTotal = statusCounts.total;
  const active = statusCounts.active;
  const inactive = statusCounts.inactive;

  // ========================================
  // 6. TÌM KIẾM VÀ LỌC
  // ========================================

  const filtered = goods;
  const currentGood = formMode === "edit" ? routeGood : undefined;
  const formGroups = [
    ...groups.filter(
      (group) =>
        group.is_active ||
        (formMode === "edit" && group.id === Number(form.group_id)),
    ),
    ...(currentGood && !groups.some((group) => group.id === currentGood.group_id)
      ? [
          {
            id: currentGood.group_id,
            code: "",
            name: currentGood.group_name,
            is_active: false,
          },
        ]
      : []),
  ];
  const currentWMDTypeIDs = new Set(currentGood?.wmd_type_ids ?? []);
  const selectedWMDTypeIDSet = new Set(selectedWMDTypeIDs);
  const wmdTypeGroups = Array.from(
    new Map(
      wmdTypes.map((type) => [
        type.group_id,
        { id: type.group_id, name: type.group_name },
      ]),
    ).values(),
  ).sort((a, b) => a.name.localeCompare(b.name, "vi"));
  const availableWMDTypes = wmdTypes.filter(
    (type) =>
      type.is_active ||
      (formMode === "edit" && currentWMDTypeIDs.has(type.id)),
  );
  const visibleWMDTypes = availableWMDTypes.filter(
    (type) =>
      wmdTypeGroupFilter === "all" ||
      type.group_id === Number(wmdTypeGroupFilter),
  );
  const missingHistoricalWMDTypeIDs =
    formMode === "edit"
      ? (currentGood?.wmd_type_ids ?? []).filter(
          (id) => !wmdTypes.some((type) => type.id === id),
        )
      : [];
  const selectedMissingHistoricalWMDTypeIDs =
    missingHistoricalWMDTypeIDs.filter((id) =>
      selectedWMDTypeIDSet.has(id),
    );

  // ========================================
  // 7. MỞ FORM THÊM
  // ========================================

  function openCreate() {
    navigate("/dual-use-goods/new");
  }

  // ========================================
  // 8. MỞ FORM SỬA
  // ========================================

  function openEdit(item: DualUseGood) {
    navigate(`/dual-use-goods/${item.id}/edit`);
  }

  // ========================================
  // 9. ĐÓNG FORM
  // ========================================

  function closeForm() {
    if (saving) return;

    navigate("/dual-use-goods", { replace: true });
    setFormError("");
    setSelectedWMDTypeIDs([]);
    setWMDTypeGroupFilter("all");
  }

  // ========================================
  // 10. POST / PUT - LƯU HÀNG HÓA
  // ========================================

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (saving || !formMode) return;

    setFormError("");

    const selectedGroupId = Number(form.group_id);
    const code = form.code.trim().toUpperCase();
    const name = form.name.trim();

    // Validation
    if (!Number.isInteger(selectedGroupId) || selectedGroupId <= 0) {
      setFormError("Vui lòng chọn nhóm hàng hóa");
      return;
    }

    if (!code || code.length > 50) {
      setFormError("Mã hàng hóa phải có từ 1 đến 50 ký tự");
      return;
    }

    if (!name || name.length > 255) {
      setFormError("Tên hàng hóa phải có từ 1 đến 255 ký tự");
      return;
    }

    const payload = {
      group_id: selectedGroupId,
      code,
      name,
      other_names: form.other_names.trim(),
      hs_code: form.hs_code.trim(),
      description: form.description.trim(),
      specifications: form.specifications.trim(),
      is_active: form.is_active,
      wmd_type_ids: selectedWMDTypeIDs,
    };

    const isEditing = formMode === "edit";

    if (isEditing && editingId === null) {
      setFormError("Không xác định được hàng hóa cần sửa");
      return;
    }

    const url = isEditing
      ? `/api/dual-use-goods/${editingId}`
      : "/api/dual-use-goods";

    const method = isEditing ? "PUT" : "POST";

    setSaving(true);

    try {
      const response = await apiFetch(url, {
        method,
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify(payload),
      });

      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(
            response,
            isEditing
              ? "Không thể cập nhật hàng hóa"
              : "Không thể thêm hàng hóa",
          ),
        );
      }

      // Đóng popup
      navigate("/dual-use-goods", { replace: true });

      // Tải lại danh sách
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }

  // ========================================
  // 11. MỞ XÁC NHẬN XÓA
  // ========================================

  function openDelete(item: DualUseGood) {
    if (detail) navigate("/dual-use-goods", { replace: true });
    setDeleteTarget(item);
    setDeleteError("");
  }

  // ========================================
  // 12. DELETE - XÓA HÀNG HÓA
  // ========================================

  async function handleDelete() {
    if (!deleteTarget || deleting) return;

    setDeleting(true);
    setDeleteError("");

    try {
      const response = await apiFetch(`/api/dual-use-goods/${deleteTarget.id}`, {
        method: "DELETE",
      });

      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(response, "Không thể xóa hàng hóa"),
        );
      }

      // Đóng popup
      setDeleteTarget(null);

      // Cập nhật danh sách
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setDeleteError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setDeleting(false);
    }
  }

  // ========================================
  // 13. GIAO DIỆN
  // ========================================

  return (
    <section className="content-card">
      {/* HEADER */}
      <div className="types-header">
        <div>
          <h2>Quản lý hàng hóa lưỡng dụng</h2>
          <p>Tra cứu và quản lý danh mục hàng hóa lưỡng dụng.</p>
        </div>

        <div
          style={{
            display: "flex",
            gap: 8,
            flexWrap: "wrap",
          }}
        >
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
            disabled={!groups.some((group) => group.is_active)}
            onClick={openCreate}
          >
            + Thêm hàng hóa
          </button>
        </div>
      </div>

      {/* THỐNG KÊ */}
      <div className="goods-stats">
        <div className="goods-stat-card">
          <span>Tổng hàng hóa</span>
          <strong>{overallTotal}</strong>
        </div>

        <div className="goods-stat-card">
          <span>Đang sử dụng</span>
          <strong>{active}</strong>
        </div>

        <div className="goods-stat-card">
          <span>Ngừng sử dụng</span>
          <strong>{inactive}</strong>
        </div>
      </div>

      {/* BỘ LỌC */}
      <div className="list-filters">
        <label className="filter-field">
          Tìm kiếm
          <input
            type="search"
            placeholder="Mã, tên hàng hóa, mã HS..."
            value={search}
            onChange={(e) => {
              setSearch(e.target.value);
              setPage(1);
            }}
          />
        </label>

        <label className="filter-field">
          Nhóm hàng hóa
          <select value={groupId} onChange={(e) => {
            setGroupId(e.target.value);
            setPage(1);
          }}>
            <option value="all">Tất cả nhóm</option>

            {groups.map((group) => (
              <option key={group.id} value={group.id}>
                {group.name}
                {!group.is_active ? " (ngừng sử dụng)" : ""}
              </option>
            ))}
          </select>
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

      {/* THÔNG BÁO LỖI */}
      {error && (
        <p className="error-message" role="alert">
          {error}
        </p>
      )}

      {groupError && (
        <p className="error-message" role="alert">
          {groupError}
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
            onClick={() => navigate("/dual-use-goods", { replace: true })}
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
              Hiển thị <strong>{filtered.length}</strong> / {total} hàng hóa
            </p>

            <div className="table-scroll responsive-cards">
              <table className="document-types-table">
                <thead>
                  <tr>
                    <th>STT</th>
                    <th>Mã hàng hóa</th>
                    <th>Tên hàng hóa</th>
                    <th>Nhóm</th>
                    <th>Loại VKHDHL liên quan</th>
                    <th>Mã HS</th>
                    <th>Trạng thái</th>
                    <th>Thao tác</th>
                  </tr>
                </thead>

                <tbody>
                  {filtered.map((item, index) => (
                    <tr key={item.id}>
                      <td data-label="STT">{(page - 1) * pageSize + index + 1}</td>
                      <td data-label="Mã hàng hóa">{item.code}</td>
                      <td data-label="Tên hàng hóa">{item.name}</td>

                      <td data-label="Nhóm">
                        {groups.find((group) => group.id === item.group_id)
                          ?.name ??
                          item.group_name ??
                          "—"}
                      </td>

                      <td data-label="Loại VKHDHL liên quan">
                        {item.wmd_type_ids?.length ?? 0}
                      </td>

                      <td data-label="Mã HS">{item.hs_code || "—"}</td>

                      <td data-label="Trạng thái">
                        {item.is_active ? "Đang sử dụng" : "Ngừng sử dụng"}
                      </td>

                      <td data-label="Thao tác">
                        <div
                          style={{
                            display: "flex",
                            gap: 6,
                            flexWrap: "wrap",
                          }}
                        >
                          <button
                            type="button"
                            className="table-action"
                            onClick={() => navigate(`/dual-use-goods/${item.id}`)}
                          >
                            Chi tiết
                          </button>

                          <button
                            type="button"
                            className="table-action"
                            onClick={() => openEdit(item)}
                          >
                            Sửa
                          </button>

                          <button
                            type="button"
                            className="delete-file-btn"
                            onClick={() => openDelete(item)}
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
              <p className="empty-message">Không tìm thấy hàng hóa phù hợp.</p>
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

      {/* ========================================
          POPUP THÊM / SỬA
      ======================================== */}

      {formMode && (
        <div className="modal-overlay">
          <form
            className="entry-form wmd-type-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="good-form-title"
            onSubmit={handleSubmit}
            style={{
              maxHeight: "85vh",
              overflowY: "auto",
            }}
          >
            <h3 id="good-form-title">
              {formMode === "create"
                ? "Thêm hàng hóa lưỡng dụng"
                : "Sửa hàng hóa lưỡng dụng"}
            </h3>

            {/* Nhóm */}
            <label className="filter-field">
              Nhóm hàng hóa *
              <select
                required
                value={form.group_id}
                onChange={(e) =>
                  setForm((prev) => ({
                    ...prev,
                    group_id: e.target.value,
                  }))
                }
              >
                <option value="">-- Chọn nhóm hàng hóa --</option>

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
            </label>

            {/* Mã */}
            <label className="filter-field">
              Mã hàng hóa *
              <input
                required
                maxLength={50}
                placeholder="Ví dụ: HH001"
                value={form.code}
                onChange={(e) =>
                  setForm((prev) => ({
                    ...prev,
                    code: e.target.value,
                  }))
                }
              />
            </label>

            {/* Tên */}
            <label className="filter-field">
              Tên hàng hóa *
              <input
                required
                maxLength={255}
                placeholder="Nhập tên hàng hóa"
                value={form.name}
                onChange={(e) =>
                  setForm((prev) => ({
                    ...prev,
                    name: e.target.value,
                  }))
                }
              />
            </label>

            {/* Tên gọi khác */}
            <label className="filter-field">
              Tên gọi khác
              <input
                maxLength={500}
                placeholder="Nhập tên gọi khác (nếu có)"
                value={form.other_names}
                onChange={(e) =>
                  setForm((prev) => ({
                    ...prev,
                    other_names: e.target.value,
                  }))
                }
              />
            </label>

            {/* Mã HS */}
            <label className="filter-field">
              Mã HS
              <input
                maxLength={20}
                placeholder="Nhập mã HS"
                value={form.hs_code}
                onChange={(e) =>
                  setForm((prev) => ({
                    ...prev,
                    hs_code: e.target.value,
                  }))
                }
              />
            </label>

            {/* Mô tả */}
            <label className="filter-field">
              Mô tả
              <textarea
                rows={3}
                placeholder="Nhập mô tả hàng hóa"
                value={form.description}
                onChange={(e) =>
                  setForm((prev) => ({
                    ...prev,
                    description: e.target.value,
                  }))
                }
              />
            </label>

            {/* Thông số kỹ thuật */}
            <label className="filter-field">
              Thông số kỹ thuật
              <textarea
                rows={3}
                placeholder="Nhập thông số kỹ thuật"
                value={form.specifications}
                onChange={(e) =>
                  setForm((prev) => ({
                    ...prev,
                    specifications: e.target.value,
                  }))
                }
              />
            </label>

            <fieldset className="related-wmd-types">
              <legend>Loại VKHDHL liên quan</legend>
              <label className="filter-field">
                Nhóm phân loại VKHDHL
                <select
                  value={wmdTypeGroupFilter}
                  onChange={(event) =>
                    setWMDTypeGroupFilter(event.target.value)
                  }
                >
                  <option value="all">Tất cả nhóm</option>
                  {wmdTypeGroups.map((group) => (
                    <option key={group.id} value={group.id}>
                      {group.name}
                    </option>
                  ))}
                </select>
              </label>

              <p className="wmd-selection-count">
                Đã chọn: {selectedWMDTypeIDs.length}
              </p>

              {wmdTypesError && (
                <p className="error-message" role="alert">
                  {wmdTypesError}
                </p>
              )}
              {wmdTypesLoading && <p>Đang tải loại VKHDHL...</p>}

              <div className="wmd-type-options">
                {visibleWMDTypes.map((type) => {
                  const linkedBeforeEdit = currentWMDTypeIDs.has(type.id);
                  const checked = selectedWMDTypeIDSet.has(type.id);

                  return (
                    <label className="wmd-type-option" key={type.id}>
                      <input
                        type="checkbox"
                        checked={checked}
                        disabled={
                          saving || (!type.is_active && !linkedBeforeEdit)
                        }
                        onChange={(event) =>
                          setSelectedWMDTypeIDs((current) =>
                            event.target.checked
                              ? current.includes(type.id)
                                ? current
                                : [...current, type.id]
                              : current.filter((id) => id !== type.id),
                          )
                        }
                      />
                      <span>
                        <strong>
                          {type.code} — {type.name}
                        </strong>
                        <small>
                          {type.group_name}
                          {!type.is_active
                            ? " · Ngừng sử dụng (liên kết lịch sử)"
                            : ""}
                        </small>
                      </span>
                    </label>
                  );
                })}

                {selectedMissingHistoricalWMDTypeIDs.map((id) => (
                  <label className="wmd-type-option" key={id}>
                    <input
                      type="checkbox"
                      checked
                      disabled={saving}
                      onChange={() =>
                        setSelectedWMDTypeIDs((current) =>
                          current.filter((selectedID) => selectedID !== id),
                        )
                      }
                    />
                    <span>
                      <strong>Loại VKHDHL #{id}</strong>
                      <small>
                        Loại đã bị xóa hoặc không còn trong danh sách; bỏ chọn
                        trước khi lưu
                      </small>
                    </span>
                  </label>
                ))}

                {!wmdTypesLoading &&
                  !wmdTypesError &&
                  visibleWMDTypes.length === 0 &&
                  selectedMissingHistoricalWMDTypeIDs.length === 0 && (
                    <p className="empty-message">
                      Không có loại VKHDHL trong nhóm này.
                    </p>
                  )}
              </div>
            </fieldset>

            {/* Trạng thái */}
            <label className="filter-field">
              Trạng thái *
              <select
                value={form.is_active ? "true" : "false"}
                onChange={(e) =>
                  setForm((prev) => ({
                    ...prev,
                    is_active: e.target.value === "true",
                  }))
                }
              >
                <option value="true">Đang sử dụng</option>
                <option value="false">Ngừng sử dụng</option>
              </select>
            </label>

            {/* Lỗi form */}
            {formError && (
              <p className="error-message" role="alert">
                {formError}
              </p>
            )}

            {/* Nút */}
            <div className="form-actions">
              <button
                type="button"
                className="refresh-btn secondary-btn"
                disabled={saving}
                onClick={closeForm}
              >
                Hủy
              </button>

              <button type="submit" className="refresh-btn" disabled={saving}>
                {saving
                  ? "Đang lưu..."
                  : formMode === "create"
                    ? "Thêm hàng hóa"
                    : "Lưu thay đổi"}
              </button>
            </div>
          </form>
        </div>
      )}

      {/* ========================================
          POPUP XÁC NHẬN XÓA
      ======================================== */}

      {deleteTarget && (
        <div className="modal-overlay">
          <div
            className="entry-form wmd-type-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="good-delete-title"
          >
            <h3 id="good-delete-title">Xác nhận xóa hàng hóa</h3>

            <p>
              Bạn có chắc chắn muốn xóa hàng hóa{" "}
              <strong>{deleteTarget.name}</strong> ({deleteTarget.code})?
            </p>

            <p style={{ color: "#dc2626" }}>
              Hành động này sẽ xóa vĩnh viễn dữ liệu và không thể hoàn tác.
            </p>

            <p>
              Nếu hàng hóa đang có liên kết với dữ liệu khác, hệ thống sẽ từ
              chối xóa.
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
                className="refresh-btn"
                disabled={deleting}
                style={{
                  backgroundColor: "#dc2626",
                  color: "#fff",
                }}
                onClick={() => void handleDelete()}
              >
                {deleting ? "Đang xóa..." : "Xóa vĩnh viễn"}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* ========================================
          POPUP CHI TIẾT
      ======================================== */}

      {detail && (
        <div className="modal-overlay">
          <div
            className="entry-form wmd-type-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="good-detail-title"
            style={{
              maxHeight: "85vh",
              overflowY: "auto",
            }}
          >
            <h3 id="good-detail-title">Chi tiết hàng hóa lưỡng dụng</h3>

            <p>
              <strong>Mã:</strong> {detail.code}
            </p>

            <p>
              <strong>Tên:</strong> {detail.name}
            </p>

            <p>
              <strong>Tên khác:</strong> {detail.other_names || "—"}
            </p>

            <p>
              <strong>Nhóm:</strong>{" "}
              {groups.find((group) => group.id === detail.group_id)?.name ??
                detail.group_name ??
                "—"}
            </p>

            <p>
              <strong>Mã HS:</strong> {detail.hs_code || "—"}
            </p>

            <p>
              <strong>Mô tả:</strong> {detail.description || "—"}
            </p>

            <p>
              <strong>Thông số kỹ thuật:</strong> {detail.specifications || "—"}
            </p>

            <p>
              <strong>Loại VKHDHL liên quan:</strong>
            </p>
            {(detail.wmd_type_ids ?? []).length > 0 ? (
              <ul className="related-wmd-type-list">
                {detail.wmd_type_ids.map((id) => {
                  const type = wmdTypes.find((item) => item.id === id);
                  return (
                    <li key={id}>
                      {type
                        ? `${type.code} — ${type.name}${
                            type.is_active ? "" : " (ngừng sử dụng)"
                          }`
                        : `Loại VKHDHL #${id} (không còn trong danh mục)`}
                    </li>
                  );
                })}
              </ul>
            ) : (
              <p>Chưa có loại VKHDHL liên quan.</p>
            )}

            <p>
              <strong>Trạng thái:</strong>{" "}
              {detail.is_active ? "Đang sử dụng" : "Ngừng sử dụng"}
            </p>

            <div className="form-actions">
              <button
                type="button"
                className="refresh-btn secondary-btn"
                onClick={() =>
                  navigate("/dual-use-goods", { replace: true })
                }
              >
                Đóng
              </button>

              <button
                type="button"
                className="refresh-btn"
                onClick={() => openEdit(detail)}
              >
                Sửa hàng hóa
              </button>
            </div>
          </div>
        </div>
      )}
    </section>
  );
}
