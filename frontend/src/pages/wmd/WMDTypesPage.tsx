import { useEffect, useState } from "react";
import type { FormEvent } from "react";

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
type WMDGroup = Pick<WMDType, "id" | "name">;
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
  { key: "code", label: "Mã loại *", maxLength: 50, required: true },
  { key: "name", label: "Tên loại *", maxLength: 255, required: true },
  {
    key: "other_names",
    label: "Tên gọi khác",
    maxLength: 500,
    required: false,
  },
] as const;
const longFields = [
  { key: "info", label: "Thông tin giới thiệu" },
  { key: "characteristics", label: "Đặc điểm" },
] as const;

export default function WMDTypesPage() {
  // 2. Dữ liệu và trạng thái chung.
  const [items, setItems] = useState<WMDType[]>([]);
  const [groups, setGroups] = useState<WMDGroup[]>([]);
  const [loading, setLoading] = useState(true);
  const [refreshKey, setRefreshKey] = useState(0);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [filters, setFilters] = useState({
    search: "",
    group: "",
    status: "all",
  });

  // null: đóng popup; "create": thêm; số ID: sửa.
  const [editor, setEditor] = useState<number | "create" | null>(null);
  const [form, setForm] = useState<TypeForm>(emptyForm);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [viewingItem, setViewingItem] = useState<WMDType | null>(null);

  // 3. GET danh sách loại và nhóm VKHDHL.
  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      setLoading(true);
      setError("");
      try {
        const [typesRes, groupsRes] = await Promise.all([
          fetch("/api/wmd-types", { signal: controller.signal }),
          fetch("/api/wmd-groups", { signal: controller.signal }),
        ]);
        if (!typesRes.ok || !groupsRes.ok) {
          throw new Error("Không thể tải danh sách loại hoặc nhóm VKHDHL");
        }
        const types: unknown = await typesRes.json();
        const groupList: unknown = await groupsRes.json();
        if (!Array.isArray(types) || !Array.isArray(groupList)) {
          throw new Error("Dữ liệu API không hợp lệ");
        }
        if (!controller.signal.aborted) {
          setItems(types as WMDType[]);
          setGroups(groupList as WMDGroup[]);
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
  }, [refreshKey]);

  // 4. Lọc trên dữ liệu đã tải. STT không phải ID database.
  const keyword = filters.search.trim().toLowerCase();
  const filtered = items
    .filter(
      (item) =>
        [item.code, item.name, item.group_name, item.other_names ?? ""].some(
          (value) => value.toLowerCase().includes(keyword),
        ) &&
        (!filters.group || item.group_id === Number(filters.group)) &&
        (filters.status === "all" ||
          item.is_active === (filters.status === "active")),
    )
    .sort((a, b) => a.id - b.id);

  function openCreate() {
    setForm({ ...emptyForm });
    setEditor("create");
    setFormError("");
    setNotice("");
  }

  function openEdit(item: WMDType) {
    setForm({
      group_id: item.group_id,
      code: item.code,
      name: item.name,
      other_names: item.other_names ?? "",
      info: item.info ?? "",
      characteristics: item.characteristics ?? "",
      is_active: item.is_active,
    });
    setEditor(item.id);
    setFormError("");
    setNotice("");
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
    if (!groups.some((group) => group.id === payload.group_id)) {
      setFormError("Vui lòng chọn nhóm phân loại hợp lệ");
      return;
    }
    if (!/^[A-Z0-9_]{2,50}$/.test(payload.code)) {
      setFormError("Mã loại phải có 2-50 ký tự A-Z, 0-9 hoặc _");
      return;
    }
    if (
      Array.from(payload.name).length < 2 ||
      Array.from(payload.name).length > 255
    ) {
      setFormError("Tên loại phải có từ 2 đến 255 ký tự");
      return;
    }
    if (Array.from(payload.other_names).length > 500) {
      setFormError("Tên gọi khác không được quá 500 ký tự");
      return;
    }

    const editing = editor !== "create";
    setSaving(true);
    try {
      const response = await fetch(
        editing ? "/api/wmd-types/" + editor : "/api/wmd-types",
        {
          method: editing ? "PUT" : "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        },
      );
      if (!response.ok) {
        throw new Error(
          (await response.text()).trim() || "Không thể lưu loại VKHDHL",
        );
      }
      setEditor(null);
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
            disabled={loading || saving || groups.length === 0}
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
            onChange={(e) => setFilters({ ...filters, search: e.target.value })}
          />
        </label>
        <label className="filter-field">
          Nhóm phân loại
          <select
            value={filters.group}
            onChange={(e) => setFilters({ ...filters, group: e.target.value })}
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
            onChange={(e) => setFilters({ ...filters, status: e.target.value })}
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
      {loading ? (
        <p>Đang tải dữ liệu...</p>
      ) : (
        !error && (
          <>
            <p className="record-count">
              Hiển thị <strong>{filtered.length}</strong> / {items.length} loại
            </p>
            <div className="table-scroll">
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
                      <td>{index + 1}</td>
                      <td>{item.code}</td>
                      <td>{item.name}</td>
                      <td>{item.group_name}</td>
                      <td>{item.other_names || "—"}</td>
                      <td>
                        {item.is_active ? "Đang sử dụng" : "Ngừng sử dụng"}
                      </td>
                      <td>
                        <div className="file-actions">
                          <button
                            className="table-action"
                            type="button"
                            onClick={() => setViewingItem(item)}
                          >
                            Chi tiết
                          </button>
                          <button
                            className="table-action"
                            type="button"
                            disabled={saving}
                            onClick={() => openEdit(item)}
                          >
                            Sửa
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            {filtered.length === 0 && (
              <p className="empty-message">Không có dữ liệu phù hợp.</p>
            )}
            {groups.length === 0 && (
              <p className="empty-message">
                Hãy tạo nhóm VKHDHL trước khi thêm loại.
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
              required
              disabled={saving}
              value={form.group_id || ""}
              onChange={(e) =>
                setForm({ ...form, group_id: Number(e.target.value) })
              }
            >
              <option value="">-- Chọn nhóm --</option>
              {groups.map((group) => (
                <option key={group.id} value={group.id}>
                  {group.name}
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
                  maxLength={field.maxLength}
                  required={field.required}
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
                onClick={() => setEditor(null)}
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
                onClick={() => setViewingItem(null)}
              >
                Đóng
              </button>
            </div>
          </div>
        </div>
      )}
    </section>
  );
}
