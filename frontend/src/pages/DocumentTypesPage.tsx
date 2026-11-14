import { useEffect, useState } from "react";

// ==========================================
// 1. MODEL - KIỂU DỮ LIỆU
// ==========================================

type DocumentType = {
  id: number;
  name: string;
  description: string | null;
  created_at: string;
};

// ==========================================
// 2. DOCUMENT TYPES PAGE
// ==========================================

export default function DocumentTypesPage() {
  // Danh sách loại tài liệu.
  const [types, setTypes] = useState<DocumentType[]>([]);

  // Trạng thái tải dữ liệu.
  const [loading, setLoading] = useState(true);

  // Thông báo lỗi.
  const [error, setError] = useState("");

  // Biến kích hoạt tải lại.
  const [refreshKey, setRefreshKey] = useState(0);

  // ========================================
  // 3. GET - LẤY DANH SÁCH TỪ GO BACKEND
  // ========================================

  useEffect(() => {
    const controller = new AbortController();

    async function loadTypes() {
      setLoading(true);
      setError("");

      try {
        const response = await fetch("/api/document-types", {
          signal: controller.signal,
        });

        if (!response.ok) {
          throw new Error("Không thể tải danh sách loại tài liệu");
        }

        const data: unknown = await response.json();

        if (!Array.isArray(data)) {
          throw new Error("Dữ liệu API không đúng định dạng");
        }

        if (!controller.signal.aborted) {
          setTypes(data as DocumentType[]);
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

    void loadTypes();

    return () => controller.abort();
  }, [refreshKey]);

  // ========================================
  // 4. NÚT LÀM MỚI
  // ========================================

  function handleRefresh() {
    setRefreshKey((prev) => prev + 1);
  }

  // ========================================
  // 5. GIAO DIỆN
  // ========================================

  return (
    <section className="content-card">
      {/* HEADER */}
      <div className="types-header">
        <div>
          <h2>Danh sách loại tài liệu</h2>

          <p>Quản lý danh mục loại tài liệu kỹ thuật trong hệ thống VKHDHL.</p>
        </div>

        <button
          type="button"
          className="refresh-btn"
          onClick={handleRefresh}
          disabled={loading}
        >
          {loading ? "Đang tải..." : "Làm mới"}
        </button>
      </div>

      {/* LOADING */}
      {loading && <p>Đang tải dữ liệu...</p>}

      {/* ERROR */}
      {error && <p className="error-message">{error}</p>}

      {/* DANH SÁCH */}
      {!loading && !error && (
        <>
          {/* TỔNG SỐ BẢN GHI */}
          <p className="record-count">
            Tổng số loại tài liệu: <strong>{types.length}</strong>
          </p>

          {/* BẢNG */}
          <div className="table-scroll">
            <table className="document-types-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Tên loại tài liệu</th>
                  <th>Mô tả</th>
                </tr>
              </thead>

              <tbody>
                {types.map((item) => (
                  <tr key={item.id}>
                    <td>{item.id}</td>
                    <td>{item.name}</td>
                    <td>{item.description || "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* EMPTY STATE */}
          {types.length === 0 && (
            <p className="empty-message">Chưa có loại tài liệu nào.</p>
          )}
        </>
      )}
    </section>
  );
}
