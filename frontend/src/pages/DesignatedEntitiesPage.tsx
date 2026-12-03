import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { apiErrorMessage } from "../apiError";
import { apiFetch } from "../apiFetch";
import { isPaginatedResult } from "../apiPagination";
import PaginationControls from "../components/common/PaginationControls";

type EntityType = "individual" | "organization";
type ActivityType = "proliferation" | "financing" | "both";
type EntityStatus = "active" | "delisted";
type IdentificationType =
  | "national_id"
  | "identity_card"
  | "passport"
  | "other_national_id"
  | "business_registration"
  | "business_id"
  | "tax_id"
  | "establishment_license"
  | "organization_registration"
  | "other";

const identificationTypeOptions: Record<
  EntityType,
  { value: IdentificationType; label: string }[]
> = {
  individual: [
    { value: "national_id", label: "Căn cước công dân (CCCD)" },
    { value: "identity_card", label: "Chứng minh nhân dân (CMND)" },
    { value: "passport", label: "Hộ chiếu" },
    { value: "other_national_id", label: "Thẻ căn cước / giấy tờ định danh quốc gia khác" },
    { value: "other", label: "Giấy tờ định danh khác" },
  ],
  organization: [
    { value: "business_registration", label: "Giấy chứng nhận đăng ký doanh nghiệp" },
    { value: "business_id", label: "Mã số doanh nghiệp" },
    { value: "tax_id", label: "Mã số thuế" },
    { value: "establishment_license", label: "Giấy phép thành lập / hoạt động" },
    { value: "organization_registration", label: "Mã số đăng ký tổ chức quốc tế" },
    { value: "other", label: "Giấy tờ đăng ký khác" },
  ],
};

type DesignatedEntity = {
  id: number;
  entity_type: EntityType;
  activity_type: ActivityType;
  name: string;
  country_id: number | null;
  country_name: string | null;
  legal_document_id: number | null;
  legal_document_title: string | null;
  date_of_birth: string | null;
  place_of_birth: string | null;
  identification_type: string | null;
  identification_no: string | null;
  address: string | null;
  reason: string | null;
  designated_date: string | null;
  delisted_date: string | null;
  status: EntityStatus;
  aliases: string[];
  created_at: string;
  updated_at: string;
};

type CatalogItem = {
  id: number;
  name: string;
  title?: string;
  is_active?: boolean;
};

type EntityForm = {
  entity_type: EntityType;
  activity_type: ActivityType;
  name: string;
  country_id: string;
  legal_document_id: string;
  date_of_birth: string;
  place_of_birth: string;
  identification_type: string;
  identification_no: string;
  address: string;
  reason: string;
  designated_date: string;
  delisted_date: string;
  status: EntityStatus;
  aliases: string;
};

const emptyForm: EntityForm = {
  entity_type: "individual",
  activity_type: "proliferation",
  name: "",
  country_id: "",
  legal_document_id: "",
  date_of_birth: "",
  place_of_birth: "",
  identification_type: "",
  identification_no: "",
  address: "",
  reason: "",
  designated_date: "",
  delisted_date: "",
  status: "active",
  aliases: "",
};

const entityTypeLabels: Record<EntityType, string> = {
  individual: "Cá nhân",
  organization: "Tổ chức",
};

const activityLabels: Record<ActivityType, string> = {
  proliferation: "Liên quan phổ biến",
  financing: "Tài trợ phổ biến",
  both: "Cả hai",
};

type EntityFieldErrors = Partial<
  Record<
    "name" | "entity_type" | "activity_type" | "country_id" |
    "legal_document_id" | "date_of_birth" | "place_of_birth" |
    "identification_type" | "identification_no" | "address" | "reason" | "designated_date" |
    "delisted_date" | "status" | "aliases",
    string
  >
>;

const statusLabels: Record<EntityStatus, string> = {
  active: "Đang có hiệu lực",
  delisted: "Đã gỡ chỉ định",
};

function dateOnly(value: string | null) {
  return value ? value.slice(0, 10) : "—";
}

function identificationTypeLabel(entityType: EntityType, value: string | null) {
  if (!value) return "—";
  return identificationTypeOptions[entityType].find((option) => option.value === value)?.label ?? value;
}

function isEntity(value: unknown): value is DesignatedEntity {
  if (typeof value !== "object" || value === null) return false;
  const item = value as Record<string, unknown>;
  return typeof item.id === "number"
    && typeof item.entity_type === "string"
    && typeof item.activity_type === "string"
    && typeof item.name === "string"
    && typeof item.status === "string";
}

function isCatalogItem(value: unknown): value is CatalogItem {
  if (typeof value !== "object" || value === null) return false;
  const item = value as Record<string, unknown>;
  return typeof item.id === "number"
    && (typeof item.name === "string" || typeof item.title === "string");
}

function FieldError({ message }: { message?: string }) {
  return message
    ? <span className="field-validation-error" role="alert">{message}</span>
    : null;
}

export default function DesignatedEntitiesPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const { id: routeId } = useParams<{ id: string }>();

  const [items, setItems] = useState<DesignatedEntity[]>([]);
  const [countries, setCountries] = useState<CatalogItem[]>([]);
  const [legalDocuments, setLegalDocuments] = useState<CatalogItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [catalogLoading, setCatalogLoading] = useState(true);
  const [refreshKey, setRefreshKey] = useState(0);
  const [search, setSearch] = useState("");
  const [entityTypeFilter, setEntityTypeFilter] = useState("all");
  const [activityFilter, setActivityFilter] = useState("all");
  const [statusFilter, setStatusFilter] = useState("all");
  const [countryFilter, setCountryFilter] = useState("");
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [totalRecords, setTotalRecords] = useState(0);
  const [totalPages, setTotalPages] = useState(0);
  const [error, setError] = useState("");
  const [catalogError, setCatalogError] = useState("");
  const [notice, setNotice] = useState("");

  const [selectedItem, setSelectedItem] = useState<DesignatedEntity | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [detailError, setDetailError] = useState("");

  const [form, setForm] = useState<EntityForm>(emptyForm);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [fieldErrors, setFieldErrors] = useState<EntityFieldErrors>({});
  const [deleteTarget, setDeleteTarget] = useState<DesignatedEntity | null>(null);
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState("");

  const isCreateRoute = location.pathname === "/designated-entities/new";
  const isEditRoute = location.pathname.endsWith("/edit");
  const isDetailRoute = routeId !== undefined && !isEditRoute;
  const parsedRouteId = routeId === undefined ? NaN : Number(routeId);
  const isValidRouteId =
    routeId !== undefined
    && /^\d+$/.test(routeId)
    && Number.isSafeInteger(parsedRouteId)
    && parsedRouteId > 0;
  const routeItem =
    isValidRouteId && selectedItem?.id === parsedRouteId ? selectedItem : null;
  const formOpen = isCreateRoute || (isEditRoute && routeItem !== null);

  useEffect(() => {
    if (routeId !== undefined) return;
    const controller = new AbortController();

    async function load() {
      setLoading(true);
      setError("");
      try {
        const params = new URLSearchParams();
        if (search.trim()) params.set("search", search.trim());
        if (entityTypeFilter !== "all") params.set("entity_type", entityTypeFilter);
        if (activityFilter !== "all") params.set("activity_type", activityFilter);
        if (statusFilter !== "all") params.set("status", statusFilter);
        if (countryFilter) params.set("country_id", countryFilter);
        params.set("page", String(page));
        params.set("page_size", String(pageSize));

        const response = await apiFetch(
          `/api/designated-entities?${params.toString()}`,
          { signal: controller.signal },
        );
        if (!response.ok) {
          throw new Error(await apiErrorMessage(response, "Không thể tải danh sách đối tượng bị chỉ định"));
        }
        const data: unknown = await response.json();
        if (!isPaginatedResult(data, isEntity)) {
          throw new Error("Dữ liệu danh sách đối tượng bị chỉ định không hợp lệ");
        }
        if (!controller.signal.aborted) {
          setItems(data.data);
          setTotalRecords(data.pagination.total_records);
          setTotalPages(data.pagination.total_pages);
        }
      } catch (err) {
        if (!controller.signal.aborted) setError(err instanceof Error ? err.message : "Có lỗi xảy ra");
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }

    const timer = window.setTimeout(() => void load(), 300);
    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [routeId, refreshKey, search, entityTypeFilter, activityFilter, statusFilter, countryFilter, page, pageSize]);

  useEffect(() => {
    const controller = new AbortController();
    async function loadCatalogs() {
      setCatalogLoading(true);
      setCatalogError("");
      try {
        const [countryRes, documentRes] = await Promise.all([
          apiFetch("/api/countries?status=active&reference=true", { signal: controller.signal }),
          apiFetch("/api/legal-documents?page=1&page_size=100", { signal: controller.signal }),
        ]);
        if (!countryRes.ok || !documentRes.ok) {
          throw new Error(await apiErrorMessage(countryRes.ok ? documentRes : countryRes, "Không thể tải dữ liệu danh mục"));
        }
        const countriesData: unknown = await countryRes.json();
        const documentsData: unknown = await documentRes.json();
        if (!Array.isArray(countriesData) || !countriesData.every(isCatalogItem)) {
          throw new Error("Dữ liệu quốc gia không hợp lệ");
        }
        if (typeof documentsData !== "object" || documentsData === null
          || !("data" in documentsData) || !Array.isArray(documentsData.data)
          || !documentsData.data.every(isCatalogItem)) {
          throw new Error("Dữ liệu văn bản pháp lý không hợp lệ");
        }
        if (!controller.signal.aborted) {
          setCountries(countriesData.filter((item) => item.is_active !== false));
          setLegalDocuments(documentsData.data);
        }
      } catch (err) {
        if (!controller.signal.aborted) setCatalogError(err instanceof Error ? err.message : "Có lỗi xảy ra");
      } finally {
        if (!controller.signal.aborted) setCatalogLoading(false);
      }
    }
    void loadCatalogs();
    return () => controller.abort();
  }, []);

  useEffect(() => {
    if (!routeId || !isValidRouteId) return;
    const controller = new AbortController();
    async function loadDetail() {
      setDetailLoading(true);
      setDetailError("");
      try {
        const response = await apiFetch(`/api/designated-entities/${parsedRouteId}`, { signal: controller.signal });
        if (!response.ok) {
          throw new Error(await apiErrorMessage(response, "Không thể tải thông tin đối tượng"));
        }
        const data: unknown = await response.json();
        if (!isEntity(data)) throw new Error("Dữ liệu chi tiết đối tượng không hợp lệ");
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
        entity_type: routeItem.entity_type,
        activity_type: routeItem.activity_type,
        name: routeItem.name,
        country_id: routeItem.country_id ? String(routeItem.country_id) : "",
        legal_document_id: routeItem.legal_document_id ? String(routeItem.legal_document_id) : "",
        date_of_birth: routeItem.date_of_birth ? routeItem.date_of_birth.slice(0, 10) : "",
        place_of_birth: routeItem.place_of_birth ?? "",
        identification_type: identificationTypeOptions[routeItem.entity_type]
          .some((option) => option.value === routeItem.identification_type)
          ? routeItem.identification_type ?? ""
          : "",
        identification_no: routeItem.identification_no ?? "",
        address: routeItem.address ?? "",
        reason: routeItem.reason ?? "",
        designated_date: routeItem.designated_date ? routeItem.designated_date.slice(0, 10) : "",
        delisted_date: routeItem.delisted_date ? routeItem.delisted_date.slice(0, 10) : "",
        status: routeItem.status,
        aliases: routeItem.aliases?.join("\n") ?? "",
      });
      setFormError("");
      setNotice("");
    }
  }, [isCreateRoute, isEditRoute, location.pathname, routeItem]);

  function openCreate() {
    navigate("/designated-entities/new");
  }

  function openDetail(item: DesignatedEntity) {
    navigate(`/designated-entities/${item.id}`);
  }

  function openEdit(item: DesignatedEntity) {
    navigate(`/designated-entities/${item.id}/edit`);
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (saving) return;

    setFormError("");
    setFieldErrors({});
    setNotice("");

    const name = form.name.trim();
    const nextErrors: EntityFieldErrors = {};

    if (name.length < 2 || name.length > 255) {
      nextErrors.name = "Tên đối tượng phải có từ 2 đến 255 ký tự.";
    }
    if (!form.country_id) {
      nextErrors.country_id = form.entity_type === "individual"
        ? "Vui lòng chọn quốc gia/quốc tịch."
        : "Vui lòng chọn quốc gia đăng ký.";
    }
    if (!form.identification_no.trim()) {
      nextErrors.identification_no = form.entity_type === "individual"
        ? "Vui lòng nhập số CCCD/hộ chiếu."
        : "Vui lòng nhập số đăng ký kinh doanh.";
    }
    if (form.entity_type === "individual" && !form.date_of_birth) {
      nextErrors.date_of_birth = "Vui lòng nhập ngày sinh.";
    }
    if (form.entity_type === "individual" && !form.place_of_birth.trim()) {
      nextErrors.place_of_birth = "Vui lòng nhập nơi sinh.";
    }
    if (form.status === "delisted" && !form.delisted_date) {
      nextErrors.delisted_date = "Trạng thái đã gỡ chỉ định bắt buộc phải nhập ngày gỡ chỉ định.";
    }
    if (form.status === "active" && form.delisted_date) {
      nextErrors.delisted_date = "Đối tượng đang có hiệu lực không được nhập ngày gỡ chỉ định.";
    }
    if (form.designated_date && form.delisted_date
      && form.delisted_date < form.designated_date) {
      nextErrors.delisted_date = "Ngày gỡ chỉ định không được trước ngày chỉ định.";
    }
    if (form.date_of_birth
      && form.date_of_birth > new Date().toISOString().slice(0, 10)) {
      nextErrors.date_of_birth = "Ngày sinh không được là ngày trong tương lai.";
    }
    if (form.place_of_birth.trim().length > 255) {
      nextErrors.place_of_birth = "Nơi sinh không được vượt quá 255 ký tự.";
    }
    if (form.identification_type.trim().length > 50) {
      nextErrors.identification_type = "Loại giấy tờ không được vượt quá 50 ký tự.";
    }
    if (form.identification_no.trim().length > 100) {
      nextErrors.identification_no = "Số giấy tờ không được vượt quá 100 ký tự.";
    }
    if (form.address.trim().length > 2000) {
      nextErrors.address = "Địa chỉ không được vượt quá 2000 ký tự.";
    }
    if (form.reason.trim().length > 5000) {
      nextErrors.reason = "Lý do chỉ định không được vượt quá 5000 ký tự.";
    }
    if (form.aliases.split(/\n/).some((alias) => alias.trim().length > 255)) {
      nextErrors.aliases = "Mỗi bí danh không được vượt quá 255 ký tự.";
    }

    if (Object.keys(nextErrors).length > 0) {
      setFieldErrors(nextErrors);
      setFormError("Vui lòng kiểm tra và sửa các trường được đánh dấu màu đỏ.");
      return;
    }

    const aliases = Array.from(new Set(
      form.aliases
        .split(/\n/)
        .map((alias) => alias.trim())
        .filter(Boolean),
    ));

    const payload = {
      entity_type: form.entity_type,
      activity_type: form.activity_type,
      name,
      country_id: form.country_id ? Number(form.country_id) : null,
      legal_document_id: form.legal_document_id ? Number(form.legal_document_id) : null,
      date_of_birth: form.entity_type === "individual" && form.date_of_birth
        ? form.date_of_birth
        : null,
      place_of_birth: form.entity_type === "individual" && form.place_of_birth.trim()
        ? form.place_of_birth.trim()
        : null,
      identification_type: form.identification_type.trim() || null,
      identification_no: form.identification_no.trim() || null,
      address: form.address.trim() || null,
      reason: form.reason.trim() || null,
      designated_date: form.designated_date || null,
      delisted_date: form.status === "delisted" && form.delisted_date
        ? form.delisted_date
        : null,
      status: form.status,
      aliases,
    };

    const editing = isEditRoute && routeItem !== null;
    setSaving(true);
    try {
      const response = await apiFetch(
        editing
          ? `/api/designated-entities/${routeItem.id}`
          : "/api/designated-entities",
        {
          method: editing ? "PUT" : "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        },
      );
      if (!response.ok) {
        throw new Error(await apiErrorMessage(response, "Không thể lưu đối tượng bị chỉ định"));
      }
      navigate("/designated-entities", { replace: true });
      setNotice(editing
        ? "Cập nhật đối tượng bị chỉ định thành công."
        : "Thêm đối tượng bị chỉ định thành công.");
      setRefreshKey((key) => key + 1);
    } catch (err) {
      const message = err instanceof Error ? err.message : "Có lỗi xảy ra";
      setFormError(message);

      const serverErrors: EntityFieldErrors = {};
      if (/tên đối tượng|name/i.test(message)) serverErrors.name = message;
      if (/loại hoạt động|activity_type/i.test(message)) serverErrors.activity_type = message;
      if (/quốc gia|country/i.test(message)) serverErrors.country_id = message;
      if (/ngày sinh/i.test(message)) serverErrors.date_of_birth = message;
      if (/nơi sinh/i.test(message)) serverErrors.place_of_birth = message;
      if (/loại giấy tờ/i.test(message)) serverErrors.identification_type = message;
      if (/số giấy tờ/i.test(message)) serverErrors.identification_no = message;
      if (/địa chỉ/i.test(message)) serverErrors.address = message;
      if (/lý do/i.test(message)) serverErrors.reason = message;
      if (/ngày chỉ định/i.test(message)) serverErrors.designated_date = message;
      if (/ngày gỡ chỉ định/i.test(message)) serverErrors.delisted_date = message;
      if (/bí danh/i.test(message)) serverErrors.aliases = message;
      setFieldErrors((current) => ({ ...current, ...serverErrors }));
    } finally {
      setSaving(false);
    }
  }

  async function deleteEntity() {
    if (!deleteTarget || deleting) return;
    setDeleting(true);
    setDeleteError("");
    try {
      const response = await apiFetch(`/api/designated-entities/${deleteTarget.id}`, {
        method: "DELETE",
      });
      if (!response.ok) {
        throw new Error(await apiErrorMessage(response, "Không thể xóa đối tượng bị chỉ định"));
      }
      setDeleteTarget(null);
      setNotice("Xóa đối tượng bị chỉ định thành công.");
      setRefreshKey((key) => key + 1);
    } catch (err) {
      setDeleteError(err instanceof Error ? err.message : "Có lỗi xảy ra");
    } finally {
      setDeleting(false);
    }
  }

  return (
    <section className="content-card designated-entities-page">
      <div className="types-header">
        <div>
          <h2>Danh sách cá nhân, tổ chức bị chỉ định</h2>
          <p>Quản lý đối tượng liên quan đến phổ biến và tài trợ phổ biến VKHDHL.</p>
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
          <button type="button" className="refresh-btn" onClick={openCreate}>
            + Thêm đối tượng
          </button>
        </div>
      </div>

      {notice && <p className="success-message" role="status">{notice}</p>}

      <div className="list-filters designated-filters">
        <label className="filter-field" htmlFor="entity-search">
          <span>Tìm kiếm</span>
          <input
            id="entity-search"
            type="search"
            value={search}
            placeholder="Tên, số giấy tờ hoặc bí danh..."
            onChange={(event) => {
              setSearch(event.target.value);
              setPage(1);
            }}
          />
        </label>
        <label className="filter-field" htmlFor="entity-type-filter">
          <span>Loại đối tượng</span>
          <select
            id="entity-type-filter"
            value={entityTypeFilter}
            onChange={(event) => {
              setEntityTypeFilter(event.target.value);
              setPage(1);
            }}
          >
            <option value="all">Tất cả</option>
            <option value="individual">Cá nhân</option>
            <option value="organization">Tổ chức</option>
          </select>
        </label>
        <label className="filter-field" htmlFor="activity-filter">
          <span>Loại hoạt động</span>
          <select
            id="activity-filter"
            value={activityFilter}
            onChange={(event) => {
              setActivityFilter(event.target.value);
              setPage(1);
            }}
          >
            <option value="all">Tất cả</option>
            <option value="proliferation">Liên quan phổ biến</option>
            <option value="financing">Tài trợ phổ biến</option>
            <option value="both">Cả hai</option>
          </select>
        </label>
        <label className="filter-field" htmlFor="entity-status-filter">
          <span>Trạng thái</span>
          <select
            id="entity-status-filter"
            value={statusFilter}
            onChange={(event) => {
              setStatusFilter(event.target.value);
              setPage(1);
            }}
          >
            <option value="all">Tất cả</option>
            <option value="active">Đang có hiệu lực</option>
            <option value="delisted">Đã gỡ chỉ định</option>
          </select>
        </label>
        <label className="filter-field" htmlFor="country-filter">
          <span>Quốc gia</span>
          <select
            id="country-filter"
            value={countryFilter}
            onChange={(event) => {
              setCountryFilter(event.target.value);
              setPage(1);
            }}
          >
            <option value="">Tất cả</option>
            {countries.map((country) => (
              <option key={country.id} value={country.id}>
                {country.name}
              </option>
            ))}
          </select>
        </label>
        <button
          type="button"
          className="refresh-btn secondary-btn"
          disabled={!search && entityTypeFilter === "all"
            && activityFilter === "all" && statusFilter === "all"
            && !countryFilter}
          onClick={() => {
            setSearch("");
            setEntityTypeFilter("all");
            setActivityFilter("all");
            setStatusFilter("all");
            setCountryFilter("");
            setPage(1);
          }}
        >
          Xóa bộ lọc
        </button>
      </div>

      {catalogError && <p className="error-message" role="alert">{catalogError}</p>}
      {loading && <p>Đang tải dữ liệu...</p>}
      {error && <p className="error-message" role="alert">{error}</p>}

      {!loading && !error && (
        <>
          <p className="record-count">
            Số đối tượng tìm thấy: <strong>{totalRecords}</strong>
          </p>
          <div className="table-scroll responsive-cards">
            <table className="document-types-table designated-table">
              <thead>
                <tr>
                  <th>STT</th>
                  <th>Đối tượng</th>
                  <th>Loại</th>
                  <th>Hoạt động</th>
                  <th>Quốc gia</th>
                  <th>Ngày chỉ định</th>
                  <th>Trạng thái</th>
                  <th>Thao tác</th>
                </tr>
              </thead>
              <tbody>
                {items.map((item, index) => (
                  <tr key={item.id}>
                    <td data-label="STT">{(page - 1) * pageSize + index + 1}</td>
                    <td data-label="Đối tượng">
                      <button
                        type="button"
                        className="entity-name-button"
                        onClick={() => openDetail(item)}
                      >
                        {item.name}
                      </button>
                      {item.identification_no && (
                        <span className="entity-subtext">
                          {item.identification_type
                            ? `${identificationTypeLabel(item.entity_type, item.identification_type)}: `
                            : ""}
                          {item.identification_no}
                        </span>
                      )}
                    </td>
                    <td data-label="Loại">{entityTypeLabels[item.entity_type] ?? item.entity_type}</td>
                    <td data-label="Hoạt động">
                      <span className="activity-badge">
                        {activityLabels[item.activity_type] ?? item.activity_type}
                      </span>
                    </td>
                    <td data-label="Quốc gia">{item.country_name || "—"}</td>
                    <td data-label="Ngày chỉ định">{dateOnly(item.designated_date)}</td>
                    <td data-label="Trạng thái">
                      <span className={`status-badge ${item.status === "active" ? "status-active" : "status-inactive"}`}>
                        {statusLabels[item.status] ?? item.status}
                      </span>
                    </td>
                    <td data-label="Thao tác">
                      <div className="file-actions">
                        <button type="button" className="table-action" onClick={() => openEdit(item)}>
                          Sửa
                        </button>
                        <button
                          type="button"
                          className="delete-file-btn"
                          onClick={() => setDeleteTarget(item)}
                        >
                          Xóa
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {items.length === 0 && (
            <p className="empty-message">
              {search || entityTypeFilter !== "all" || activityFilter !== "all"
                || statusFilter !== "all" || countryFilter
                ? "Không tìm thấy đối tượng phù hợp."
                : "Chưa có đối tượng bị chỉ định nào."}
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

      {isDetailRoute && (
        <div className="entity-detail-panel">
          <div className="entity-detail-header">
            <h3>Thông tin chi tiết</h3>
            <button type="button" className="refresh-btn secondary-btn"
              onClick={() => navigate("/designated-entities", { replace: true })}>
              Đóng
            </button>
          </div>
          {detailLoading && <p>Đang tải thông tin...</p>}
          {detailError && <p className="error-message" role="alert">{detailError}</p>}
          {routeItem && (
            <>
              <div className="entity-detail-grid">
                <div><span>Tên đối tượng</span><strong>{routeItem.name}</strong></div>
                <div><span>Loại đối tượng</span><strong>{entityTypeLabels[routeItem.entity_type]}</strong></div>
                <div><span>Loại hoạt động</span><strong>{activityLabels[routeItem.activity_type]}</strong></div>
                <div><span>Trạng thái</span><strong>{statusLabels[routeItem.status]}</strong></div>
                <div><span>Quốc gia</span><strong>{routeItem.country_name || "—"}</strong></div>
                <div><span>Loại giấy tờ</span><strong>
                  {identificationTypeLabel(routeItem.entity_type, routeItem.identification_type)}
                </strong></div>
                <div><span>Số giấy tờ</span><strong>{routeItem.identification_no || "—"}</strong></div>
                <div><span>Ngày sinh</span><strong>{dateOnly(routeItem.date_of_birth)}</strong></div>
                <div><span>Nơi sinh</span><strong>{routeItem.place_of_birth || "—"}</strong></div>
                <div><span>Ngày chỉ định</span><strong>{dateOnly(routeItem.designated_date)}</strong></div>
                <div><span>Ngày gỡ chỉ định</span><strong>{dateOnly(routeItem.delisted_date)}</strong></div>
                <div className="detail-grid-wide"><span>Căn cứ chỉ định</span><strong>{routeItem.legal_document_title || "—"}</strong></div>
                <div className="detail-grid-wide"><span>Địa chỉ</span><strong>{routeItem.address || "—"}</strong></div>
                <div className="detail-grid-wide"><span>Lý do chỉ định</span><strong>{routeItem.reason || "—"}</strong></div>
              </div>
              {routeItem.aliases?.length > 0 && (
                <div className="alias-list">
                  <span>Bí danh / tên gọi khác</span>
                  <div>
                    {routeItem.aliases.map((alias) => <span key={alias} className="alias-chip">{alias}</span>)}
                  </div>
                </div>
              )}
              <div className="form-actions">
                <button type="button" className="refresh-btn" onClick={() => openEdit(routeItem)}>Sửa đối tượng</button>
              </div>
            </>
          )}
        </div>
      )}

      {deleteTarget && (
        <div className="modal-overlay">
          <div className="entry-form" role="dialog" aria-modal="true" aria-labelledby="delete-entity-title">
            <h3 id="delete-entity-title">Xác nhận xóa đối tượng</h3>
            <p>Bạn có chắc chắn muốn xóa <strong>{deleteTarget.name}</strong> không?</p>
            {deleteError && <p className="error-message" role="alert">{deleteError}</p>}
            <div className="form-actions">
              <button type="button" className="refresh-btn secondary-btn" disabled={deleting}
                onClick={() => setDeleteTarget(null)}>Hủy</button>
              <button type="button" className="delete-file-btn" disabled={deleting}
                onClick={() => void deleteEntity()}>
                {deleting ? "Đang xóa..." : "Xác nhận xóa"}
              </button>
            </div>
          </div>
        </div>
      )}

      {formOpen && (
        <div className="modal-overlay designated-modal">
          <form
            className="entry-form designated-form"
            role="dialog"
            aria-modal="true"
            aria-labelledby="entity-form-title"
            onSubmit={(event) => void save(event)}
          >
            <div className="entity-form-header">
              <div>
                <h3 id="entity-form-title">{isEditRoute ? "Sửa đối tượng bị chỉ định" : "Thêm đối tượng bị chỉ định"}</h3>
                <p>Nhập đầy đủ thông tin nhận dạng và căn cứ chỉ định.</p>
              </div>
            </div>

            <div className="entity-form-grid">
              <label>
                Loại đối tượng *
                <select value={form.entity_type} disabled={saving}
                  onChange={(event) => {
                    const entityType = event.target.value as EntityType;
                    const identificationType = identificationTypeOptions[entityType]
                      .some((option) => option.value === form.identification_type)
                      ? form.identification_type
                      : "";
                    setForm({ ...form, entity_type: entityType, identification_type: identificationType });
                  }}>
                  <option value="individual">Cá nhân</option>
                  <option value="organization">Tổ chức</option>
                </select>
              </label>
              <label>
                Loại hoạt động *
                <select value={form.activity_type} disabled={saving}
                  onChange={(event) => setForm({ ...form, activity_type: event.target.value as ActivityType })}>
                  <option value="proliferation">Liên quan phổ biến</option>
                  <option value="financing">Tài trợ phổ biến</option>
                  <option value="both">Cả hai</option>
                </select>
                <FieldError message={fieldErrors.activity_type} />
              </label>
              <label className="entity-grid-wide">
                Tên đối tượng *
                <input value={form.name} maxLength={255} disabled={saving}
                  className={fieldErrors.name ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.name)}
                  placeholder={form.entity_type === "individual" ? "Nhập họ tên..." : "Nhập tên tổ chức..."}
                  onChange={(event) => setForm({ ...form, name: event.target.value })} />
                <FieldError message={fieldErrors.name} />
              </label>
              <label>
                {form.entity_type === "individual" ? "Quốc gia / quốc tịch *" : "Quốc gia đăng ký *"}
                <select value={form.country_id} disabled={saving || catalogLoading}
                  className={fieldErrors.country_id ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.country_id)}
                  onChange={(event) => setForm({ ...form, country_id: event.target.value })}>
                  <option value="">Không xác định</option>
                  {countries.map((country) => (
                    <option key={country.id} value={country.id}>{country.name}</option>
                  ))}
                </select>
                <FieldError message={fieldErrors.country_id} />
              </label>
              <label>
                Căn cứ / văn bản pháp lý
                <select value={form.legal_document_id} disabled={saving || catalogLoading}
                  onChange={(event) => setForm({ ...form, legal_document_id: event.target.value })}>
                  <option value="">Chưa chọn</option>
                  {legalDocuments.map((document) => (
                    <option key={document.id} value={document.id}>
                      {document.title || document.name}
                    </option>
                  ))}
                </select>
              </label>

              {form.entity_type === "individual" && (
                <>
                  <label>Ngày sinh *
                    <input type="date" value={form.date_of_birth} disabled={saving}
                      className={fieldErrors.date_of_birth ? "field-invalid" : undefined}
                      aria-invalid={Boolean(fieldErrors.date_of_birth)}
                      max={new Date().toISOString().slice(0, 10)}
                      onChange={(event) => setForm({ ...form, date_of_birth: event.target.value })} />
                    <FieldError message={fieldErrors.date_of_birth} />
                  </label>
                  <label>Nơi sinh *
                    <input value={form.place_of_birth} maxLength={255} disabled={saving}
                      className={fieldErrors.place_of_birth ? "field-invalid" : undefined}
                      aria-invalid={Boolean(fieldErrors.place_of_birth)}
                      onChange={(event) => setForm({ ...form, place_of_birth: event.target.value })} />
                    <FieldError message={fieldErrors.place_of_birth} />
                  </label>
                </>
              )}

              <label>
                Loại giấy tờ
                <select value={form.identification_type} disabled={saving}
                  className={fieldErrors.identification_type ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.identification_type)}
                  onChange={(event) => setForm({ ...form, identification_type: event.target.value })}>
                  <option value="">Chọn loại giấy tờ</option>
                  {identificationTypeOptions[form.entity_type].map((option) => (
                    <option key={option.value} value={option.value}>{option.label}</option>
                  ))}
                </select>
                <FieldError message={fieldErrors.identification_type} />
              </label>
              <label>
                {form.entity_type === "individual"
                  ? "Số CCCD / hộ chiếu *"
                  : "Số đăng ký kinh doanh *"}
                <input value={form.identification_no} maxLength={100} disabled={saving}
                  className={fieldErrors.identification_no ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.identification_no)}
                  onChange={(event) => setForm({ ...form, identification_no: event.target.value })} />
                <FieldError message={fieldErrors.identification_no} />
              </label>
              <label>
                Ngày chỉ định
                <input type="date" value={form.designated_date} disabled={saving}
                  className={fieldErrors.designated_date ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.designated_date)}
                  onChange={(event) => setForm({ ...form, designated_date: event.target.value })} />
                <FieldError message={fieldErrors.designated_date} />
              </label>
              <label>
                Trạng thái *
                <select value={form.status} disabled={saving}
                  onChange={(event) => setForm({ ...form, status: event.target.value as EntityStatus,
                    delisted_date: event.target.value === "active" ? "" : form.delisted_date })}>
                  <option value="active">Đang có hiệu lực</option>
                  <option value="delisted">Đã gỡ chỉ định</option>
                </select>
              </label>
              {form.status === "delisted" && (
                <label>
                  Ngày gỡ chỉ định *
                  <input type="date" value={form.delisted_date} disabled={saving}
                    className={fieldErrors.delisted_date ? "field-invalid" : undefined}
                    aria-invalid={Boolean(fieldErrors.delisted_date)}
                    onChange={(event) => setForm({ ...form, delisted_date: event.target.value })} />
                  <FieldError message={fieldErrors.delisted_date} />
                </label>
              )}
              {form.status === "active" && fieldErrors.delisted_date && (
                <label>
                  Ngày gỡ chỉ định
                  <FieldError message={fieldErrors.delisted_date} />
                </label>
              )}
              <label className="entity-grid-wide">
                Địa chỉ
                <textarea rows={3} value={form.address} maxLength={2000} disabled={saving}
                  className={fieldErrors.address ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.address)}
                  onChange={(event) => setForm({ ...form, address: event.target.value })} />
                <FieldError message={fieldErrors.address} />
              </label>
              <label className="entity-grid-wide">
                Lý do chỉ định
                <textarea rows={3} value={form.reason} maxLength={5000} disabled={saving}
                  className={fieldErrors.reason ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.reason)}
                  onChange={(event) => setForm({ ...form, reason: event.target.value })} />
                <FieldError message={fieldErrors.reason} />
              </label>
              <label className="entity-grid-wide">
                Bí danh / tên gọi khác
                <textarea rows={3} value={form.aliases} maxLength={5000} disabled={saving}
                  className={fieldErrors.aliases ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.aliases)}
                  placeholder={"Mỗi bí danh nằm trên một dòng"}
                  onChange={(event) => setForm({ ...form, aliases: event.target.value })} />
                <FieldError message={fieldErrors.aliases} />
              </label>
            </div>

            {formError && <p className="error-message" role="alert">{formError}</p>}
            <div className="form-actions">
              <button type="button" className="refresh-btn secondary-btn" disabled={saving}
                onClick={() => navigate("/designated-entities", { replace: true })}>
                Hủy
              </button>
              <button type="submit" className="refresh-btn" disabled={saving}>
                {saving ? "Đang lưu..." : isEditRoute ? "Lưu thay đổi" : "Thêm đối tượng"}
              </button>
            </div>
          </form>
        </div>
      )}
    </section>
  );
}
