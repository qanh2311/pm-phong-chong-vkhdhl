import { useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { apiErrorMessage } from "../../../apiError";
import { apiFetch } from "../../../apiFetch";
import LegalDocumentFileUploadModal from "./LegalDocumentFileUploadModal";

type LegalDocumentFile = {
  id: number;
  legal_document_id: number;
  original_name: string;
  mime_type: string;
  size_bytes: number;
  status: string;
  created_at: string;
};

type Props = {
  legalDocumentId: number;
};

function formatFileSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

function formatDate(value: string) {
  return new Date(value).toLocaleDateString("vi-VN");
}

function getFileIcon(mimeType: string) {
  if (mimeType === "application/pdf") return "📕";
  if (mimeType.includes("spreadsheet")) return "📊";
  if (mimeType.includes("wordprocessing")) return "📝";
  if (mimeType.startsWith("image/")) return "🖼️";
  return "📄";
}

export default function LegalDocumentFiles({ legalDocumentId }: Props) {
  const location = useLocation();
  const navigate = useNavigate();
  const uploadPath = `/legal-documents/${legalDocumentId}/files/new`;
  const showUpload = location.pathname === uploadPath;

  const [files, setFiles] = useState<LegalDocumentFile[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [actionError, setActionError] = useState("");
  const [notice, setNotice] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);
  const [deletingId, setDeletingId] = useState<number | null>(null);

  useEffect(() => {
    const controller = new AbortController();

    async function loadFiles() {
      setLoading(true);
      setLoadError("");

      try {
        const response = await apiFetch(
          `/api/legal-documents/${legalDocumentId}/files`,
          { signal: controller.signal },
        );

        if (!response.ok) {
          throw new Error(
            await apiErrorMessage(response, "Không thể tải danh sách file."),
          );
        }

        const data: unknown = await response.json();

        if (!Array.isArray(data)) {
          throw new Error("Dữ liệu file không hợp lệ.");
        }

        if (!controller.signal.aborted) {
          setFiles(data as LegalDocumentFile[]);
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setLoadError(err instanceof Error ? err.message : "Có lỗi xảy ra.");
        }
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }

    void loadFiles();
    return () => controller.abort();
  }, [legalDocumentId, refreshKey]);

  function handleUploaded() {
    navigate(`/legal-documents/${legalDocumentId}`, { replace: true });
    setActionError("");
    setNotice("Tải file lên thành công.");
    setRefreshKey((key) => key + 1);
  }

  async function deleteFile(file: LegalDocumentFile) {
    if (
      !window.confirm(
        `Bạn có chắc muốn xóa file "${file.original_name}" không?`,
      )
    )
      return;

    setDeletingId(file.id);
    setActionError("");
    setNotice("");

    try {
      const response = await apiFetch(`/api/legal-document-files/${file.id}`, {
        method: "DELETE",
      });

      if (!response.ok) {
        throw new Error(await apiErrorMessage(response, "Xóa file thất bại."));
      }

      setNotice(`Đã xóa file "${file.original_name}".`);
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setActionError(err instanceof Error ? err.message : "Có lỗi xảy ra.");
    } finally {
      setDeletingId(null);
    }
  }

  async function handleFileAction(
    file: LegalDocumentFile,
    action: "view" | "download",
  ) {
    setActionError("");

    const previewTab =
      action === "view" ? window.open("about:blank", "_blank") : null;

    if (action === "view" && !previewTab) {
      setActionError("Trình duyệt đã chặn mở tab mới.");
      return;
    }

    if (previewTab) previewTab.opener = null;

    try {
      const response = await apiFetch(
        `/api/legal-document-files/${file.id}/${action}`,
      );

      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(
            response,
            action === "view" ? "Không thể xem file." : "Không thể tải file.",
          ),
        );
      }

      const blob = await response.blob();
      const fileURL = URL.createObjectURL(blob);

      if (action === "view") {
        if (previewTab) previewTab.location.href = fileURL;
      } else {
        const link = document.createElement("a");
        link.href = fileURL;
        link.download = file.original_name;
        document.body.appendChild(link);
        link.click();
        link.remove();
      }

      window.setTimeout(
        () => URL.revokeObjectURL(fileURL),
        action === "view" ? 300000 : 60000,
      );
    } catch (err) {
      previewTab?.close();
      setActionError(
        err instanceof Error ? err.message : "Không thể xử lý file.",
      );
    }
  }

  return (
    <section className="legal-document-files">
      <div className="types-header">
        <div>
          <h3>File đính kèm</h3>
          <p>Tổng số: {files.length} file đang sử dụng</p>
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
            disabled={loading}
            onClick={() => navigate(uploadPath)}
          >
            + Thêm file
          </button>
        </div>
      </div>

      {notice && (
        <p className="success-message" role="status">
          {notice}
        </p>
      )}

      {(loadError || actionError) && (
        <p className="error-message" role="alert">
          {loadError || actionError}
        </p>
      )}

      {loading && <p>Đang tải danh sách file...</p>}

      {!loading && !loadError && (
        <>
          {files.length === 0 ? (
            <p className="empty-message">
              Văn bản pháp lý này chưa có file đính kèm.
            </p>
          ) : (
            <div className="table-scroll responsive-cards">
              <table className="document-types-table">
                <thead>
                  <tr>
                    <th>STT</th>
                    <th>Tên file</th>
                    <th>Dung lượng</th>
                    <th>Ngày tải lên</th>
                    <th>Thao tác</th>
                  </tr>
                </thead>

                <tbody>
                  {files.map((file, index) => (
                    <tr key={file.id}>
                      <td data-label="STT">{index + 1}</td>
                      <td data-label="Tên file">
                        {getFileIcon(file.mime_type)} {file.original_name}
                      </td>
                      <td data-label="Dung lượng">
                        {formatFileSize(file.size_bytes)}
                      </td>
                      <td data-label="Ngày tải lên">
                        {formatDate(file.created_at)}
                      </td>
                      <td data-label="Thao tác">
                        <div className="file-actions">
                          {[
                            "application/pdf",
                            "image/png",
                            "image/jpeg",
                          ].includes(file.mime_type) && (
                            <button
                              type="button"
                              className="table-action"
                              onClick={() =>
                                void handleFileAction(file, "view")
                              }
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
          )}
        </>
      )}

      {showUpload && (
        <LegalDocumentFileUploadModal
          legalDocumentId={legalDocumentId}
          onClose={() =>
            navigate(`/legal-documents/${legalDocumentId}`, { replace: true })
          }
          onUploaded={handleUploaded}
        />
      )}
    </section>
  );
}
