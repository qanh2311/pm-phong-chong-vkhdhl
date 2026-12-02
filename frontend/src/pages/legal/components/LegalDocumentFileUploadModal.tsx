import { useState } from "react";
import type { FormEvent } from "react";
import { apiErrorMessage } from "../../../apiError";
import { apiFetch } from "../../../apiFetch";

type Props = {
  legalDocumentId: number;
  onClose: () => void;
  onUploaded: () => void;
};

const MAX_FILE_SIZE = 10 * 1024 * 1024;

const ALLOWED_EXTENSIONS = [".pdf", ".docx", ".xlsx", ".png", ".jpg", ".jpeg"];

export default function LegalDocumentFileUploadModal({
  legalDocumentId,
  onClose,
  onUploaded,
}: Props) {
  const [file, setFile] = useState<File | null>(null);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  function handleFileChange(selectedFile: File | null) {
    setError("");

    if (!selectedFile) {
      setFile(null);
      return;
    }

    const extension = selectedFile.name
      .slice(selectedFile.name.lastIndexOf("."))
      .toLowerCase();

    if (!ALLOWED_EXTENSIONS.includes(extension)) {
      setError("Định dạng file không được hỗ trợ.");
      setFile(null);
      return;
    }

    if (selectedFile.size > MAX_FILE_SIZE) {
      setError("Dung lượng file không được vượt quá 10 MB.");
      setFile(null);
      return;
    }

    setFile(selectedFile);
  }

  async function handleUpload(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (saving || !file) {
      if (!file) setError("Vui lòng chọn file cần tải lên.");
      return;
    }

    setSaving(true);
    setError("");

    const formData = new FormData();
    formData.append("file", file);

    try {
      const response = await apiFetch(
        `/api/legal-documents/${legalDocumentId}/files`,
        {
          method: "POST",
          body: formData,
        },
      );

      if (!response.ok) {
        throw new Error(
          await apiErrorMessage(response, "Tải file lên thất bại."),
        );
      }

      onUploaded();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Đã xảy ra lỗi khi tải file.",
      );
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
        aria-label="Upload file văn bản pháp lý"
        onSubmit={(event) => void handleUpload(event)}
      >
        <h3>Upload file văn bản pháp lý</h3>

        <label htmlFor="legal-document-file">
          Chọn file <span className="required">*</span>
        </label>

        <input
          id="legal-document-file"
          type="file"
          accept={ALLOWED_EXTENSIONS.join(",")}
          disabled={saving}
          onChange={(event) =>
            handleFileChange(event.target.files?.[0] ?? null)
          }
        />

        {file && (
          <div className="record-count">
            <p>
              <strong>Tên file:</strong> {file.name}
            </p>
            <p>
              <strong>Dung lượng:</strong>{" "}
              {(file.size / (1024 * 1024)).toFixed(2)} MB
            </p>
          </div>
        )}

        <p className="record-count">
          Hỗ trợ PDF, DOCX, XLSX, PNG, JPG. Tối đa 10 MB.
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

          <button
            type="submit"
            className="refresh-btn"
            disabled={saving || !file}
          >
            {saving ? "Đang tải lên..." : "Upload"}
          </button>
        </div>
      </form>
    </div>
  );
}
