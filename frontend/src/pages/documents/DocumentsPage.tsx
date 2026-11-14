import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import DocumentDetailPage from "./DocumentDetailPage";

type DocumentType = {
  id: number;
  name: string;
  description: string | null;
};

type Document = {
  id: number;
  document_type_id: number;
  title: string;
  description: string | null;
};

export default function DocumentsPage() {
  const [documents, setDocuments] = useState<Document[]>([]);
  const [types, setTypes] = useState<DocumentType[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);
  const [formOpen, setFormOpen] = useState(false);
  const [typeId, setTypeId] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [selectedDocument, setSelectedDocument] = useState<Document | null>(
    null,
  );

  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      setLoading(true);
      setError("");
      try {
        const [documentResponse, typeResponse] = await Promise.all([
          fetch("/api/documents", { signal: controller.signal }),
          fetch("/api/document-types", { signal: controller.signal }),
        ]);
        if (!documentResponse.ok || !typeResponse.ok) {
          throw new Error("Không thể tải danh sách tài liệu và loại tài liệu");
        }
        const [documentData, typeData]: [unknown, unknown] = await Promise.all([
          documentResponse.json(),
          typeResponse.json(),
        ]);
        if (!Array.isArray(documentData) || !Array.isArray(typeData)) {
          throw new Error("Dữ liệu API không hợp lệ");
        }
        if (!controller.signal.aborted) {
          setDocuments(documentData as Document[]);
          setTypes(typeData as DocumentType[]);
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

  function openCreate() {
    setTypeId("");
    setTitle("");
    setDescription("");
    setFormError("");
    setNotice("");
    setFormOpen(true);
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving) return;
    setFormError("");
    setNotice("");

    const selectedTypeId = Number(typeId);
    const cleanTitle = title.trim();
    if (
      !Number.isSafeInteger(selectedTypeId) ||
      selectedTypeId <= 0 ||
      !types.some((item) => item.id === selectedTypeId)
    ) {
      setFormError("Vui lòng chọn loại tài liệu hợp lệ.");
      return;
    }
    if (
      Array.from(cleanTitle).length < 2 ||
      Array.from(cleanTitle).length > 255
    ) {
      setFormError("Tiêu đề phải có từ 2 đến 255 ký tự.");
      return;
    }

    setSaving(true);
    try {
      const response = await fetch("/api/documents", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          document_type_id: selectedTypeId,
          title: cleanTitle,
          description: description.trim(),
        }),
      });
      if (!response.ok) {
        const detail = (await response.text()).trim();
        throw new Error(detail || "Không thể tạo tài liệu");
      }
      setFormOpen(false);
      setNotice("Tạo thông tin tài liệu thành công.");
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }

  const typeName = (id: number) =>
    types.find((item) => item.id === id)?.name ?? `Loại #${id}`;

  if (selectedDocument !== null) {
    return (
      <DocumentDetailPage
        document={selectedDocument}
        typeName={typeName(selectedDocument.document_type_id)}
        onBack={() => setSelectedDocument(null)}
      />
    );
  }

  return (
    <section className="content-card">
      <div className="types-header">
        <div>
          <h2>Danh sách tài liệu kỹ thuật</h2>
          <p>Quản lý thông tin tài liệu. Chức năng tải tệp sẽ bổ sung sau.</p>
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
            disabled={saving || loading || types.length === 0}
            onClick={openCreate}
          >
            + Thêm tài liệu
          </button>
        </div>
      </div>

      {formOpen && (
        <div className="modal-overlay">
          <form className="entry-form" onSubmit={(event) => void save(event)}>
            <h3>Thêm tài liệu kỹ thuật</h3>
            <label htmlFor="document-type">Loại tài liệu *</label>
            <select
              id="document-type"
              required
              value={typeId}
              disabled={saving}
              onChange={(event) => setTypeId(event.target.value)}
            >
              <option value="">Chọn loại tài liệu</option>
              {types.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </select>
            <label htmlFor="document-title">Tiêu đề *</label>
            <input
              id="document-title"
              value={title}
              maxLength={255}
              required
              disabled={saving}
              onChange={(event) => setTitle(event.target.value)}
            />
            <label htmlFor="document-description">Mô tả</label>
            <textarea
              id="document-description"
              rows={3}
              value={description}
              disabled={saving}
              onChange={(event) => setDescription(event.target.value)}
            />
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
                {saving ? "Đang lưu..." : "Lưu tài liệu"}
              </button>
            </div>
          </form>
        </div>
      )}

      {notice && (
        <p className="success-message" role="status">
          {notice}
        </p>
      )}
      {loading && <p>Đang tải dữ liệu...</p>}
      {error && (
        <p className="error-message" role="alert">
          {error}
        </p>
      )}
      {!loading && !error && (
        <>
          {types.length === 0 && (
            <p className="empty-message">
              Hãy tạo ít nhất một loại tài liệu trước khi thêm tài liệu.
            </p>
          )}
          <p className="record-count">
            Tổng số tài liệu: <strong>{documents.length}</strong>
          </p>
          <div className="table-scroll">
            <table className="document-types-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Tiêu đề</th>
                  <th>Loại tài liệu</th>
                  <th>Mô tả</th>
                  <th>Thao tác</th>
                </tr>
              </thead>
              <tbody>
                {documents.map((item) => (
                  <tr key={item.id}>
                    <td>{item.id}</td>
                    <td>{item.title}</td>
                    <td>{typeName(item.document_type_id)}</td>
                    <td>{item.description || "—"}</td>

                    <td>
                      <button
                        type="button"
                        className="table-action"
                        onClick={() => setSelectedDocument(item)}
                      >
                        Chi tiết
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {documents.length === 0 && (
            <p className="empty-message">Chưa có tài liệu nào.</p>
          )}
        </>
      )}
    </section>
  );
}
