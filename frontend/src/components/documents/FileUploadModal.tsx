import { useState } from "react";
import type { FormEvent } from "react";
import { apiFetch } from "../../apiFetch";

type Props = {
  documentId: number;
  onClose: () => void;
  onUploaded: () => void;
};

export default function FileUploadModal({
  documentId,
  onClose,
  onUploaded,
}: Props) {
  const [file, setFile] = useState<File | null>(null);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  async function handleUpload(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving) return;

    setError("");

    // FormData dùng để gửi file thực, không phải JSON.
    const formData = new FormData();
    if (file) formData.append("file", file);

    setSaving(true);

    try {
      const response = await apiFetch(`/api/documents/${documentId}/files`, {
        method: "POST",
        body: formData,
      });

      if (!response.ok) {
        const message =
          response.headers.get("content-type")?.split(";")[0].trim() ===
          "text/plain"
            ? (await response.text()).trim()
            : "";
        throw new Error(message || "Tải file thất bại");
      }

      onUploaded();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="modal-overlay">
      <form
        className="entry-form"
        role="dialog"
        aria-modal="true"
        aria-label="Thêm file đính kèm"
        onSubmit={(event) => void handleUpload(event)}
      >
        <h3>Thêm file đính kèm</h3>

        <label htmlFor="document-file">Chọn file *</label>

        <input
          id="document-file"
          type="file"
          accept=".pdf,.docx,.xlsx,.png,.jpg,.jpeg"
          disabled={saving}
          onChange={(event) => setFile(event.target.files?.[0] ?? null)}
        />

        {file && (
          <p className="record-count">
            Đã chọn: <strong>{file.name}</strong>
          </p>
        )}

        <p className="record-count">
          PDF, Word, Excel, PNG, JPG · Tối đa 10 MB/file
        </p>

        {error && (
          <p className="error-message" role="alert">
            {error}
          </p>
        )}

        <div className="form-actions">
          <button
            type="button"
            className="refresh-btn secondary-btn"
            disabled={saving}
            onClick={onClose}
          >
            Hủy
          </button>

          <button type="submit" className="refresh-btn" disabled={saving}>
            {saving ? "Đang tải lên..." : "Tải lên"}
          </button>
        </div>
      </form>
    </div>
  );
}
