import { useEffect, useState } from "react";
import type { FormEvent } from "react";

// ==========================================
// 1. KIỂU DỮ LIỆU NHÓM PHÂN LOẠI
// ==========================================

type WMDGroup = {
  id: number;
  code: string;
  name: string;
  description: string | null;
  sort_order: number;
  is_active: boolean;
};

// ==========================================
// 2. COMPONENT CHÍNH
// ==========================================

export default function WMDGroupsPage() {
  // Danh sách nhóm lấy từ PostgreSQL.
  const [groups, setGroups] = useState<WMDGroup[]>([]);

  // Trạng thái giao diện.
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);

  // Tìm kiếm trong danh sách.
  const [search, setSearch] = useState("");

  // Popup thêm/sửa.
  const [formOpen, setFormOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);

  // Các trường nhập liệu.
  const [code, setCode] = useState("");
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [sortOrder, setSortOrder] = useState(0);
  const [isActive, setIsActive] = useState(true);

  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");

  // ==========================================
  // 3. GET - TẢI DANH SÁCH TỪ BACKEND
  // ==========================================

  useEffect(() => {
    const controller = new AbortController();

    async function loadGroups() {
      setLoading(true);
      setError("");

      try {
        const response = await fetch("/api/wmd-groups", {
          signal: controller.signal,
        });

        if (!response.ok) {
          throw new Error("Không thể tải nhóm phân loại");
        }

        const data: unknown = await response.json();

        if (!Array.isArray(data)) {
          throw new Error("Dữ liệu API không hợp lệ");
        }

        if (!controller.signal.aborted) {
          setGroups(data as WMDGroup[]);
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

    void loadGroups();

    return () => controller.abort();
  }, [refreshKey]);

  // ==========================================
  // 4. TÌM KIẾM TRONG DANH SÁCH ĐÃ TẢI
  // ==========================================

  const keyword = search.trim().toLowerCase();

  const filteredGroups = groups
    .filter((item) => {
      return (
        item.code.toLowerCase().includes(keyword) ||
        item.name.toLowerCase().includes(keyword) ||
        (item.description ?? "").toLowerCase().includes(keyword)
      );
    })
    .sort((a, b) => a.sort_order - b.sort_order || a.id - b.id);

  // ==========================================
  // 5. MỞ POPUP THÊM MỚI
  // ==========================================

  function openCreate() {
    setEditingId(null);
    setCode("");
    setName("");
    setDescription("");
    setSortOrder(0);
    setIsActive(true);
    setFormError("");
    setFormOpen(true);
  }

  // ==========================================
  // 6. MỞ POPUP SỬA
  // ==========================================

  function openEdit(item: WMDGroup) {
    setEditingId(item.id);
    setCode(item.code);
    setName(item.name);
    setDescription(item.description ?? "");
    setSortOrder(item.sort_order);
    setIsActive(item.is_active);
    setFormError("");
    setFormOpen(true);
  }

  // ==========================================
  // 7. POST / PUT - LƯU NHÓM PHÂN LOẠI
  // ==========================================

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (saving) return;

    setFormError("");

    const cleanCode = code.trim().toUpperCase();
    const cleanName = name.trim();

    // Kiểm tra mã nhóm.
    if (!/^[A-Z0-9_]{2,50}$/.test(cleanCode)) {
      setFormError("Mã nhóm phải có 2-50 ký tự A-Z, 0-9 hoặc _");
      return;
    }

    // Kiểm tra tên nhóm.
    const nameLength = Array.from(cleanName).length;

    if (nameLength < 2 || nameLength > 255) {
      setFormError("Tên nhóm phải có từ 2 đến 255 ký tự");
      return;
    }

    // Kiểm tra thứ tự.
    if (!Number.isInteger(sortOrder) || sortOrder < 0) {
      setFormError("Thứ tự phải là số nguyên không âm");
      return;
    }

    const editing = editingId !== null;

    setSaving(true);

    try {
      const response = await fetch(
        editing ? `/api/wmd-groups/${editingId}` : "/api/wmd-groups",
        {
          method: editing ? "PUT" : "POST",
          headers: {
            "Content-Type": "application/json",
          },
          body: JSON.stringify({
            code: cleanCode,
            name: cleanName,
            description: description.trim(),
            sort_order: sortOrder,
            is_active: isActive,
          }),
        },
      );

      if (!response.ok) {
        const message = (await response.text()).trim();
        throw new Error(message || "Không thể lưu nhóm phân loại");
      }

      // Lưu thành công: đóng popup và làm mới danh sách.
      setFormOpen(false);
      setEditingId(null);
      setNotice(
        editing
          ? "Cập nhật nhóm phân loại thành công."
          : "Thêm nhóm phân loại thành công.",
      );

      setRefreshKey((value) => value + 1);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }

  // ==========================================
  // 8. GIAO DIỆN TRANG DANH SÁCH
  // ==========================================

  return (
    <section className="content-card">
      <div className="types-header">
        <div>
          <h2>Danh sách nhóm phân loại VKHDHL</h2>
          <p>Quản lý danh mục nhóm phân loại trong hệ thống.</p>
        </div>

        <div className="types-actions">
          <button
            type="button"
            className="refresh-btn secondary-btn"
            onClick={() => setRefreshKey((value) => value + 1)}
            disabled={loading}
          >
            Làm mới
          </button>

          <button
            type="button"
            className="refresh-btn"
            onClick={openCreate}
            disabled={saving}
          >
            + Thêm nhóm
          </button>
        </div>
      </div>

      {/* Tìm kiếm */}
      <input
        className="wmd-search"
        type="search"
        value={search}
        placeholder="Tìm theo mã, tên hoặc mô tả..."
        onChange={(event) => setSearch(event.target.value)}
      />

      {/* Thông báo */}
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
        <>
          <p className="record-count">
            Hiển thị <strong>{filteredGroups.length}</strong> / {groups.length}{" "}
            nhóm
          </p>

          {/* Bảng danh sách */}
          <div className="table-scroll">
            <table className="document-types-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Mã nhóm</th>
                  <th>Tên nhóm</th>
                  <th>Mô tả</th>
                  <th>Thứ tự</th>
                  <th>Trạng thái</th>
                  <th>Thao tác</th>
                </tr>
              </thead>

              <tbody>
                {filteredGroups.map((item) => (
                  <tr key={item.id}>
                    <td>{item.id}</td>
                    <td>{item.code}</td>
                    <td>{item.name}</td>
                    <td>{item.description || "—"}</td>
                    <td>{item.sort_order}</td>
                    <td>{item.is_active ? "Đang sử dụng" : "Ngừng sử dụng"}</td>
                    <td>
                      <button
                        type="button"
                        className="table-action"
                        onClick={() => openEdit(item)}
                      >
                        Sửa
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {filteredGroups.length === 0 && (
            <p className="empty-message">
              Không tìm thấy nhóm phân loại phù hợp.
            </p>
          )}
        </>
      )}

      {/* =====================================
          9. POPUP THÊM / SỬA DÙNG CHUNG
         ===================================== */}

      {formOpen && (
        <div className="modal-overlay">
          <form className="entry-form" onSubmit={(event) => void save(event)}>
            <h3>
              {editingId === null
                ? "Thêm nhóm phân loại"
                : "Sửa nhóm phân loại"}
            </h3>

            <label htmlFor="wmd-code">Mã nhóm *</label>
            <input
              id="wmd-code"
              value={code}
              maxLength={50}
              required
              disabled={saving}
              onChange={(event) => setCode(event.target.value)}
            />

            <label htmlFor="wmd-name">Tên nhóm *</label>
            <input
              id="wmd-name"
              value={name}
              maxLength={255}
              required
              disabled={saving}
              onChange={(event) => setName(event.target.value)}
            />

            <label htmlFor="wmd-description">Mô tả</label>
            <textarea
              id="wmd-description"
              value={description}
              rows={3}
              disabled={saving}
              onChange={(event) => setDescription(event.target.value)}
            />

            <label htmlFor="wmd-order">Thứ tự hiển thị</label>
            <input
              id="wmd-order"
              type="number"
              min={0}
              step={1}
              value={sortOrder}
              disabled={saving}
              onChange={(event) => setSortOrder(Number(event.target.value))}
            />

            <label>
              <input
                type="checkbox"
                checked={isActive}
                disabled={saving}
                onChange={(event) => setIsActive(event.target.checked)}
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
                onClick={() => setFormOpen(false)}
              >
                Hủy
              </button>

              <button type="submit" className="refresh-btn" disabled={saving}>
                {saving
                  ? "Đang lưu..."
                  : editingId === null
                    ? "Thêm nhóm"
                    : "Lưu thay đổi"}
              </button>
            </div>
          </form>
        </div>
      )}
    </section>
  );
}
