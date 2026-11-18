import { useEffect, useState } from "react";
import type { FormEvent } from "react";

// ==========================================
// 1. KIỂU DỮ LIỆU
// ==========================================

// Một loại VKHDHL.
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

// Một nhóm phân loại VKHDHL.
type WMDGroup = {
  id: number;
  code: string;
  name: string;
  is_active: boolean;
};

// ==========================================
// 2. COMPONENT CHÍNH
// ==========================================

export default function WMDTypesPage() {
  // Dữ liệu từ backend.
  const [items, setItems] = useState<WMDType[]>([]);
  const [groups, setGroups] = useState<WMDGroup[]>([]);

  // Trạng thái tải dữ liệu.
  const [loading, setLoading] = useState(true);
  const [refreshKey, setRefreshKey] = useState(0);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  // Tìm kiếm và lọc.
  const [search, setSearch] = useState("");
  const [filterGroup, setFilterGroup] = useState("");
  const [filterStatus, setFilterStatus] = useState("all");

  // Popup thêm mới.
  const [formOpen, setFormOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  // null: đang thêm mới.
  // Có ID: đang sửa bản ghi tương ứng.
  const [editingId, setEditingId] = useState<number | null>(null);

  // Popup xem chi tiết.
  const [viewingItem, setViewingItem] = useState<WMDType | null>(null);

  // Các trường nhập liệu.
  const [groupId, setGroupId] = useState("");
  const [code, setCode] = useState("");
  const [name, setName] = useState("");
  const [otherNames, setOtherNames] = useState("");
  const [info, setInfo] = useState("");
  const [characteristics, setCharacteristics] = useState("");
  const [isActive, setIsActive] = useState(true);

  // ==========================================
  // 3. GET - TẢI DANH SÁCH LOẠI VÀ NHÓM
  // ==========================================

  useEffect(() => {
    const controller = new AbortController();

    async function loadData() {
      setLoading(true);
      setError("");

      try {
        // Gọi đồng thời hai API.
        const [typesResponse, groupsResponse] = await Promise.all([
          fetch("/api/wmd-types", {
            signal: controller.signal,
          }),
          fetch("/api/wmd-groups", {
            signal: controller.signal,
          }),
        ]);

        if (!typesResponse.ok) {
          throw new Error("Không thể tải danh sách loại VKHDHL");
        }

        if (!groupsResponse.ok) {
          throw new Error("Không thể tải danh sách nhóm VKHDHL");
        }

        const typesData: unknown = await typesResponse.json();
        const groupsData: unknown = await groupsResponse.json();

        if (!Array.isArray(typesData) || !Array.isArray(groupsData)) {
          throw new Error("Dữ liệu API không hợp lệ");
        }

        if (!controller.signal.aborted) {
          setItems(typesData as WMDType[]);
          setGroups(groupsData as WMDGroup[]);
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

    void loadData();

    return () => controller.abort();
  }, [refreshKey]);

  // ==========================================
  // 4. TÌM KIẾM VÀ LỌC DỮ LIỆU
  // ==========================================

  const keyword = search.trim().toLowerCase();

  const filteredItems = items
    .filter((item) => {
      // Tìm theo mã, tên, tên khác hoặc tên nhóm.
      const matchSearch =
        item.code.toLowerCase().includes(keyword) ||
        item.name.toLowerCase().includes(keyword) ||
        item.group_name.toLowerCase().includes(keyword) ||
        (item.other_names ?? "").toLowerCase().includes(keyword);

      // Lọc theo nhóm.
      const matchGroup =
        filterGroup === "" || item.group_id === Number(filterGroup);

      // Lọc theo trạng thái.
      const matchStatus =
        filterStatus === "all" ||
        (filterStatus === "active" && item.is_active) ||
        (filterStatus === "inactive" && !item.is_active);

      return matchSearch && matchGroup && matchStatus;
    })
    .sort((a, b) => a.id - b.id);

  // ==========================================
  // 5. MỞ POPUP THÊM MỚI
  // ==========================================

  function openCreate() {
    // null = thêm mới; tránh giữ lại ID từ lần sửa trước.
    setEditingId(null);
    setGroupId("");
    setCode("");
    setName("");
    setOtherNames("");
    setInfo("");
    setCharacteristics("");
    setIsActive(true);

    setFormError("");
    setNotice("");
    setFormOpen(true);
  }

  // ==========================================
  // 6. MỞ POPUP SỬA VỚI DỮ LIỆU HIỆN CÓ
  // ==========================================

  function openEdit(item: WMDType) {
    setEditingId(item.id);
    setGroupId(String(item.group_id));
    setCode(item.code);
    setName(item.name);
    setOtherNames(item.other_names ?? "");
    setInfo(item.info ?? "");
    setCharacteristics(item.characteristics ?? "");
    setIsActive(item.is_active);

    setFormError("");
    setNotice("");
    setFormOpen(true);
  }

  // ==========================================
  // 7. POST / PUT - THÊM HOẶC SỬA LOẠI VKHDHL
  // ==========================================

  async function saveType(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (saving) return;

    setFormError("");

    const selectedGroupId = Number(groupId);
    const cleanCode = code.trim().toUpperCase();
    const cleanName = name.trim();

    // Kiểm tra nhóm phân loại.
    if (
      !Number.isSafeInteger(selectedGroupId) ||
      selectedGroupId <= 0 ||
      !groups.some((group) => group.id === selectedGroupId)
    ) {
      setFormError("Vui lòng chọn nhóm phân loại hợp lệ");
      return;
    }

    // Kiểm tra mã loại.
    if (!/^[A-Z0-9_]{2,50}$/.test(cleanCode)) {
      setFormError("Mã loại phải có 2-50 ký tự A-Z, 0-9 hoặc _");
      return;
    }

    // Kiểm tra tên loại.
    if (
      Array.from(cleanName).length < 2 ||
      Array.from(cleanName).length > 255
    ) {
      setFormError("Tên loại phải có từ 2 đến 255 ký tự");
      return;
    }

    // Kiểm tra tên gọi khác.
    if (Array.from(otherNames.trim()).length > 500) {
      setFormError("Tên gọi khác không được quá 500 ký tự");
      return;
    }

    const isEditing = editingId !== null;
    setSaving(true);

    try {
      // Thêm gọi POST, sửa gọi PUT với ID thật (không dùng STT).
      const url = isEditing ? "/api/wmd-types/" + editingId : "/api/wmd-types";

      const response = await fetch(url, {
        method: isEditing ? "PUT" : "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          group_id: selectedGroupId,
          code: cleanCode,
          name: cleanName,
          other_names: otherNames.trim(),
          info: info.trim(),
          characteristics: characteristics.trim(),
          is_active: isActive,
        }),
      });

      if (!response.ok) {
        const message = (await response.text()).trim();

        throw new Error(message || "Không thể lưu loại VKHDHL");
      }

      // Lưu thành công: đóng popup và tải lại danh sách.
      setFormOpen(false);
      setEditingId(null);
      setNotice(
        isEditing
          ? "Cập nhật loại VKHDHL thành công."
          : "Thêm loại VKHDHL thành công.",
      );

      // Tải lại danh sách.
      setRefreshKey((value) => value + 1);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }

  // ==========================================
  // 7. GIAO DIỆN DANH SÁCH
  // ==========================================

  return (
    <section className="content-card">
      {/* HEADER */}
      <div className="types-header">
        <div>
          <h2>Danh sách loại VKHDHL</h2>
          <p>Quản lý danh mục các loại vũ khí hủy diệt hàng loạt.</p>
        </div>

        <div className="types-actions">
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
            disabled={loading || saving || groups.length === 0}
            onClick={openCreate}
          >
            + Thêm loại VKHDHL
          </button>
        </div>
      </div>

      {/* =====================================
          8. TÌM KIẾM VÀ BỘ LỌC
         ===================================== */}

      <div className="list-filters">
        <label className="filter-field">
          Tìm kiếm
          <input
            type="search"
            value={search}
            placeholder="Nhập mã hoặc tên loại..."
            onChange={(event) => setSearch(event.target.value)}
          />
        </label>

        <label className="filter-field">
          Nhóm phân loại
          <select
            value={filterGroup}
            onChange={(event) => setFilterGroup(event.target.value)}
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
            value={filterStatus}
            onChange={(event) => setFilterStatus(event.target.value)}
          >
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

      {/* =====================================
          9. BẢNG DANH SÁCH
         ===================================== */}

      {loading ? (
        <p>Đang tải dữ liệu...</p>
      ) : !error ? (
        <>
          <p className="record-count">
            Hiển thị <strong>{filteredItems.length}</strong> / {items.length}{" "}
            loại VKHDHL
          </p>

          <div className="table-scroll">
            <table className="document-types-table">
              <thead>
                <tr>
                  <th>STT</th>
                  <th>Mã loại</th>
                  <th>Tên loại VKHDHL</th>
                  <th>Nhóm phân loại</th>
                  <th>Tên gọi khác</th>
                  <th>Trạng thái</th>
                  <th>Thao tác</th>
                </tr>
              </thead>

              <tbody>
                {filteredItems.map((item, index) => (
                  <tr key={item.id}>
                    <td>{index + 1}</td>
                    <td>{item.code}</td>
                    <td>{item.name}</td>
                    <td>{item.group_name}</td>
                    <td>{item.other_names || "—"}</td>
                    <td>{item.is_active ? "Đang sử dụng" : "Ngừng sử dụng"}</td>
                    <td>
                      <div className="file-actions">
                        <button
                          type="button"
                          className="table-action"
                          onClick={() => setViewingItem(item)}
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
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {filteredItems.length === 0 && (
            <p className="empty-message">Không tìm thấy loại VKHDHL phù hợp.</p>
          )}

          {groups.length === 0 && (
            <p className="empty-message">
              Hãy tạo nhóm phân loại VKHDHL trước khi thêm loại mới.
            </p>
          )}
        </>
      ) : null}

      {/* =====================================
          10. POPUP DÙNG CHUNG CHO THÊM / SỬA
         ===================================== */}

      {formOpen && (
        <div className="modal-overlay">
          <form
            className="entry-form wmd-type-form"
            onSubmit={(event) => void saveType(event)}
          >
            <h3>
              {editingId === null ? "Thêm loại VKHDHL" : "Sửa loại VKHDHL"}
            </h3>

            <label htmlFor="wmd-type-group">Nhóm phân loại *</label>
            <select
              id="wmd-type-group"
              value={groupId}
              required
              disabled={saving}
              onChange={(event) => setGroupId(event.target.value)}
            >
              <option value="">-- Chọn nhóm phân loại --</option>

              {groups.map((group) => (
                <option key={group.id} value={group.id}>
                  {group.name}
                </option>
              ))}
            </select>

            <label htmlFor="wmd-type-code">Mã loại *</label>
            <input
              id="wmd-type-code"
              value={code}
              maxLength={50}
              required
              disabled={saving}
              placeholder="Ví dụ: HH01"
              onChange={(event) => setCode(event.target.value)}
            />

            <label htmlFor="wmd-type-name">Tên loại *</label>
            <input
              id="wmd-type-name"
              value={name}
              maxLength={255}
              required
              disabled={saving}
              placeholder="Nhập tên loại VKHDHL"
              onChange={(event) => setName(event.target.value)}
            />

            <label htmlFor="wmd-type-other-names">Tên gọi khác</label>
            <input
              id="wmd-type-other-names"
              value={otherNames}
              maxLength={500}
              disabled={saving}
              onChange={(event) => setOtherNames(event.target.value)}
            />

            <label htmlFor="wmd-type-info">Thông tin giới thiệu</label>
            <textarea
              id="wmd-type-info"
              value={info}
              rows={3}
              disabled={saving}
              onChange={(event) => setInfo(event.target.value)}
            />

            <label htmlFor="wmd-type-characteristics">Đặc điểm</label>
            <textarea
              id="wmd-type-characteristics"
              value={characteristics}
              rows={3}
              disabled={saving}
              onChange={(event) => setCharacteristics(event.target.value)}
            />

            <label className="wmd-type-checkbox">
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
                    ? "Thêm loại"
                    : "Lưu thay đổi"}
              </button>
            </div>
          </form>
        </div>
      )}

      {/* =====================================
          11. POPUP XEM CHI TIẾT
         ===================================== */}

      {viewingItem && (
        <div className="modal-overlay">
          <div
            className="entry-form wmd-type-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="wmd-type-detail-title"
          >
            <h3 id="wmd-type-detail-title">Chi tiết loại VKHDHL</h3>

            <p>
              <strong>Mã loại:</strong> {viewingItem.code}
            </p>
            <p>
              <strong>Tên loại:</strong> {viewingItem.name}
            </p>
            <p>
              <strong>Nhóm:</strong> {viewingItem.group_name}
            </p>
            <p>
              <strong>Tên gọi khác:</strong> {viewingItem.other_names || "—"}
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
