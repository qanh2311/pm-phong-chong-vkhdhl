import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import DocumentDetailPage from "./DocumentDetailPage";
import { apiFetch } from "../../apiFetch";
import { isPaginatedResult } from "../../apiPagination";
import PaginationControls from "../../components/common/PaginationControls";


// ==========================================
// 1. KIỂU DỮ LIỆU TỪ API
// ==========================================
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
  wmd_type_ids: number[];
};

type WMDType = {
  id: number;
  code: string;
  name: string;
  is_active: boolean;
};

// Thông tin file đã lưu trên server; dùng để hiển thị trong form Sửa.
// Cùng cấu trúc dữ liệu với API GET /api/documents/{id}/files.
type ExistingDocumentFile = {
  id: number;
  document_id: number;
  original_name: string;
  mime_type: string;
  size_bytes: number;
  status: string;
  created_at: string;
};

type FormMode = "create" | "edit";

export default function DocumentsPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const { id: routeId } = useParams<{ id: string }>();
  // ==========================================
  // 2. STATE: DANH SÁCH, THÔNG BÁO, ĐIỀU HƯỚNG
  // ==========================================
  const [documents, setDocuments] = useState<Document[]>([]);
  const [types, setTypes] = useState<DocumentType[]>([]);
  const [wmdTypes, setWmdTypes] = useState<WMDType[]>([]);
  const [wmdTypesLoading, setWmdTypesLoading] = useState(true);
  const [wmdTypesError, setWmdTypesError] = useState("");
  const [selectedWMDTypeIDs, setSelectedWMDTypeIDs] = useState<number[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedFilterTypeId, setSelectedFilterTypeId] = useState("");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [totalRecords, setTotalRecords] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [detailVersion, setDetailVersion] = useState(0);

  // ==========================================
  // 3. STATE: MỘT FORM CHUNG CHO THÊM VÀ SỬA
  // ==========================================
  const [typeId, setTypeId] = useState("");
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [filesToUpload, setFilesToUpload] = useState<File[]>([]);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");

  // File cũ lấy từ server: KHÁC với filesToUpload (file mới chọn từ máy).
  const [existingFiles, setExistingFiles] = useState<ExistingDocumentFile[]>(
    [],
  );
  const [loadingExistingFiles, setLoadingExistingFiles] = useState(false);
  const [existingFilesError, setExistingFilesError] = useState("");
  const [deletingFileId, setDeletingFileId] = useState<number | null>(null);
  const [fileActionError, setFileActionError] = useState("");
  const [fileActionNotice, setFileActionNotice] = useState("");

  // Nếu thông tin đã lưu nhưng upload lỗi, lần sau chỉ upload file còn lại.
  // Tránh tạo lại hồ sơ khi retry.
  const [metadataSaved, setMetadataSaved] = useState(false);
  const [metadataDocumentId, setMetadataDocumentId] = useState<number | null>(
    null,
  );
  // Lưu ID tài liệu đang được xóa.
  const [deletingId, setDeletingId] = useState<number | null>(null);

  const isCreateRoute = location.pathname === "/documents/new";
  const isEditRoute = location.pathname.endsWith("/edit");
  const isDetailRoute =
    routeId !== undefined && !isEditRoute && !isCreateRoute;
  const parsedRouteId = routeId === undefined ? NaN : Number(routeId);
  const isValidRouteId =
    routeId !== undefined &&
    /^\d+$/.test(routeId) &&
    Number.isSafeInteger(parsedRouteId) &&
    parsedRouteId > 0;
  const routeDocument = isValidRouteId
    ? documents.find((item) => item.id === parsedRouteId)
    : undefined;
  const formMode: FormMode | null = isCreateRoute
    ? "create"
    : isEditRoute && routeDocument
      ? "edit"
      : null;
  const formOpen = formMode !== null;
  const editingId = formMode === "edit" ? routeDocument?.id ?? null : null;
  const selectedDocument = isDetailRoute ? routeDocument ?? null : null;
  const routeMessage =
    routeId === undefined
      ? ""
      : !isValidRouteId
        ? "ID tài liệu không hợp lệ. ID phải là số nguyên dương."
        : !loading && !error && !routeDocument
          ? "Không tìm thấy tài liệu với ID này."
          : "";

  // ==========================================
  // 4. GET: TẢI DANH SÁCH TÀI LIỆU VÀ LOẠI TÀI LIỆU
  // ==========================================
  useEffect(() => {
    const controller = new AbortController();

    async function load() {
      setLoading(true);
      setError("");

      try {
        const params = new URLSearchParams();
        const query = searchQuery.trim();
        if (query) params.set("q", query);
        if (selectedFilterTypeId) {
          params.set("type_id", selectedFilterTypeId);
        }
        params.set("page", String(page));
        params.set("page_size", String(pageSize));
        const queryString = params.toString();
        const [documentsResponse, typesResponse] = await Promise.all([
          apiFetch(`/api/documents${queryString ? `?${queryString}` : ""}`, {
            signal: controller.signal,
          }),
          apiFetch("/api/document-types?reference=true", { signal: controller.signal }),
        ]);

        if (!documentsResponse.ok) {
          const message =
            documentsResponse.headers
              .get("content-type")
              ?.split(";")[0]
              .trim() === "text/plain"
              ? (await documentsResponse.text()).trim()
              : "";
          throw new Error(message || "Không thể tải danh sách tài liệu.");
        }
        if (!typesResponse.ok) {
          const message =
            typesResponse.headers.get("content-type")?.split(";")[0].trim() ===
            "text/plain"
              ? (await typesResponse.text()).trim()
              : "";
          throw new Error(message || "Không thể tải danh sách loại tài liệu.");
        }

        const [documentData, typeData]: [unknown, unknown] = await Promise.all([
          documentsResponse.json(),
          typesResponse.json(),
        ]);

        if (
          !isPaginatedResult(documentData, (item): item is Document =>
            typeof item === "object" && item !== null &&
            "id" in item && typeof item.id === "number" &&
            "document_type_id" in item && typeof item.document_type_id === "number" &&
            "title" in item && typeof item.title === "string" &&
            "wmd_type_ids" in item && Array.isArray(item.wmd_type_ids)
          ) ||
          !Array.isArray(typeData)
        ) {
          throw new Error("Dữ liệu API không hợp lệ.");
        }

        if (!controller.signal.aborted) {
          setDocuments(documentData.data);
          setTotalRecords(documentData.pagination.total_records);
          setTotalPages(documentData.pagination.total_pages);
          setTypes(typeData as DocumentType[]);
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setError(err instanceof Error ? err.message : "Có lỗi xảy ra.");
        }
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }

    const timer = window.setTimeout(() => void load(), 300);
    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [refreshKey, searchQuery, selectedFilterTypeId, page, pageSize]);

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect -- Pending upload state belongs to the current URL.
    setMetadataSaved(false);
    setMetadataDocumentId(null);
  }, [location.pathname]);

  useEffect(() => {
    if (isCreateRoute) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- The URL selects the active form.
      setTypeId("");
      setTitle("");
      setDescription("");
      setSelectedWMDTypeIDs([]);
      setFilesToUpload([]);
      setExistingFiles([]);
      setExistingFilesError("");
      setFileActionError("");
      setFileActionNotice("");
      setFormError("");
      setNotice("");
    }
  }, [isCreateRoute, location.pathname]);

  useEffect(() => {
    if (isEditRoute && routeDocument && !metadataSaved) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- The URL selects the document being edited.
      setTypeId(String(routeDocument.document_type_id));
      setTitle(routeDocument.title);
      setDescription(routeDocument.description ?? "");
      setSelectedWMDTypeIDs(routeDocument.wmd_type_ids ?? []);
      setFilesToUpload([]);
      setExistingFiles([]);
      setExistingFilesError("");
      setFileActionError("");
      setFileActionNotice("");
      setFormError("");
      setNotice("");
    }
  }, [isEditRoute, location.pathname, metadataSaved, routeDocument]);

  // ==========================================
  // 5. GET: NẠP FILE ĐÃ ĐÍNH KÈM KHI MỞ FORM SỬA
  // ==========================================
  useEffect(() => {
    // Form Thêm không có ID hồ sơ, nên chưa có file cũ để nạp.
    if (!formOpen || formMode !== "edit" || editingId === null) return;

    const controller = new AbortController();

    async function loadExistingFiles(documentId: number) {
      setLoadingExistingFiles(true);
      setExistingFilesError("");

      try {
        const response = await apiFetch(`/api/documents/${documentId}/files`, {
          signal: controller.signal,
        });

        if (!response.ok) {
          const message =
            response.headers.get("content-type")?.split(";")[0].trim() ===
            "text/plain"
              ? (await response.text()).trim()
              : "";
          throw new Error(
            message || "Không thể lấy danh sách file đã đính kèm.",
          );
        }

        const data: unknown = await response.json();
        if (!Array.isArray(data)) {
          throw new Error("Dữ liệu danh sách file không hợp lệ.");
        }

        if (!controller.signal.aborted) {
          setExistingFiles(data as ExistingDocumentFile[]);
        }
      } catch (err) {
        // Nếu đã đóng popup hoặc chuyển tài liệu, không hiển thị lỗi cũ.
        if (!controller.signal.aborted) {
          setExistingFilesError(
            err instanceof Error ? err.message : "Không thể tải file cũ.",
          );
        }
      } finally {
        if (!controller.signal.aborted) setLoadingExistingFiles(false);
      }
    }

    void loadExistingFiles(editingId);
    return () => controller.abort();
  }, [formOpen, formMode, editingId]);

  // GET - Lấy danh sách loại VKHDHL.
  useEffect(() => {
    const controller = new AbortController();

    async function loadWMDTypes() {
      setWmdTypesLoading(true);
      setWmdTypesError("");

      try {
        const response = await apiFetch("/api/wmd-types?reference=true", {
          signal: controller.signal,
        });

        if (!response.ok) {
          throw new Error("Không thể tải danh sách loại VKHDHL");
        }

        const data: unknown = await response.json();

        if (data !== null && !Array.isArray(data)) {
          throw new Error("Dữ liệu loại VKHDHL không hợp lệ");
        }

        if (!controller.signal.aborted) {
          setWmdTypes((data ?? []) as WMDType[]);
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setWmdTypesError(
            err instanceof Error
              ? err.message
              : "Không thể tải danh sách loại VKHDHL",
          );
        }
      } finally {
        if (!controller.signal.aborted) {
          setWmdTypesLoading(false);
        }
      }
    }

    void loadWMDTypes();

    return () => controller.abort();
  }, [refreshKey]);

  // ==========================================
  // 6. MỞ / ĐÓNG FORM THÊM VÀ SỬA
  // ==========================================
  function openCreate() {
    navigate("/documents/new");
  }

  function openEdit(item: Document) {
    navigate(`/documents/${item.id}/edit`);
  }

  function toggleWMDType(typeID: number) {
    setSelectedWMDTypeIDs((current) =>
      current.includes(typeID)
        ? current.filter((id) => id !== typeID)
        : [...current, typeID],
    );
  }

  function closeForm() {
    if (saving || deletingFileId !== null) return;

    if (metadataSaved && filesToUpload.length > 0) {
      const shouldClose = window.confirm(
        "Thông tin tài liệu đã lưu, nhưng còn file chưa tải lên. Đóng form sẽ bỏ qua các file còn lại. Bạn có muốn đóng?",
      );
      if (!shouldClose) return;
    }

    navigate("/documents", { replace: true });
    setMetadataSaved(false);
    setMetadataDocumentId(null);
    setFilesToUpload([]);
    setFormError("");
  }

  // ==========================================
  // 7. XÓA FILE CŨ NGAY TRONG POPUP SỬA
  // ==========================================
  async function deleteExistingFile(file: ExistingDocumentFile) {
    if (saving || deletingFileId !== null) return;

    const confirmed = window.confirm(
      `Xóa file "${file.original_name}"?\n` +
        "File sẽ được đánh dấu đã xóa và không còn xem hoặc tải xuống được.",
    );
    if (!confirmed) return;

    setDeletingFileId(file.id);
    setFileActionError("");
    setFileActionNotice("");

    try {
      // Tận dụng API DELETE đã có ở trang Chi tiết.
      const response = await apiFetch(`/api/files/${file.id}`, {
        method: "DELETE",
      });

      if (!response.ok) {
        const detail =
          response.headers.get("content-type")?.split(";")[0].trim() ===
          "text/plain"
            ? (await response.text()).trim()
            : "";
        throw new Error(detail || "Không thể xóa file đính kèm.");
      }

      // Bỏ file khỏi popup và làm mới file ở trang Chi tiết (nếu đang mở).
      setExistingFiles((current) =>
        current.filter((item) => item.id !== file.id),
      );
      setDetailVersion((value) => value + 1);
      setFileActionNotice(`Đã xóa file "${file.original_name}".`);
    } catch (err) {
      setFileActionError(
        err instanceof Error ? err.message : "Xóa file thất bại.",
      );
    } finally {
      setDeletingFileId(null);
    }
  }

  // Chọn file từ máy nhiều lần mà không làm mất các file đã chọn trước đó.
  function addFiles(newFiles: File[]) {
    setFilesToUpload((current) => {
      const result = [...current];
      for (const file of newFiles) {
        const alreadyAdded = result.some(
          (item) =>
            item.name === file.name &&
            item.size === file.size &&
            item.lastModified === file.lastModified,
        );
        if (!alreadyAdded) result.push(file);
      }
      return result;
    });
  }

  // ==========================================
  // 8. POST / PUT: LƯU THÔNG TIN, SAU ĐÓ UPLOAD FILE
  // ==========================================
  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving) return;

    setFormError("");

    // Tránh gửi mảng rỗng khi danh sách VKHDHL chưa tải xong.
    if (!metadataSaved && (wmdTypesLoading || wmdTypesError)) {
      setFormError(
        wmdTypesError || "Đang tải danh sách loại VKHDHL, vui lòng thử lại",
      );
      return;
    }

    const cleanTitle = title.trim();
    const cleanDescription = description.trim();
    const selectedTypeId = Number(typeId);

    setSaving(true);

    try {
      let documentId = editingId ?? metadataDocumentId;

      // A. Lưu thông tin tài liệu MỘT LẦN.
      // Nếu đã lưu và đang thử upload lại thì không POST/PUT thêm lần nữa.
      if (!metadataSaved) {
        const editing = formMode === "edit";
        const response = await apiFetch(
          editing ? `/api/documents/${editingId}` : "/api/documents",
          {
            method: editing ? "PUT" : "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              document_type_id: selectedTypeId,
              title: cleanTitle,
              description: cleanDescription,
              wmd_type_ids: selectedWMDTypeIDs,
            }),
          },
        );

        if (!response.ok) {
          const message =
            response.headers.get("content-type")?.split(";")[0].trim() ===
            "text/plain"
              ? (await response.text()).trim()
              : "";
          throw new Error(message || "Lưu tài liệu thất bại.");
        }

        const saved: Document = await response.json();
        documentId = saved.id;
        setMetadataDocumentId(saved.id);
        setMetadataSaved(true);

        // Cập nhật dữ liệu hiện trên màn hình, kể cả đang mở trang Chi tiết.
        setDocuments((current) => {
          const found = current.some((item) => item.id === saved.id);
          return found
            ? current.map((item) => (item.id === saved.id ? saved : item))
            : [saved, ...current];
        });
        setRefreshKey((value) => value + 1);
      }

      if (documentId === null) {
        throw new Error("Không xác định được ID tài liệu để upload.");
      }

      // B. Upload LẦN LƯỢT từng file bằng multipart/form-data.
      // File nào đã upload thành công sẽ được bỏ khỏi danh sách chờ.
      for (const file of filesToUpload) {
        const data = new FormData();
        data.append("file", file);

        let uploadResponse: Response;
        try {
          uploadResponse = await apiFetch(`/api/documents/${documentId}/files`, {
            method: "POST",
            body: data,
          });
        } catch {
          throw new Error(
            `Không xác nhận được kết quả upload "${file.name}". ` +
              "Hãy kiểm tra danh sách file trong Chi tiết trước khi thử lại để tránh trùng file.",
          );
        }

        if (!uploadResponse.ok) {
          const message =
            uploadResponse.headers.get("content-type")?.split(";")[0].trim() ===
            "text/plain"
              ? (await uploadResponse.text()).trim()
              : "";
          throw new Error(message || `Upload "${file.name}" thất bại.`);
        }

        setFilesToUpload((current) => current.filter((item) => item !== file));
      }

      // C. Đã hoàn thành cả lưu hồ sơ lẫn upload các file.
      navigate("/documents", { replace: true });
      setMetadataSaved(false);
      setMetadataDocumentId(null);
      setFilesToUpload([]);
      setDetailVersion((value) => value + 1); // Tải lại file tại trang Chi tiết.
      setNotice(
        formMode === "edit"
          ? "Cập nhật tài liệu thành công."
          : "Thêm tài liệu thành công.",
      );
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra.");
      setDetailVersion((value) => value + 1);
    } finally {
      setSaving(false);
    }
  }

  // ==========================================
  // DELETE: XÓA TÀI LIỆU KỸ THUẬT
  // Chỉ xóa tài liệu không còn file đính kèm.
  // ==========================================

  async function deleteDocument(item: Document) {
    // 1. Yêu cầu người dùng xác nhận.
    const confirmed = window.confirm(
      `Bạn có chắc muốn xóa tài liệu "${item.title}"?\n` +
        "Các file đính kèm và liên kết sẽ được giữ lại.",
    );

    if (!confirmed) return;

    // 2. Bắt đầu trạng thái xóa.
    setDeletingId(item.id);
    setError("");
    setNotice("");

    try {
      // 3. Gửi yêu cầu DELETE đến Go Backend.
      const response = await apiFetch(`/api/documents/${item.id}`, {
        method: "DELETE",
      });

      // 4. Backend giữ nguyên các file đính kèm khi soft-delete tài liệu.
      if (!response.ok) {
        const message =
          response.headers.get("content-type")?.split(";")[0].trim() ===
          "text/plain"
            ? (await response.text()).trim()
            : "";

        throw new Error(message || "Không thể xóa tài liệu");
      }

      // 5. Thông báo xóa thành công.
      setNotice("Xóa tài liệu thành công.");

      // 6. Cập nhật lại danh sách.
      setRefreshKey((key) => key + 1);
    } catch (err) {
      // 7. Hiển thị lỗi nếu xóa thất bại.
      setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      // 8. Kết thúc trạng thái xóa.
      setDeletingId(null);
    }
  }

  // ==========================================
  // 9. POPUP DÙNG CHUNG CHO THÊM / SỬA
  // ==========================================
  const typeName = (id: number) =>
    types.find((item) => item.id === id)?.name ?? `Loại #${id}`;

  const formModal = formOpen ? (
    <div className="modal-overlay">
      <form className="entry-form" onSubmit={(event) => void save(event)}>
        <h3>
          {formMode === "create"
            ? "Thêm tài liệu kỹ thuật"
            : "Sửa tài liệu kỹ thuật"}
        </h3>

        <label htmlFor="document-type">Loại tài liệu *</label>
        <select
          id="document-type"
          value={typeId}
          disabled={saving || metadataSaved}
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
          disabled={saving || metadataSaved}
          onChange={(event) => setTitle(event.target.value)}
        />

        <label htmlFor="document-description">Mô tả</label>
        <textarea
          id="document-description"
          rows={3}
          value={description}
          disabled={saving || metadataSaved}
          onChange={(event) => setDescription(event.target.value)}
        />

        {/* CÁC LOẠI VKHDHL LIÊN QUAN */}
        <fieldset
          style={{
            border: "1px solid #c9d4c4",
            borderRadius: 8,
            padding: 12,
            margin: "12px 0",
            minWidth: 0,
          }}
        >
          <legend style={{ fontWeight: 600, padding: "0 6px" }}>
            Loại VKHDHL liên quan
          </legend>

          {wmdTypesLoading && (
            <p className="record-count">Đang tải danh sách...</p>
          )}
          {routeMessage && (
            <div>
              <p className="error-message" role="alert">
                {routeMessage}
              </p>
              <button
                type="button"
                className="refresh-btn secondary-btn"
                onClick={() => navigate("/documents", { replace: true })}
              >
                Quay về danh sách
              </button>
            </div>
          )}

          {wmdTypesError && (
            <p className="error-message" role="alert">
              {wmdTypesError}
            </p>
          )}

          {!wmdTypesLoading && !wmdTypesError && (
            <>
              {wmdTypes.length === 0 && (
                <p className="record-count">Chưa có loại VKHDHL nào.</p>
              )}

              <div
                style={{
                  display: "grid",
                  gap: 10,
                  maxHeight: 180,
                  overflowY: "auto",
                }}
              >
                {wmdTypes
                  .filter(
                    (item) =>
                      item.is_active || selectedWMDTypeIDs.includes(item.id),
                  )
                  .map((item) => {
                    const checked = selectedWMDTypeIDs.includes(item.id);

                    return (
                      <label
                        key={item.id}
                        style={{
                          display: "flex",
                          alignItems: "center",
                          gap: 10,
                          cursor: "pointer",
                        }}
                      >
                        <input
                          type="checkbox"
                          checked={checked}
                          disabled={
                            saving ||
                            metadataSaved ||
                            (!item.is_active && !checked)
                          }
                          onChange={() => toggleWMDType(item.id)}
                        />

                        <span>
                          {item.name} ({item.code})
                          {!item.is_active && (
                            <span style={{ color: "#d97706" }}>
                              {" "}
                              — Đã ngừng sử dụng
                            </span>
                          )}
                        </span>
                      </label>
                    );
                  })}

                {selectedWMDTypeIDs
                  .filter((id) => !wmdTypes.some((item) => item.id === id))
                  .map((id) => (
                    <label
                      key={id}
                      style={{
                        display: "flex",
                        alignItems: "center",
                        gap: 10,
                      }}
                    >
                      <input
                        type="checkbox"
                        checked
                        disabled={saving || metadataSaved}
                        onChange={() => toggleWMDType(id)}
                      />
                      <span>Loại #{id} — Không còn trong danh sách</span>
                    </label>
                  ))}
              </div>
            </>
          )}

          <p className="record-count" style={{ marginTop: 10 }}>
            Đã chọn: {selectedWMDTypeIDs.length} loại VKHDHL
          </p>
        </fieldset>

        {/* FILE CŨ: chỉ hiển thị tên và nút Xóa, không có Xem/Tải xuống. */}
        {formMode === "edit" && (
          <div className="detail-info">
            <strong>File đã đính kèm ({existingFiles.length})</strong>

            {loadingExistingFiles && <p>Đang tải danh sách file...</p>}
            {existingFilesError && (
              <p className="error-message" role="alert">
                {existingFilesError}
              </p>
            )}
            {fileActionError && (
              <p className="error-message" role="alert">
                {fileActionError}
              </p>
            )}
            {fileActionNotice && (
              <p className="success-message" role="status">
                {fileActionNotice}
              </p>
            )}

            {!loadingExistingFiles &&
              !existingFilesError &&
              (existingFiles.length === 0 ? (
                <p className="record-count">Chưa có file đính kèm.</p>
              ) : (
                <div style={{ marginTop: 12, display: "grid", gap: 10 }}>
                  {existingFiles.map((file) => (
                    <div
                      key={file.id}
                      className="file-actions"
                      style={{ justifyContent: "space-between" }}
                    >
                      <span style={{ overflowWrap: "anywhere", flex: 1 }}>
                        {file.original_name} (
                        {(file.size_bytes / 1024).toFixed(1)} KB)
                      </span>
                      <button
                        type="button"
                        className="delete-file-btn"
                        disabled={saving || deletingFileId !== null}
                        onClick={() => void deleteExistingFile(file)}
                      >
                        {deletingFileId === file.id ? "Đang xóa..." : "Xóa"}
                      </button>
                    </div>
                  ))}
                </div>
              ))}
            <p className="record-count">
              Xóa file cũ có hiệu lực ngay, kể cả khi bạn nhấn Hủy popup.
            </p>
          </div>
        )}

        {/* FILE MỚI: chọn từ máy, upload sau khi lưu thông tin hồ sơ. */}
        <label htmlFor="document-attachments">
          Thêm file đính kèm (không bắt buộc)
        </label>
        <input
          id="document-attachments"
          type="file"
          multiple
          accept=".pdf,.docx,.xlsx,.png,.jpg,.jpeg"
          disabled={saving || deletingFileId !== null}
          onChange={(event) => {
            addFiles(Array.from(event.currentTarget.files ?? []));
            event.currentTarget.value = ""; // Cho phép chọn tiếp file ở lần khác.
          }}
        />
        <p className="record-count">
          PDF, DOCX, XLSX, PNG, JPG · Tối đa 10 MB/file.
        </p>

        {metadataSaved && (
          <p className="record-count">
            Thông tin tài liệu đã lưu. Lần tiếp theo chỉ gửi các file còn lại.
          </p>
        )}

        {filesToUpload.length > 0 && (
          <div>
            <strong>File mới đang chờ tải lên ({filesToUpload.length}):</strong>
            <div style={{ marginTop: 10, display: "grid", gap: 10 }}>
              {filesToUpload.map((file, index) => (
                <div
                  key={`${file.name}-${file.size}-${file.lastModified}-${index}`}
                  className="file-actions"
                  style={{ justifyContent: "space-between" }}
                >
                  <span style={{ overflowWrap: "anywhere", flex: 1 }}>
                    {file.name} ({(file.size / 1024).toFixed(1)} KB)
                  </span>
                  <button
                    type="button"
                    className="table-action"
                    disabled={saving || deletingFileId !== null}
                    onClick={() =>
                      setFilesToUpload((current) =>
                        current.filter((item) => item !== file),
                      )
                    }
                  >
                    Bỏ
                  </button>
                </div>
              ))}
            </div>
          </div>
        )}

        {formError && (
          <p className="error-message" role="alert">
            {formError}
          </p>
        )}

        <div className="form-actions">
          <button
            type="button"
            className="refresh-btn secondary-btn"
            disabled={saving || deletingFileId !== null}
            onClick={closeForm}
          >
            Hủy
          </button>
          <button
            type="submit"
            className="refresh-btn"
            disabled={saving || deletingFileId !== null || loadingExistingFiles}
          >
            {saving
              ? "Đang lưu..."
              : metadataSaved
                ? "Thử upload còn lại"
                : formMode === "create"
                  ? "Thêm tài liệu"
                  : "Lưu thay đổi"}
          </button>
        </div>
      </form>
    </div>
  ) : null;

  // ==========================================
  // 10. TRANG CHI TIẾT (CÓ THỂ MỞ CÙNG POPUP SỬA)
  // ==========================================
  if (selectedDocument !== null) {
    return (
      <>
        {notice && (
          <p className="success-message" role="status">
            {notice}
          </p>
        )}
        <DocumentDetailPage
          key={`${selectedDocument.id}-${detailVersion}`}
          document={selectedDocument}
          typeName={typeName(selectedDocument.document_type_id)}
          wmdTypes={wmdTypes}
          onBack={() => navigate("/documents", { replace: true })}
          onEdit={() => openEdit(selectedDocument)}
        />
        {formModal}
      </>
    );
  }

  // ==========================================
  // 11. TRANG DANH SÁCH TÀI LIỆU
  // ==========================================
  return (
    <section className="content-card">
      <div className="types-header">
        <div>
          <h2>Danh sách tài liệu kỹ thuật</h2>
          <p>Thêm, sửa hồ sơ và quản lý file đính kèm.</p>
        </div>
        <div className="types-actions">
          <button
            type="button"
            className="refresh-btn secondary-btn"
            disabled={loading}
            onClick={() => setRefreshKey((value) => value + 1)}
          >
            Làm mới
          </button>
          <button
            type="button"
            className="refresh-btn"
            disabled={loading || saving || types.length === 0}
            onClick={openCreate}
          >
            + Thêm tài liệu
          </button>
        </div>
      </div>

      {formModal}
      {notice && (
        <p className="success-message" role="status">
          {notice}
        </p>
      )}
      <div className="list-filters">
        <label className="filter-field" htmlFor="document-search">
          <span>Tìm tài liệu</span>
          <input
            id="document-search"
            type="search"
            value={searchQuery}
            onChange={(event) => {
              setSearchQuery(event.target.value);
              setPage(1);
            }}
            placeholder="Nhập tiêu đề hoặc mô tả..."
          />
        </label>
        <label className="filter-field" htmlFor="document-type-filter">
          <span>Lọc theo loại tài liệu</span>
          <select
            id="document-type-filter"
            value={selectedFilterTypeId}
            onChange={(event) => {
              setSelectedFilterTypeId(event.target.value);
              setPage(1);
            }}
          >
            <option value="">Tất cả loại tài liệu</option>
            {types.map((item) => (
              <option key={item.id} value={item.id}>
                {item.name}
              </option>
            ))}
          </select>
        </label>
        <button
          type="button"
          className="refresh-btn secondary-btn"
          disabled={!searchQuery && !selectedFilterTypeId}
          onClick={() => {
            setSearchQuery("");
            setSelectedFilterTypeId("");
            setPage(1);
          }}
        >
          Xóa bộ lọc
        </button>
      </div>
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
              Hãy tạo ít nhất một loại tài liệu trước.
            </p>
          )}
          <p className="record-count">
            Số tài liệu tìm thấy: <strong>{totalRecords}</strong>
          </p>
          <div className="table-scroll">
            <table className="document-types-table">
              <thead>
                <tr>
                  <th>STT</th>
                  <th>Tiêu đề</th>
                  <th>Loại tài liệu</th>
                  <th>Mô tả</th>
                  <th>Thao tác</th>
                </tr>
              </thead>
              <tbody>
                {[...documents]
                  .sort((a, b) => b.id - a.id)
                  .map((item, index) => (
                    <tr key={item.id}>
                      <td>{(page - 1) * pageSize + index + 1}</td>
                      <td>{item.title}</td>
                      <td>{typeName(item.document_type_id)}</td>
                      <td>{item.description || "—"}</td>

                      <td>
                        <div className="file-actions">
                          {/* 1. NÚT XEM CHI TIẾT */}
                          <button
                            type="button"
                            className="table-action"
                            disabled={deletingId !== null}
                            onClick={() => navigate(`/documents/${item.id}`)}
                          >
                            Chi tiết
                          </button>

                          {/* 2. NÚT SỬA TÀI LIỆU */}
                          <button
                            type="button"
                            className="table-action"
                            disabled={saving || deletingId !== null}
                            onClick={() => openEdit(item)}
                          >
                            Sửa
                          </button>

                          {/* 3. NÚT XÓA TÀI LIỆU */}
                          <button
                            type="button"
                            className="delete-file-btn"
                            disabled={deletingId !== null || saving}
                            onClick={() => void deleteDocument(item)}
                          >
                            {deletingId === item.id ? "Đang xóa..." : "Xóa"}
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>
          {documents.length === 0 && (
            <p className="empty-message">
              {searchQuery.trim() || selectedFilterTypeId
                ? "Không tìm thấy tài liệu phù hợp."
                : "Chưa có tài liệu nào."}
            </p>
          )}
          <PaginationControls
            page={page}
            pageSize={pageSize}
            totalRecords={totalRecords}
            totalPages={totalPages}
            loading={loading}
            onPageChange={setPage}
            onPageSizeChange={(size) => {
              setPageSize(size);
              setPage(1);
            }}
          />
        </>
      )}
    </section>
  );
}
