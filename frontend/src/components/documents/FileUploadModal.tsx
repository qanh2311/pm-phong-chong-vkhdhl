import { useState } from "react";
import type { FormEvent } from "react";

type Props = {
  documentId: number;
  onClose: () => void;
  onUploaded: () => void;
};

const MAX_SIZE = 10 * 1024 * 1024;
const ALLOWED = [".pdf", ".docx", ".xlsx", ".png", ".jpg", ".jpeg"];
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

    if (!file) {
      setError("Vui lòng chọn file.");
      return;
    }

    const ext = file.name.slice(file.name.lastIndexOf(".")).toLowerCase();

    if (!ALLOWED.includes(ext)) {
      setError("Chỉ chấp nhận PDF, PNG và JPG.");
      return;
    }

    if (file.size === 0 || file.size > MAX_SIZE) {
      setError("File phải lớn hơn 0 và không vượt quá 10 MB.");
      return;
    }

    // FormData dùng để gửi file thực, không phải JSON.
    const formData = new FormData();
    formData.append("file", file);

    setSaving(true);

    try {
      const response = await fetch(`/api/documents/${documentId}/files`, {
        method: "POST",
        body: formData,
      });

      if (!response.ok) {
        throw new Error((await response.text()).trim() || "Tải file thất bại");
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
