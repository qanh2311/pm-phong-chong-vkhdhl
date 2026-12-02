import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { apiErrorMessage } from "../../apiError";
import { apiFetch } from "../../apiFetch";
import { isPaginatedResult } from "../../apiPagination";
import PaginationControls from "../../components/common/PaginationControls";
import LegalDocumentFiles from "./components/LegalDocumentFiles";

type LegalDocument = {
  id: number;
  scope: "domestic" | "international" | "unsc_resolution" | "foreign";
  legal_doc_type_id: number;
  legal_doc_type_name: string;
  issuing_authority_id: number | null;
  issuing_authority_name: string | null;
  country_id: number | null;
  country_name: string | null;
  document_number: string | null;
  title: string;
  summary: string | null;
  issued_date: string | null;
  effective_date: string | null;
  expiry_date: string | null;
  status: "effective" | "expired" | "repealed";
  created_at: string;
  updated_at: string;
};

type CatalogItem = {
  id: number;
  code?: string;
  name: string;
  is_active: boolean;
};

type DocumentForm = {
  scope: LegalDocument["scope"];
  legal_doc_type_id: string;
  issuing_authority_id: string;
  country_id: string;
  document_number: string;
  title: string;
  summary: string;
  issued_date: string;
  effective_date: string;
  expiry_date: string;
  status: LegalDocument["status"];
};

const emptyForm: DocumentForm = {
  scope: "domestic",
  legal_doc_type_id: "",
  issuing_authority_id: "",
  country_id: "",
  document_number: "",
  title: "",
  summary: "",
  issued_date: "",
  effective_date: "",
  expiry_date: "",
  status: "effective",
};

const MAX_LEGAL_FILE_SIZE = 10 * 1024 * 1024;
const ALLOWED_LEGAL_FILE_EXTENSIONS = [
  ".pdf",
  ".docx",
  ".xlsx",
  ".png",
  ".jpg",
  ".jpeg",
];

const scopeLabels: Record<LegalDocument["scope"], string> = {
  domestic: "Trong nước",
  international: "Quốc tế",
  unsc_resolution: "Nghị quyết HĐBA LHQ",
  foreign: "Nước ngoài",
};

const statusLabels: Record<LegalDocument["status"], string> = {
  effective: "Đang hiệu lực",
  expired: "Hết hiệu lực",
  repealed: "Đã bãi bỏ",
};

function dateOnly(value: string | null) {
  return value ? value.slice(0, 10) : "—";
}

function isDocument(value: unknown): value is LegalDocument {
  if (typeof value !== "object" || value === null) return false;
  const item = value as Record<string, unknown>;
  return typeof item.id === "number" &&
    typeof item.scope === "string" &&
    typeof item.legal_doc_type_id === "number" &&
    typeof item.legal_doc_type_name === "string" &&
    typeof item.title === "string" &&
    typeof item.status === "string";
}

function isCatalogItem(value: unknown): value is CatalogItem {
  if (typeof value !== "object" || value === null) return false;
  const item = value as Record<string, unknown>;
  return typeof item.id === "number" &&
    typeof item.name === "string" &&
    typeof item.is_active === "boolean";
}

export default function LegalDocumentsPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const { id: routeId } = useParams<{ id: string }>();

  const [items, setItems] = useState<LegalDocument[]>([]);
  const [docTypes, setDocTypes] = useState<CatalogItem[]>([]);
  const [authorities, setAuthorities] = useState<CatalogItem[]>([]);
  const [countries, setCountries] = useState<CatalogItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [catalogLoading, setCatalogLoading] = useState(true);
  const [refreshKey, setRefreshKey] = useState(0);
  const [search, setSearch] = useState("");
  const [scopeFilter, setScopeFilter] = useState("all");
  const [statusFilter, setStatusFilter] = useState("all");
  const [typeFilter, setTypeFilter] = useState("");
  const [authorityFilter, setAuthorityFilter] = useState("");
  const [countryFilter, setCountryFilter] = useState("");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [totalRecords, setTotalRecords] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [error, setError] = useState("");
  const [catalogError, setCatalogError] = useState("");
  const [notice, setNotice] = useState("");

  const [selectedItem, setSelectedItem] = useState<LegalDocument | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailError, setDetailError] = useState("");

  const [form, setForm] = useState<DocumentForm>(emptyForm);
  const [filesToUpload, setFilesToUpload] = useState<File[]>([]);
  const [metadataSaved, setMetadataSaved] = useState(false);
  const [metadataDocumentId, setMetadataDocumentId] = useState<number | null>(
    null,
  );
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [deletingId, setDeletingId] = useState<number | null>(null);

  const isCreateRoute = location.pathname === "/legal-documents/new";
  const isEditRoute = location.pathname.endsWith("/edit");
  const isDetailRoute = routeId !== undefined && !isEditRoute;
  const parsedRouteId = routeId === undefined ? NaN : Number(routeId);
  const isValidRouteId =
    routeId !== undefined &&
    /^\d+$/.test(routeId) &&
    Number.isSafeInteger(parsedRouteId) &&
    parsedRouteId > 0;
  const routeItem =
    isValidRouteId && selectedItem?.id === parsedRouteId ? selectedItem : null;
  const formOpen = isCreateRoute || (isEditRoute && routeItem !== null);
  const metadataDisabled = saving || metadataSaved;

  useEffect(() => {
    if (routeId !== undefined) return;
    const controller = new AbortController();

    async function load() {
      setLoading(true);
      setError("");
      try {
        const params = new URLSearchParams();
        if (search.trim()) params.set("search", search.trim());
        if (scopeFilter !== "all") params.set("scope", scopeFilter);
        if (statusFilter !== "all") params.set("status", statusFilter);
        if (typeFilter) params.set("legal_doc_type_id", typeFilter);
        if (authorityFilter) params.set("issuing_authority_id", authorityFilter);
        if (countryFilter) params.set("country_id", countryFilter);
        params.set("page", String(page));
        params.set("page_size", String(pageSize));

        const response = await apiFetch(
          `/api/legal-documents${params.size ? `?${params.toString()}` : ""}`,
          { signal: controller.signal },
        );
        if (!response.ok) {
          throw new Error(await apiErrorMessage(response, "Không thể tải danh sách văn bản pháp lý"));
        }
        const data: unknown = await response.json();
        if (!isPaginatedResult(data, isDocument)) {
          throw new Error("Dữ liệu danh sách văn bản pháp lý không hợp lệ");
        }
        if (!controller.signal.aborted) {
          setItems(data.data);
          setTotalRecords(data.pagination.total_records);
          setTotalPages(data.pagination.total_pages);
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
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
  }, [routeId, refreshKey, search, scopeFilter, statusFilter, typeFilter, authorityFilter, countryFilter, page, pageSize]);

  useEffect(() => {
    const controller = new AbortController();
    async function loadCatalogs() {
      setCatalogLoading(true);
      setCatalogError("");
      try {
        const [typesRes, authoritiesRes, countriesRes] = await Promise.all([
          apiFetch("/api/legal-doc-types?reference=true", { signal: controller.signal }),
          apiFetch("/api/issuing-authorities?reference=true", { signal: controller.signal }),
          apiFetch("/api/countries?status=active&reference=true", { signal: controller.signal }),
        ]);
        if (!typesRes.ok || !authoritiesRes.ok || !countriesRes.ok) {
          throw new Error(await apiErrorMessage(typesRes.ok ? authoritiesRes.ok ? countriesRes : authoritiesRes : typesRes, "Không thể tải dữ liệu danh mục"));
        }
        const [types, authoritiesData, countriesData]: [unknown, unknown, unknown] =
          await Promise.all([typesRes.json(), authoritiesRes.json(), countriesRes.json()]);
        if (!Array.isArray(types) || !types.every(isCatalogItem) ||
            !Array.isArray(authoritiesData) || !authoritiesData.every(isCatalogItem) ||
            !Array.isArray(countriesData) || !countriesData.every(isCatalogItem)) {
          throw new Error("Dữ liệu danh mục không hợp lệ");
        }
        if (!controller.signal.aborted) {
          setDocTypes(types.filter((item) => item.is_active));
          setAuthorities(authoritiesData.filter((item) => item.is_active));
          setCountries(countriesData.filter((item) => item.is_active));
        }
      } catch (err) {
        if (!controller.signal.aborted) {
          setCatalogError(err instanceof Error ? err.message : "Có lỗi xảy ra");
        }
      } finally {
        if (!controller.signal.aborted) setCatalogLoading(false);
      }
    }
    void loadCatalogs();
    return () => controller.abort();
  }, []);

  useEffect(() => {
    if (routeId === undefined || !isValidRouteId) return;
    const controller = new AbortController();
    async function loadDetail() {
      setDetailLoading(true);
      setDetailError("");
      try {
        const response = await apiFetch(`/api/legal-documents/${parsedRouteId}`, { signal: controller.signal });
        if (!response.ok) {
          throw new Error(await apiErrorMessage(response, "Không thể tải thông tin văn bản pháp lý"));
        }
        const data: unknown = await response.json();
        if (!isDocument(data)) throw new Error("Dữ liệu chi tiết văn bản pháp lý không hợp lệ");
        if (!controller.signal.aborted) setSelectedItem(data);
      } catch (err) {
        if (!controller.signal.aborted) setDetailError(err instanceof Error ? err.message : "Có lỗi xảy ra");
      } finally {
        if (!controller.signal.aborted) setDetailLoading(false);
      }
    }
    void loadDetail();
    return () => controller.abort();
  }, [routeId, isValidRouteId, parsedRouteId]);

  useEffect(() => {
    if (isCreateRoute) {
      setForm({ ...emptyForm });
      setFormError("");
      setNotice("");
    } else if (isEditRoute && routeItem) {
      setForm({
        scope: routeItem.scope,
        legal_doc_type_id: String(routeItem.legal_doc_type_id),
        issuing_authority_id: routeItem.issuing_authority_id ? String(routeItem.issuing_authority_id) : "",
        country_id: routeItem.country_id ? String(routeItem.country_id) : "",
        document_number: routeItem.document_number ?? "",
        title: routeItem.title,
        summary: routeItem.summary ?? "",
        issued_date: routeItem.issued_date ? routeItem.issued_date.slice(0, 10) : "",
        effective_date: routeItem.effective_date ? routeItem.effective_date.slice(0, 10) : "",
        expiry_date: routeItem.expiry_date ? routeItem.expiry_date.slice(0, 10) : "",
        status: routeItem.status,
      });
      setFormError("");
      setNotice("");
    }
  }, [isCreateRoute, isEditRoute, location.pathname, routeItem]);

  function openCreate() {
    setFilesToUpload([]);
    setMetadataSaved(false);
    setMetadataDocumentId(null);
    navigate("/legal-documents/new");
  }

  function openDetail(item: LegalDocument) { navigate(`/legal-documents/${item.id}`); }

  function openEdit(item: LegalDocument) {
    setFilesToUpload([]);
    setMetadataSaved(false);
    setMetadataDocumentId(item.id);
    navigate(`/legal-documents/${item.id}/edit`);
  }

  function addFiles(selectedFiles: File[]) {
    const validFiles: File[] = [];
    const invalidFiles: string[] = [];

    for (const file of selectedFiles) {
      const extension = file.name
        .slice(file.name.lastIndexOf("."))
        .toLowerCase();

      if (!ALLOWED_LEGAL_FILE_EXTENSIONS.includes(extension)) {
        invalidFiles.push(`${file.name}: định dạng không được hỗ trợ`);
      } else if (file.size > MAX_LEGAL_FILE_SIZE) {
        invalidFiles.push(`${file.name}: vượt quá 10 MB`);
      } else {
        validFiles.push(file);
      }
    }

    setFilesToUpload((current) => {
      const result = [...current];
      for (const file of validFiles) {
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

    if (invalidFiles.length > 0) {
      setFormError(
        `Không thể thêm file: ${invalidFiles.join("; ")}.`,
      );
    }
  }

  function closeForm() {
    if (saving) return;

    if (metadataSaved && filesToUpload.length > 0) {
      const shouldClose = window.confirm(
        "Thông tin văn bản đã lưu, nhưng còn file chưa tải lên. Đóng form sẽ bỏ qua các file còn lại. Bạn có muốn đóng?",
      );
      if (!shouldClose) return;
    }

    navigate("/legal-documents", { replace: true });
    setFilesToUpload([]);
    setMetadataSaved(false);
    setMetadataDocumentId(null);
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving || (isEditRoute && !routeItem)) return;

    setFormError("");
    setNotice("");

    const title = form.title.trim();
    const documentNumber = form.document_number.trim();
    const summary = form.summary.trim();
    const legalDocTypeId = Number(form.legal_doc_type_id);
    const authorityId = form.issuing_authority_id
      ? Number(form.issuing_authority_id)
      : null;
    const countryId = form.country_id ? Number(form.country_id) : null;

    if (!Number.isInteger(legalDocTypeId) || legalDocTypeId <= 0) {
      setFormError("Vui lòng chọn loại văn bản.");
      return;
    }
    if (title.length < 2 || title.length > 500) {
      setFormError("Tiêu đề phải có từ 2 đến 500 ký tự.");
      return;
    }
    if (documentNumber.length > 100) {
      setFormError("Số hiệu văn bản không được vượt quá 100 ký tự.");
      return;
    }
    if (form.scope === "foreign" && countryId === null) {
      setFormError("Văn bản nước ngoài bắt buộc phải chọn quốc gia.");
      return;
    }
    if (
      form.effective_date &&
      form.expiry_date &&
      form.expiry_date < form.effective_date
    ) {
      setFormError("Ngày hết hiệu lực không được trước ngày có hiệu lực.");
      return;
    }

    const payload = {
      scope: form.scope,
      legal_doc_type_id: legalDocTypeId,
      issuing_authority_id: authorityId,
      country_id: form.scope === "foreign" ? countryId : null,
      document_number: documentNumber || null,
      title,
      summary: summary || null,
      issued_date: form.issued_date || null,
      effective_date: form.effective_date || null,
      expiry_date: form.expiry_date || null,
      status: form.status,
    };

    const itemId = routeItem?.id;
    const editing = isEditRoute && itemId !== undefined;
    setSaving(true);
    try {
      let documentId = metadataDocumentId ?? itemId ?? null;

      if (!metadataSaved) {
        const response = await apiFetch(
          editing
            ? `/api/legal-documents/${itemId}`
            : "/api/legal-documents",
          {
            method: editing ? "PUT" : "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(payload),
          },
        );
        if (!response.ok) {
          throw new Error(
            await apiErrorMessage(response, "Không thể lưu văn bản pháp lý"),
          );
        }

        if (editing) {
          documentId = itemId ?? null;
        } else {
          const created: unknown = await response.json();
          if (!isDocument(created)) {
            throw new Error("Dữ liệu văn bản vừa tạo không hợp lệ.");
          }
          documentId = created.id;
        }

        if (documentId === null) {
          throw new Error("Không xác định được ID văn bản để tải file lên.");
        }

        setMetadataDocumentId(documentId);
        setMetadataSaved(true);
      }

      if (documentId === null) {
        throw new Error("Không xác định được ID văn bản để tải file lên.");
      }

      for (const file of filesToUpload) {
        const data = new FormData();
        data.append("file", file);

        let uploadResponse: Response;
        try {
          uploadResponse = await apiFetch(
            `/api/legal-documents/${documentId}/files`,
            {
              method: "POST",
              body: data,
            },
          );
        } catch {
          throw new Error(
            `Không xác nhận được kết quả tải file "${file.name}". ` +
              "Hãy kiểm tra danh sách file trong chi tiết văn bản trước khi thử lại.",
          );
        }

        if (!uploadResponse.ok) {
          throw new Error(
            await apiErrorMessage(
              uploadResponse,
              `Tải file "${file.name}" thất bại.`,
            ),
          );
        }

        setFilesToUpload((current) => current.filter((item) => item !== file));
      }

      navigate("/legal-documents", { replace: true });
      setFilesToUpload([]);
      setMetadataSaved(false);
      setMetadataDocumentId(null);
      setNotice(
        editing
          ? "Cập nhật văn bản pháp lý thành công."
          : "Thêm văn bản pháp lý thành công.",
      );
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setFormError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setSaving(false);
    }
  }

  async function deleteDocument(item: LegalDocument) {
    if (deletingId !== null) return;
    if (!window.confirm(`Bạn có chắc chắn muốn xóa văn bản "${item.title}" không?`)) {
      return;
    }

    setDeletingId(item.id);
    setError("");
    setNotice("");
    try {
      const response = await apiFetch(`/api/legal-documents/${item.id}`, {
        method: "DELETE",
      });
      if (!response.ok) {
        throw new Error(await apiErrorMessage(response, "Không thể xóa văn bản pháp lý"));
      }
      setNotice("Xóa văn bản pháp lý thành công.");
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setDeletingId(null);
    }
  }

  const invalidRouteMessage =
    routeId !== undefined && !isValidRouteId
      ? "ID văn bản pháp lý không hợp lệ. ID phải là số nguyên dương."
      : "";

  return (
    <section className="content-card">
      <div className="types-header">
        <div>
          <h2>
            {isDetailRoute
              ? "Chi tiết văn bản pháp lý"
              : isEditRoute
                ? "Cập nhật văn bản pháp lý"
                : isCreateRoute
                  ? "Thêm văn bản pháp lý"
                  : "Danh sách văn bản pháp lý"}
          </h2>
          <p>Quản lý, tra cứu và cập nhật văn bản pháp lý trong hệ thống.</p>
        </div>
        <div className="types-actions">
          {isDetailRoute ? (
            <>
              <button type="button" className="refresh-btn secondary-btn" onClick={() => navigate("/legal-documents")}>
                Quay lại
              </button>
              {routeItem && (
                <button type="button" className="refresh-btn" onClick={() => openEdit(routeItem)}>
                  Sửa thông tin
                </button>
              )}
            </>
          ) : (
            <>
              <button type="button" className="refresh-btn secondary-btn" disabled={loading || saving} onClick={() => setRefreshKey((key) => key + 1)}>
                Làm mới
              </button>
              <button type="button" className="refresh-btn" disabled={loading || saving} onClick={openCreate}>
                + Thêm văn bản
              </button>
            </>
          )}
        </div>
      </div>

      {notice && <p className="success-message" role="status">{notice}</p>}
      {catalogError && <p className="error-message" role="alert">{catalogError}</p>}

      {isDetailRoute && (
        <>
          {invalidRouteMessage && <p className="error-message" role="alert">{invalidRouteMessage}</p>}
          {isValidRouteId && detailLoading && <p>Đang tải thông tin...</p>}
          {isValidRouteId && detailError && <p className="error-message" role="alert">{detailError}</p>}
          {routeItem && (
            <div className="legal-document-detail-content">
              <table className="document-types-table">
                <tbody>
                  <tr><th>ID</th><td>{routeItem.id}</td></tr>
                  <tr><th>Số hiệu</th><td>{routeItem.document_number || "—"}</td></tr>
                  <tr><th>Tiêu đề</th><td>{routeItem.title}</td></tr>
                  <tr><th>Loại văn bản</th><td>{routeItem.legal_doc_type_name}</td></tr>
                  <tr><th>Phạm vi</th><td>{scopeLabels[routeItem.scope]}</td></tr>
                  <tr><th>Cơ quan ban hành</th><td>{routeItem.issuing_authority_name || "—"}</td></tr>
                  <tr><th>Quốc gia</th><td>{routeItem.country_name || "—"}</td></tr>
                  <tr><th>Ngày ban hành</th><td>{dateOnly(routeItem.issued_date)}</td></tr>
                  <tr><th>Ngày có hiệu lực</th><td>{dateOnly(routeItem.effective_date)}</td></tr>
                  <tr><th>Ngày hết hiệu lực</th><td>{dateOnly(routeItem.expiry_date)}</td></tr>
                  <tr><th>Trạng thái</th><td>{statusLabels[routeItem.status]}</td></tr>
                  <tr><th>Tóm tắt</th><td>{routeItem.summary || "—"}</td></tr>
                </tbody>
              </table>

              <LegalDocumentFiles legalDocumentId={routeItem.id} />
            </div>
          )}
        </>
      )}

      {formOpen && (
        <form className="entry-form" onSubmit={save}>
          <h3>{isEditRoute ? "Thông tin cập nhật" : "Thông tin văn bản mới"}</h3>
          {formError && <p className="error-message" role="alert">{formError}</p>}

          <label>Loại văn bản *</label>
          <select value={form.legal_doc_type_id} onChange={(event) => setForm({ ...form, legal_doc_type_id: event.target.value })} required disabled={metadataDisabled || catalogLoading}>
            <option value="">-- Chọn loại văn bản --</option>
            {docTypes.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
          </select>

          <label>Phạm vi *</label>
          <select value={form.scope} onChange={(event) => setForm({ ...form, scope: event.target.value as DocumentForm["scope"] })} disabled={metadataDisabled}>
            <option value="domestic">Trong nước</option>
            <option value="international">Quốc tế</option>
            <option value="unsc_resolution">Nghị quyết HĐBA Liên hợp quốc</option>
            <option value="foreign">Nước ngoài</option>
          </select>

          <label>Số hiệu văn bản</label>
          <input value={form.document_number} maxLength={100} onChange={(event) => setForm({ ...form, document_number: event.target.value })} disabled={metadataDisabled} />

          <label>Tiêu đề *</label>
          <input value={form.title} maxLength={500} onChange={(event) => setForm({ ...form, title: event.target.value })} required disabled={metadataDisabled} />

          <label>Cơ quan ban hành</label>
          <select value={form.issuing_authority_id} onChange={(event) => setForm({ ...form, issuing_authority_id: event.target.value })} disabled={metadataDisabled || catalogLoading}>
            <option value="">-- Không chọn --</option>
            {authorities.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
          </select>

          {form.scope === "foreign" && (
            <>
              <label>Quốc gia *</label>
              <select value={form.country_id} onChange={(event) => setForm({ ...form, country_id: event.target.value })} required disabled={metadataDisabled || catalogLoading}>
                <option value="">-- Chọn quốc gia --</option>
                {countries.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
              </select>
            </>
          )}

          <label>Tóm tắt</label>
          <textarea value={form.summary} rows={4} onChange={(event) => setForm({ ...form, summary: event.target.value })} disabled={metadataDisabled} />

          <label>Ngày ban hành</label>
          <input type="date" value={form.issued_date} onChange={(event) => setForm({ ...form, issued_date: event.target.value })} disabled={metadataDisabled} />

          <label>Ngày có hiệu lực</label>
          <input type="date" value={form.effective_date} onChange={(event) => setForm({ ...form, effective_date: event.target.value })} disabled={metadataDisabled} />

          <label>Ngày hết hiệu lực</label>
          <input type="date" value={form.expiry_date} onChange={(event) => setForm({ ...form, expiry_date: event.target.value })} disabled={metadataDisabled} />

          <label>Trạng thái *</label>
          <select value={form.status} onChange={(event) => setForm({ ...form, status: event.target.value as DocumentForm["status"] })} disabled={metadataDisabled}>
            <option value="effective">Đang hiệu lực</option>
            <option value="expired">Hết hiệu lực</option>
            <option value="repealed">Đã bãi bỏ</option>
          </select>

          <label htmlFor="legal-document-attachments">
            File đính kèm (không bắt buộc)
          </label>
          <input
            id="legal-document-attachments"
            type="file"
            multiple
            accept={ALLOWED_LEGAL_FILE_EXTENSIONS.join(",")}
            disabled={saving}
            onChange={(event) => {
              addFiles(Array.from(event.currentTarget.files ?? []));
              event.currentTarget.value = "";
            }}
          />
          <p className="record-count">
            PDF, DOCX, XLSX, PNG, JPG · Tối đa 10 MB/file.
          </p>

          {metadataSaved && (
            <p className="record-count">
              Thông tin văn bản đã lưu. Lần thử tiếp theo chỉ tải các file còn lại.
            </p>
          )}

          {filesToUpload.length > 0 && (
            <div className="legal-document-pending-files">
              <strong>File đang chờ tải lên ({filesToUpload.length}):</strong>
              <div>
                {filesToUpload.map((file, index) => (
                  <div
                    key={`${file.name}-${file.size}-${file.lastModified}-${index}`}
                    className="legal-document-pending-file"
                  >
                    <span>
                      {file.name} ({(file.size / 1024).toFixed(1)} KB)
                    </span>
                    <button
                      type="button"
                      className="table-action"
                      disabled={saving}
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

          <div className="form-actions">
            <button type="button" className="refresh-btn secondary-btn" onClick={closeForm} disabled={saving}>Hủy</button>
            <button type="submit" className="refresh-btn" disabled={saving || (!metadataSaved && catalogLoading)}>
              {saving
                ? "Đang lưu và tải file..."
                : metadataSaved
                  ? "Tải tiếp file"
                  : filesToUpload.length > 0
                    ? "Lưu và tải file"
                    : "Lưu văn bản"}
            </button>
          </div>
        </form>
      )}

      {!isDetailRoute && !formOpen && (
        <>
          {invalidRouteMessage && <p className="error-message" role="alert">{invalidRouteMessage}</p>}
          {error && <p className="error-message" role="alert">{error}</p>}
          {loading ? <p>Đang tải dữ liệu...</p> : (
            <>
              <div className="list-filters">
                <label className="filter-field">Tìm kiếm
                  <input value={search} maxLength={255} placeholder="Số hiệu, tiêu đề, cơ quan..." onChange={(event) => { setSearch(event.target.value); setPage(1); }} />
                </label>
                <label className="filter-field">Phạm vi
                  <select value={scopeFilter} onChange={(event) => { setScopeFilter(event.target.value); setPage(1); }}>
                    <option value="all">Tất cả</option>
                    <option value="domestic">Trong nước</option>
                    <option value="international">Quốc tế</option>
                    <option value="unsc_resolution">Nghị quyết HĐBA LHQ</option>
                    <option value="foreign">Nước ngoài</option>
                  </select>
                </label>
                <label className="filter-field">Trạng thái
                  <select value={statusFilter} onChange={(event) => { setStatusFilter(event.target.value); setPage(1); }}>
                    <option value="all">Tất cả</option>
                    <option value="effective">Đang hiệu lực</option>
                    <option value="expired">Hết hiệu lực</option>
                    <option value="repealed">Đã bãi bỏ</option>
                  </select>
                </label>
                <label className="filter-field">Loại văn bản
                  <select value={typeFilter} onChange={(event) => { setTypeFilter(event.target.value); setPage(1); }}>
                    <option value="">Tất cả</option>
                    {docTypes.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                  </select>
                </label>
                <label className="filter-field">Cơ quan ban hành
                  <select value={authorityFilter} onChange={(event) => { setAuthorityFilter(event.target.value); setPage(1); }}>
                    <option value="">Tất cả</option>
                    {authorities.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                  </select>
                </label>
                <label className="filter-field">Quốc gia
                  <select value={countryFilter} onChange={(event) => { setCountryFilter(event.target.value); setPage(1); }}>
                    <option value="">Tất cả</option>
                    {countries.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}
                  </select>
                </label>
              </div>

              <div className="table-scroll responsive-cards">
                <table className="document-types-table">
                  <thead>
                    <tr>
                      <th>ID</th>
                      <th>Số hiệu</th>
                      <th>Tiêu đề</th>
                      <th>Loại văn bản</th>
                      <th>Phạm vi</th>
                      <th>Cơ quan ban hành</th>
                      <th>Ngày ban hành</th>
                      <th>Trạng thái</th>
                      <th>Thao tác</th>
                    </tr>
                  </thead>
                  <tbody>
                    {items.map((item) => (
                      <tr key={item.id}>
                        <td data-label="ID">{item.id}</td>
                        <td data-label="Số hiệu">{item.document_number || "—"}</td>
                        <td data-label="Tiêu đề">{item.title}</td>
                        <td data-label="Loại văn bản">{item.legal_doc_type_name}</td>
                        <td data-label="Phạm vi">{scopeLabels[item.scope]}</td>
                        <td data-label="Cơ quan ban hành">{item.issuing_authority_name || "—"}</td>
                        <td data-label="Ngày ban hành">{dateOnly(item.issued_date)}</td>
                        <td data-label="Trạng thái">{statusLabels[item.status]}</td>
                        <td data-label="Thao tác">
                          <div className="table-actions">
                            <button type="button" className="table-action" onClick={() => openDetail(item)}>Xem</button>
                            <button type="button" className="table-action" onClick={() => openEdit(item)}>Sửa</button>
                            <button type="button" className="table-action danger" disabled={deletingId === item.id} onClick={() => void deleteDocument(item)}>
                              {deletingId === item.id ? "Đang xóa..." : "Xóa"}
                            </button>
                          </div>
                        </td>
                      </tr>
                    ))}
                    {items.length === 0 && (
                      <tr><td colSpan={9}>Không có văn bản pháp lý nào phù hợp.</td></tr>
                    )}
                  </tbody>
                </table>
              </div>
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
        </>
      )}
    </section>
  );
}
