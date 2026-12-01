import { useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import FileUploadModal from "../../components/documents/FileUploadModal";
import { apiFetch } from "../../apiFetch";


type Document = {
  id: number;
  document_type_id: number;
  title: string;
  description: string | null;
  wmd_type_ids: number[];
};

type WMDType = {
  id: number;
  code: string;
  name: string;
  is_active: boolean;
};

type DocumentFile = {
  id: number;
  document_id: number;
  original_name: string;
  mime_type: string;
  size_bytes: number;
  status: string;
  created_at: string;
};

type Props = {
  document: Document;
  typeName: string;
  wmdTypes: WMDType[];
  onBack: () => void;
  onEdit: () => void; // Mở popup sửa thông tin tài liệu
};

export default function DocumentDetailPage({
  document,
  typeName,
  wmdTypes,
  onBack,
  onEdit, // Nhận hàm sửa từ DocumentsPage
}: Props) {
  const location = useLocation();
  const navigate = useNavigate();
  const uploadPath = `/documents/${document.id}/files/new`;
  const showUpload = location.pathname === uploadPath;
  const [files, setFiles] = useState<DocumentFile[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);

  useEffect(() => {
    const controller = new AbortController();

    async function loadFiles() {
      setLoading(true);
      setError("");

      try {
        const response = await apiFetch(`/api/documents/${document.id}/files`, {
          signal: controller.signal,
        });

        if (!response.ok) {
          const message =
            response.headers.get("content-type")?.split(";")[0].trim() ===
            "text/plain"
              ? (await response.text()).trim()
              : "";
          throw new Error(message || "Không thể tải danh sách file");
        }

        const data: unknown = await response.json();

        if (!Array.isArray(data)) {
          throw new Error("Dữ liệu API không hợp lệ");
        }

        if (!controller.signal.aborted) {
          setFiles(data as DocumentFile[]);
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
        }
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }

    void loadFiles();
    return () => controller.abort();
  }, [document.id, refreshKey]);

  function uploaded() {
    navigate(`/documents/${document.id}`, { replace: true });
    setNotice("Tải file lên thành công.");
    setRefreshKey((key) => key + 1);
  }

  const [deletingId, setDeletingId] = useState<number | null>(null);

  async function deleteFile(file: DocumentFile) {
    const confirmed = window.confirm(
      `Xóa file "${file.original_name}"?\n` +
        "File sẽ được đánh dấu đã xóa và không còn xem hoặc tải xuống được.",
    );

    if (!confirmed) return;

    setDeletingId(file.id);
    setError("");
    setNotice("");

    try {
      const response = await apiFetch(`/api/files/${file.id}`, {
        method: "DELETE",
      });

      if (!response.ok) {
        const message =
          response.headers.get("content-type")?.split(";")[0].trim() ===
          "text/plain"
            ? (await response.text()).trim()
            : "";
        throw new Error(message || "Xóa file thất bại");
      }

      setNotice("Xóa file thành công.");
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setDeletingId(null);
    }
  }

  // Xem hoặc tải file có xác thực JWT
  async function handleFileAction(
    file: DocumentFile,
    action: "view" | "download",
  ) {
    setError("");

    const previewTab =
      action === "view" ? window.open("about:blank", "_blank") : null;

    if (action === "view" && !previewTab) {
      setError("Trình duyệt đã chặn mở tab mới");
      return;
    }

    if (previewTab) {
      previewTab.opener = null;
    }

    try {
      const response = await apiFetch(`/api/files/${file.id}/${action}`);

      if (!response.ok) {
        throw new Error(
          action === "view" ? "Không thể xem file" : "Không thể tải file",
        );
      }

      const blob = await response.blob();
      const fileURL = URL.createObjectURL(blob);

      if (action === "view") {
        if (previewTab) {
          previewTab.location.href = fileURL;
        }
      } else {
        const link = window.document.createElement("a");

        link.href = fileURL;
        link.download = file.original_name;

        window.document.body.appendChild(link);
        link.click();
        link.remove();
      }

      setTimeout(
        () => {
          URL.revokeObjectURL(fileURL);
        },
        action === "view" ? 300000 : 60000,
      );
    } catch (err) {
      previewTab?.close();

      setError(err instanceof Error ? err.message : "Không thể xử lý file");
    }
  }

  return (
    <section className="content-card">
      <button type="button" className="table-action" onClick={onBack}>
        ← Quay lại danh sách
      </button>

      <div className="types-header">
        <div>
          <h2>{document.title}</h2>
          <p className="record-count">Mã tài liệu: #{document.id}</p>
        </div>

        {/* Mở popup chỉnh sửa thông tin và đính kèm file */}
        <button type="button" className="table-action" onClick={onEdit}>
          Sửa thông tin
        </button>
      </div>

      <div className="detail-info">
        <p>
          <strong>Loại tài liệu:</strong> {typeName}
        </p>
        <p>
          <strong>Mô tả:</strong> {document.description || "Chưa có mô tả"}
        </p>

        <div style={{ marginTop: 12 }}>
          <strong>Loại VKHDHL liên quan:</strong>

          {(document.wmd_type_ids ?? []).length === 0 ? (
            <p className="record-count">Chưa liên kết loại VKHDHL nào.</p>
          ) : (
            <ul style={{ marginTop: 8, paddingLeft: 24 }}>
              {(document.wmd_type_ids ?? []).map((typeID) => {
                const relatedType = wmdTypes.find((item) => item.id === typeID);

                return (
                  <li key={typeID}>
                    {relatedType
                      ? `${relatedType.name} (${relatedType.code})`
                      : `Loại #${typeID} (không có trong danh sách)`}
                    {relatedType && !relatedType.is_active && (
                      <span style={{ color: "#b45309" }}>
                        {" "}
                        — Đã ngừng sử dụng
                      </span>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      </div>

      <div className="types-header">
        <div>
          <h2>File đính kèm</h2>
          <p>Tổng số: {files.length} file đang sử dụng</p>
        </div>

        <button
          type="button"
          className="refresh-btn"
          onClick={() => navigate(uploadPath)}
        >
          + Thêm file
        </button>
      </div>

      {loading && <p>Đang tải danh sách file...</p>}
      {error && <p className="error-message">{error}</p>}
      {notice && (
        <p className="success-message" role="status">
          {notice}
        </p>
      )}

      {!loading && !error && (
        <>
          {files.length === 0 && (
            <p className="empty-message">Tài liệu này chưa có file đính kèm.</p>
          )}

          <div className="table-scroll">
            <table className="document-types-table">
              <thead>
                <tr>
                  <th>ID</th>
                  <th>Tên file</th>
                  <th>Dung lượng</th>
                  <th>Thao tác</th>
                </tr>
              </thead>

              <tbody>
                {files.map((file) => (
                  <tr key={file.id}>
                    <td>{file.id}</td>

                    <td>{file.original_name}</td>

                    <td>{(file.size_bytes / 1024).toFixed(1)} KB</td>

                    <td>
                      <div className="file-actions">
                        {[
                          "application/pdf",
                          "image/png",
                          "image/jpeg",
                        ].includes(file.mime_type) && (
                          <button
                            type="button"
                            className="table-action"
                            onClick={() => void handleFileAction(file, "view")}
                          >
                            Xem
                          </button>
                        )}

                        <button
                          type="button"
                          className="table-action"
                          onClick={() =>
                            void handleFileAction(file, "download")
                          }
                        >
                          Tải xuống
                        </button>
                        <button
                          type="button"
                          className="delete-file-btn"
                          disabled={deletingId !== null}
                          onClick={() => void deleteFile(file)}
                        >
                          {deletingId === file.id ? "Đang xóa..." : "Xóa"}
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}

      {showUpload && (
        <FileUploadModal
          documentId={document.id}
          onClose={() => navigate(`/documents/${document.id}`, { replace: true })}
          onUploaded={uploaded}
        />
      )}
    </section>
  );
}
