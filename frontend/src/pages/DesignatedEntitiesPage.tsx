import { useEffect, useRef, useState } from "react";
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
  code?: string;
  is_active?: boolean;
  status?: string;
  effective_date?: string | null;
  expiry_date?: string | null;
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

function dateTime(value: string | null) {
  if (!value) return "—";
  const date = new Date(value);
  return Number.isNaN(date.getTime())
    ? "—"
    : new Intl.DateTimeFormat("vi-VN", { dateStyle: "medium", timeStyle: "short" }).format(date);
}

function identificationTypeLabel(entityType: EntityType, value: string | null) {
  if (!value) return "—";
  return identificationTypeOptions[entityType].find((option) => option.value === value)?.label ?? value;
}

function normalizeWhitespace(value: string) {
  return value.trim().replace(/\s+/gu, " ");
}

function runeLength(value: string) {
  return Array.from(value).length;
}

function normalizeIdentificationNumber(value: string) {
  return value.replace(/\s/gu, "").toUpperCase();
}

function localDateValue(date = new Date()) {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

function isValidDate(value: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
  const date = new Date(`${value}T00:00:00`);
  return !Number.isNaN(date.getTime()) && localDateValue(date) === value;
}

function isActiveLegalDocument(document: CatalogItem) {
  if (document.status !== "effective") return false;
  const today = localDateValue();
  return (!document.effective_date || document.effective_date.slice(0, 10) <= today)
    && (!document.expiry_date || document.expiry_date.slice(0, 10) >= today);
}

function isValidIdentifierNumber(entityType: EntityType, type: string, value: string) {
  if (entityType === "individual") {
    switch (type) {
      case "national_id":
        return /^\d{12}$/.test(value);
      case "identity_card":
        return /^(?:\d{9}|\d{12})$/.test(value);
      case "passport":
        return /^[A-Z0-9]{6,15}$/.test(value);
      case "other_national_id":
      case "other":
        return /^[\p{L}\p{N}/-]{4,30}$/u.test(value);
      default:
        return false;
    }
  }

  switch (type) {
    case "tax_id":
    case "business_id":
      return /^\d{10}(?:-\d{3})?$/.test(value);
    case "business_registration":
    case "establishment_license":
    case "organization_registration":
    case "other":
      return /^[\p{L}\p{N}/.-]{4,50}$/u.test(value);
    default:
      return false;
  }
}

function normalizeAliases(value: string) {
  const aliases: string[] = [];
  const seen = new Set<string>();
  for (const line of value.split(/\r?\n/)) {
    const alias = normalizeWhitespace(line);
    const key = alias.toLowerCase();
    if (!alias || seen.has(key)) continue;
    seen.add(key);
    aliases.push(alias);
  }
  return aliases;
}

function validateEntityForm(
  form: EntityForm,
  countries: CatalogItem[],
  legalDocuments: CatalogItem[],
): EntityFieldErrors {
  const errors: EntityFieldErrors = {};
  const entityTypes: EntityType[] = ["individual", "organization"];
  const activityTypes: ActivityType[] = ["proliferation", "financing", "both"];
  const statuses: EntityStatus[] = ["active", "delisted"];

  if (!entityTypes.includes(form.entity_type)) {
    errors.entity_type = "Vui lòng chọn loại đối tượng.";
  }
  if (!activityTypes.includes(form.activity_type)) {
    errors.activity_type = "Vui lòng chọn loại hoạt động.";
  }

  const name = normalizeWhitespace(form.name);
  if (runeLength(name) > 255) {
    errors.name = "Tên không được vượt quá 255 ký tự";
  } else if (runeLength(name) < 2
    || !/\p{L}/u.test(name)
    || !/^[\p{L}\p{N}\s.,\-&'()]+$/u.test(name)) {
    errors.name = "Tên phải từ 2–255 ký tự và chứa chữ cái.";
  }

  const countryID = Number(form.country_id);
  if (!form.country_id || !Number.isSafeInteger(countryID)
    || !countries.some((country) => country.id === countryID)) {
    errors.country_id = "Vui lòng chọn quốc gia.";
  }
  if (form.legal_document_id) {
    const legalDocumentID = Number(form.legal_document_id);
    if (!Number.isSafeInteger(legalDocumentID)
      || !legalDocuments.some((document) =>
        document.id === legalDocumentID && isActiveLegalDocument(document))) {
      errors.legal_document_id = "Vui lòng chọn văn bản pháp lý còn hiệu lực.";
    }
  }
  if (!statuses.includes(form.status)) {
    errors.status = "Vui lòng chọn trạng thái.";
  }

  const today = localDateValue();
  if (!form.designated_date || !isValidDate(form.designated_date)
    || form.designated_date > today) {
    errors.designated_date = "Ngày chỉ định không hợp lệ.";
  }
  if (form.status === "delisted") {
    if (!form.delisted_date) {
      errors.delisted_date = "Vui lòng nhập ngày gỡ";
    } else if (!isValidDate(form.delisted_date)
      || form.delisted_date < form.designated_date) {
      errors.delisted_date = "Ngày gỡ phải sau ngày chỉ định.";
    }
  } else if (form.delisted_date) {
    errors.delisted_date = "Ngày gỡ chỉ được nhập khi trạng thái đã gỡ chỉ định.";
  }

  if (form.entity_type === "individual") {
    if (!form.date_of_birth || !isValidDate(form.date_of_birth)) {
      errors.date_of_birth = "Ngày sinh không hợp lệ.";
    } else {
      const oldest = new Date();
      oldest.setFullYear(oldest.getFullYear() - 120);
      if (form.date_of_birth > today) {
        errors.date_of_birth = "Ngày sinh không được ở tương lai.";
      } else if (form.date_of_birth < localDateValue(oldest)) {
        errors.date_of_birth = "Tuổi không được vượt quá 120 năm.";
      }
    }
    const placeOfBirth = normalizeWhitespace(form.place_of_birth);
    if (runeLength(placeOfBirth) < 2 || runeLength(placeOfBirth) > 255) {
      errors.place_of_birth = "Nơi sinh phải từ 2–255 ký tự";
    }
  }

  const identificationType = form.identification_type.trim();
  const validTypes = identificationTypeOptions[form.entity_type] ?? [];
  if (!identificationType) {
    errors.identification_type = "Vui lòng chọn loại giấy tờ.";
  } else if (!validTypes.some((option) => option.value === identificationType)) {
    errors.identification_type = "Loại giấy tờ không phù hợp với loại đối tượng.";
  }
  const identificationNo = normalizeIdentificationNumber(form.identification_no);
  if (!identificationNo) {
    errors.identification_no = "Vui lòng nhập số giấy tờ.";
  } else if (identificationType
    && !isValidIdentifierNumber(form.entity_type, identificationType, identificationNo)) {
    errors.identification_no = "Số giấy tờ không đúng định dạng.";
  }

  if (runeLength(form.address.trim()) > 500) {
    errors.address = "Địa chỉ không được vượt quá 500 ký tự";
  }
  if (runeLength(form.reason.trim()) > 1000) {
    errors.reason = "Lý do chỉ định không được vượt quá 1000 ký tự";
  }

  const aliases = normalizeAliases(form.aliases);
  if (aliases.length > 20) {
    errors.aliases = "Tối đa 20 bí danh.";
  } else if (aliases.some((alias) => runeLength(alias) > 255)) {
    errors.aliases = "Mỗi dòng 1 bí danh, tối đa 255 ký tự.";
  } else if (aliases.some((alias) => alias.toLowerCase() === name.toLowerCase())) {
    errors.aliases = "Bí danh không được trùng tên đối tượng.";
  }

  return errors;
}

function isUnknownCountry(country: CatalogItem | undefined) {
  if (!country) return false;
  return ["unknown", "không xác định"].includes(country.name.trim().toLowerCase())
    || ["xx", "zz", "unk"].includes((country.code ?? "").toLowerCase());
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
  const [detailNotFound, setDetailNotFound] = useState(false);

  const [form, setForm] = useState<EntityForm>(emptyForm);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState("");
  const [fieldErrors, setFieldErrors] = useState<EntityFieldErrors>({});
  const [softDuplicates, setSoftDuplicates] = useState<{ id: number; name: string }[]>([]);
  const formRef = useRef<HTMLFormElement>(null);
  const savingRef = useRef(false);
  const softDuplicateConfirmedRef = useRef(false);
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
  const selectedCountry = countries.find((country) => country.id === Number(form.country_id));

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
          apiFetch("/api/countries?status=all&reference=true", { signal: controller.signal }),
          apiFetch("/api/legal-documents?status=effective&reference=true", { signal: controller.signal }),
        ]);
        if (!countryRes.ok || !documentRes.ok) {
          throw new Error(await apiErrorMessage(countryRes.ok ? documentRes : countryRes, "Không thể tải dữ liệu danh mục"));
        }
        const countriesData: unknown = await countryRes.json();
        const documentsData: unknown = await documentRes.json();
        if (!Array.isArray(countriesData) || !countriesData.every(isCatalogItem)) {
          throw new Error("Dữ liệu quốc gia không hợp lệ");
        }
        const documentItems = Array.isArray(documentsData)
          ? documentsData
          : typeof documentsData === "object" && documentsData !== null
            && "data" in documentsData && Array.isArray(documentsData.data)
            ? documentsData.data
            : null;
        if (!documentItems || !documentItems.every(isCatalogItem)) {
          throw new Error("Dữ liệu văn bản pháp lý không hợp lệ");
        }
        if (!controller.signal.aborted) {
          setCountries(countriesData);
          setLegalDocuments(documentItems.filter(isActiveLegalDocument));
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
      setDetailNotFound(false);
      try {
        const response = await apiFetch(`/api/designated-entities/${parsedRouteId}`, { signal: controller.signal });
        if (response.status === 404) {
          if (!controller.signal.aborted) setDetailNotFound(true);
          return;
        }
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
      setFieldErrors({});
      setSoftDuplicates([]);
      softDuplicateConfirmedRef.current = false;
      setNotice("");
    } else if (isEditRoute && routeItem) {
      setForm({
        entity_type: routeItem.entity_type,
        activity_type: routeItem.activity_type,
        name: routeItem.name,
        country_id: routeItem.country_id ? String(routeItem.country_id) : "",
        legal_document_id: routeItem.legal_document_id ? String(routeItem.legal_document_id) : "",
        date_of_birth: routeItem.entity_type === "individual" && routeItem.date_of_birth
          ? routeItem.date_of_birth.slice(0, 10)
          : "",
        place_of_birth: routeItem.entity_type === "individual" ? routeItem.place_of_birth ?? "" : "",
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
      setFieldErrors({});
      setSoftDuplicates([]);
      softDuplicateConfirmedRef.current = false;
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

  function updateFormField<K extends keyof EntityForm>(field: K, value: EntityForm[K]) {
    const nextForm = { ...form, [field]: value };
    const validation = validateEntityForm(nextForm, countries, legalDocuments);
    setForm(nextForm);
    setFieldErrors((current) => {
      const nextErrors = { ...current, [field]: validation[field as keyof EntityFieldErrors] };
      for (const key of Object.keys(current) as (keyof EntityFieldErrors)[]) {
        if (current[key]) nextErrors[key] = validation[key];
      }
      return nextErrors;
    });
    setSoftDuplicates([]);
    softDuplicateConfirmedRef.current = false;
  }

  function changeEntityType(entityType: EntityType) {
    setForm({
      ...form,
      entity_type: entityType,
      date_of_birth: "",
      place_of_birth: "",
      identification_type: "",
      identification_no: "",
    });
    setFieldErrors((current) => ({
      ...current,
      entity_type: undefined,
      date_of_birth: undefined,
      place_of_birth: undefined,
      identification_type: undefined,
      identification_no: undefined,
    }));
    setSoftDuplicates([]);
    softDuplicateConfirmedRef.current = false;
  }

  function validateField<K extends keyof EntityForm>(field: K, value?: EntityForm[K]) {
    const formToValidate = value === undefined ? form : { ...form, [field]: value };
    const validation = validateEntityForm(formToValidate, countries, legalDocuments);
    setFieldErrors((current) => ({ ...current, [field]: validation[field] }));
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (savingRef.current) return;

    setFormError("");
    setNotice("");

    const nextErrors = validateEntityForm(form, countries, legalDocuments);
    setFieldErrors(nextErrors);
    if (Object.keys(nextErrors).length > 0) {
      setFormError("Vui lòng kiểm tra và sửa các trường được đánh dấu màu đỏ.");
      window.requestAnimationFrame(() => {
        formRef.current
          ?.querySelector<HTMLElement>('[aria-invalid="true"]:not(:disabled)')
          ?.focus();
      });
      return;
    }

    const payload = {
      entity_type: form.entity_type,
      activity_type: form.activity_type,
      name: normalizeWhitespace(form.name),
      country_id: Number(form.country_id),
      legal_document_id: form.legal_document_id ? Number(form.legal_document_id) : null,
      ...(form.entity_type === "individual" ? {
        date_of_birth: form.date_of_birth,
        place_of_birth: normalizeWhitespace(form.place_of_birth),
      } : {}),
      identification_type: form.identification_type.trim(),
      identification_no: normalizeIdentificationNumber(form.identification_no),
      address: form.address.trim() || null,
      reason: form.reason.trim() || null,
      designated_date: form.designated_date,
      delisted_date: form.status === "delisted" ? form.delisted_date : null,
      status: form.status,
      aliases: normalizeAliases(form.aliases),
    };

    const editing = isEditRoute && routeItem !== null;
    const skipSoftDuplicateCheck = softDuplicateConfirmedRef.current;
    softDuplicateConfirmedRef.current = false;
    savingRef.current = true;
    setSaving(true);
    setSoftDuplicates([]);
    try {
      if (!skipSoftDuplicateCheck) {
        const duplicateResponse = await apiFetch("/api/designated-entities/soft-duplicates", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            entity_type: payload.entity_type,
            name: payload.name,
            country_id: payload.country_id,
            date_of_birth: form.entity_type === "individual" ? form.date_of_birth : null,
            exclude_id: editing ? routeItem.id : 0,
          }),
        });
        if (!duplicateResponse.ok) {
          throw new Error(await apiErrorMessage(duplicateResponse, "Không thể kiểm tra đối tượng tương tự"));
        }
        const duplicateData: unknown = await duplicateResponse.json();
        if (!Array.isArray(duplicateData)
          || !duplicateData.every((item) =>
            typeof item === "object" && item !== null
            && "id" in item && typeof item.id === "number"
            && "name" in item && typeof item.name === "string")) {
          throw new Error("Dữ liệu kiểm tra đối tượng tương tự không hợp lệ");
        }
        if (duplicateData.length > 0) {
          setSoftDuplicates(duplicateData);
          return;
        }
      }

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
      if (/tên|name/i.test(message)) serverErrors.name = message;
      if (/loại đối tượng/i.test(message)) serverErrors.entity_type = message;
      if (/loại hoạt động|activity_type/i.test(message)) serverErrors.activity_type = message;
      if (/quốc gia|country/i.test(message)) serverErrors.country_id = message;
      if (/văn bản pháp lý/i.test(message)) serverErrors.legal_document_id = message;
      if (/trạng thái/i.test(message)) serverErrors.status = message;
      if (/ngày sinh/i.test(message)) serverErrors.date_of_birth = message;
      if (/nơi sinh/i.test(message)) serverErrors.place_of_birth = message;
      if (/loại giấy tờ/i.test(message)) serverErrors.identification_type = message;
      if (/số giấy tờ|số cccd|số đăng ký kinh doanh/i.test(message)) {
        serverErrors.identification_no = message;
      }
      if (/địa chỉ/i.test(message)) serverErrors.address = message;
      if (/lý do/i.test(message)) serverErrors.reason = message;
      if (/ngày chỉ định/i.test(message)) serverErrors.designated_date = message;
      if (/ngày gỡ/i.test(message)) serverErrors.delisted_date = message;
      if (/bí danh/i.test(message)) serverErrors.aliases = message;
      setFieldErrors((current) => ({ ...current, ...serverErrors }));
      if (Object.keys(serverErrors).length > 0) {
        window.requestAnimationFrame(() => {
          formRef.current
            ?.querySelector<HTMLElement>('[aria-invalid="true"]:not(:disabled)')
            ?.focus();
        });
      }
    } finally {
      savingRef.current = false;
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
          <h2>{isDetailRoute ? "Chi tiết đối tượng bị chỉ định" : "Danh sách cá nhân, tổ chức bị chỉ định"}</h2>
          {!isDetailRoute && <p>Quản lý đối tượng liên quan đến phổ biến và tài trợ phổ biến VKHDHL.</p>}
        </div>
        <div className="types-actions">
          {isDetailRoute ? (
            <button type="button" className="refresh-btn secondary-btn"
              onClick={() => navigate("/designated-entities", { replace: true })}>
              Quay lại danh sách
            </button>
          ) : (
            <>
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
            </>
          )}
        </div>
      </div>

      {!isDetailRoute && notice && <p className="success-message" role="status">{notice}</p>}

      {!isDetailRoute && <div className="list-filters designated-filters">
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
      </div>}

      {!isDetailRoute && catalogError && <p className="error-message" role="alert">{catalogError}</p>}
      {!isDetailRoute && loading && <p>Đang tải dữ liệu...</p>}
      {!isDetailRoute && error && <p className="error-message" role="alert">{error}</p>}

      {!isDetailRoute && !loading && !error && (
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
                        <button type="button" className="table-action" onClick={() => openDetail(item)}>
                          Xem
                        </button>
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
          </div>
          {isValidRouteId && detailLoading && <p>Đang tải thông tin...</p>}
          {(detailNotFound || !isValidRouteId)
            && <p className="error-message" role="alert">Không tìm thấy đối tượng bị chỉ định.</p>}
          {isValidRouteId && detailError && <p className="error-message" role="alert">{detailError}</p>}
          {routeItem && (
            <>
              <div className="entity-detail-grid">
                <div><span>Mã đối tượng</span><strong>{routeItem.id}</strong></div>
                <div><span>Tên đối tượng</span><strong>{routeItem.name}</strong></div>
                <div><span>Loại đối tượng</span><strong>{entityTypeLabels[routeItem.entity_type]}</strong></div>
                <div><span>Loại hoạt động</span><strong>{activityLabels[routeItem.activity_type]}</strong></div>
                <div><span>Trạng thái</span><strong>{statusLabels[routeItem.status]}</strong></div>
                <div><span>Quốc gia</span><strong>
                  {routeItem.country_name || (routeItem.country_id ? `Mã quốc gia ${routeItem.country_id}` : "—")}
                </strong></div>
                <div><span>Loại giấy tờ</span><strong>
                  {identificationTypeLabel(routeItem.entity_type, routeItem.identification_type)}
                </strong></div>
                <div><span>Số giấy tờ</span><strong>{routeItem.identification_no || "—"}</strong></div>
                {routeItem.entity_type === "individual" && (
                  <>
                    <div><span>Ngày sinh</span><strong>{dateOnly(routeItem.date_of_birth)}</strong></div>
                    <div><span>Nơi sinh</span><strong>{routeItem.place_of_birth || "—"}</strong></div>
                  </>
                )}
                <div><span>Ngày chỉ định</span><strong>{dateOnly(routeItem.designated_date)}</strong></div>
                <div><span>Ngày gỡ chỉ định</span><strong>{dateOnly(routeItem.delisted_date)}</strong></div>
                <div className="detail-grid-wide"><span>Căn cứ chỉ định</span><strong>
                  {routeItem.legal_document_title
                    || (routeItem.legal_document_id ? `Mã văn bản ${routeItem.legal_document_id}` : "—")}
                </strong></div>
                <div className="detail-grid-wide"><span>Địa chỉ</span><strong>{routeItem.address || "—"}</strong></div>
                <div className="detail-grid-wide"><span>Lý do chỉ định</span><strong>{routeItem.reason || "—"}</strong></div>
                <div><span>Ngày tạo</span><strong>{dateTime(routeItem.created_at)}</strong></div>
                <div><span>Cập nhật lần cuối</span><strong>{dateTime(routeItem.updated_at)}</strong></div>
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
            ref={formRef}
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
                  className={fieldErrors.entity_type ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.entity_type)}
                  aria-required="true"
                  onBlur={() => validateField("entity_type")}
                  onChange={(event) => changeEntityType(event.target.value as EntityType)}>
                  <option value="individual">Cá nhân</option>
                  <option value="organization">Tổ chức</option>
                </select>
                <FieldError message={fieldErrors.entity_type} />
              </label>
              <label>
                Loại hoạt động *
                <select value={form.activity_type} disabled={saving}
                  className={fieldErrors.activity_type ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.activity_type)}
                  aria-required="true"
                  onBlur={() => validateField("activity_type")}
                  onChange={(event) => updateFormField("activity_type", event.target.value as ActivityType)}>
                  <option value="proliferation">Liên quan phổ biến</option>
                  <option value="financing">Tài trợ phổ biến</option>
                  <option value="both">Cả hai</option>
                </select>
                <FieldError message={fieldErrors.activity_type} />
              </label>
              <label className="entity-grid-wide">
                Tên đối tượng *
                <input value={form.name} disabled={saving}
                  className={fieldErrors.name ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.name)}
                  aria-required="true"
                  placeholder={form.entity_type === "individual" ? "Nhập họ tên..." : "Nhập tên tổ chức..."}
                  onBlur={() => validateField("name")}
                  onChange={(event) => updateFormField("name", event.target.value)} />
                <FieldError message={fieldErrors.name} />
              </label>
              <label>
                Quốc gia *
                <select value={form.country_id} disabled={saving || catalogLoading}
                  className={fieldErrors.country_id ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.country_id)}
                  aria-required="true"
                  onBlur={() => validateField("country_id")}
                  onChange={(event) => updateFormField("country_id", event.target.value)}>
                  <option value="">Chọn quốc gia</option>
                  {countries.map((country) => (
                    <option key={country.id} value={country.id}>{country.name}</option>
                  ))}
                </select>
                <FieldError message={fieldErrors.country_id} />
                {isUnknownCountry(selectedCountry)
                  && <span className="form-warning" role="status">Quốc gia chưa xác định; bạn vẫn có thể lưu đối tượng.</span>}
              </label>
              <label>
                Căn cứ / văn bản pháp lý
                <select value={form.legal_document_id} disabled={saving || catalogLoading}
                  className={fieldErrors.legal_document_id ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.legal_document_id)}
                  onBlur={(event) => validateField("legal_document_id", event.currentTarget.value)}
                  onChange={(event) => updateFormField("legal_document_id", event.target.value)}>
                  <option value="">Chưa chọn</option>
                  {form.legal_document_id
                    && !legalDocuments.some((document) => document.id === Number(form.legal_document_id))
                    && (
                      <option value={form.legal_document_id}>
                        {routeItem?.legal_document_id === Number(form.legal_document_id)
                          && routeItem.legal_document_title
                          ? routeItem.legal_document_title
                          : `Mã văn bản ${form.legal_document_id}`} (không có trong danh sách hiện hành)
                      </option>
                    )}
                  {legalDocuments.map((document) => (
                    <option key={document.id} value={document.id}>
                      {document.title || document.name}
                    </option>
                  ))}
                </select>
                <FieldError message={fieldErrors.legal_document_id} />
              </label>

              {form.entity_type === "individual" && (
                <>
                  <label>Ngày sinh *
                    <input type="date" value={form.date_of_birth} disabled={saving}
                      className={fieldErrors.date_of_birth ? "field-invalid" : undefined}
                      aria-invalid={Boolean(fieldErrors.date_of_birth)}
                      aria-required="true"
                      max={localDateValue()}
                      onBlur={() => validateField("date_of_birth")}
                      onChange={(event) => updateFormField("date_of_birth", event.target.value)} />
                    <FieldError message={fieldErrors.date_of_birth} />
                  </label>
                  <label>Nơi sinh *
                    <input value={form.place_of_birth} disabled={saving}
                      className={fieldErrors.place_of_birth ? "field-invalid" : undefined}
                      aria-invalid={Boolean(fieldErrors.place_of_birth)}
                      aria-required="true"
                      onBlur={() => validateField("place_of_birth")}
                      onChange={(event) => updateFormField("place_of_birth", event.target.value)} />
                    <FieldError message={fieldErrors.place_of_birth} />
                  </label>
                </>
              )}

              <label>
                Loại giấy tờ *
                <select value={form.identification_type} disabled={saving}
                  className={fieldErrors.identification_type ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.identification_type)}
                  aria-required="true"
                  onBlur={() => validateField("identification_type")}
                  onChange={(event) => updateFormField("identification_type", event.target.value)}>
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
                  aria-required="true"
                  onBlur={() => validateField("identification_no")}
                  onChange={(event) => updateFormField("identification_no", event.target.value)} />
                <FieldError message={fieldErrors.identification_no} />
              </label>
              <label>
                Ngày chỉ định *
                <input type="date" value={form.designated_date} disabled={saving}
                  className={fieldErrors.designated_date ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.designated_date)}
                  aria-required="true"
                  max={localDateValue()}
                  onBlur={() => validateField("designated_date")}
                  onChange={(event) => updateFormField("designated_date", event.target.value)} />
                <FieldError message={fieldErrors.designated_date} />
              </label>
              <label>
                Trạng thái *
                <select value={form.status} disabled={saving}
                  className={fieldErrors.status ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.status)}
                  aria-required="true"
                  onBlur={() => validateField("status")}
                  onChange={(event) => {
                    const status = event.target.value as EntityStatus;
                    updateFormField("status", status);
                    if (status === "active") {
                      setForm((current) => ({ ...current, delisted_date: "" }));
                      setFieldErrors((current) => ({ ...current, delisted_date: undefined }));
                    }
                  }}>
                  <option value="active">Đang có hiệu lực</option>
                  <option value="delisted">Đã gỡ chỉ định</option>
                </select>
                <FieldError message={fieldErrors.status} />
              </label>
              {form.status === "delisted" && (
                <label>
                  Ngày gỡ chỉ định *
                  <input type="date" value={form.delisted_date} disabled={saving}
                    className={fieldErrors.delisted_date ? "field-invalid" : undefined}
                    aria-invalid={Boolean(fieldErrors.delisted_date)}
                    aria-required="true"
                    min={form.designated_date || undefined}
                    onBlur={() => validateField("delisted_date")}
                    onChange={(event) => updateFormField("delisted_date", event.target.value)} />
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
                <textarea rows={3} value={form.address} disabled={saving}
                  className={fieldErrors.address ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.address)}
                  onBlur={() => validateField("address")}
                  onChange={(event) => updateFormField("address", event.target.value)} />
                <FieldError message={fieldErrors.address} />
              </label>
              <label className="entity-grid-wide">
                Lý do chỉ định
                <textarea rows={3} value={form.reason} disabled={saving}
                  className={fieldErrors.reason ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.reason)}
                  onBlur={() => validateField("reason")}
                  onChange={(event) => updateFormField("reason", event.target.value)} />
                <FieldError message={fieldErrors.reason} />
              </label>
              <label className="entity-grid-wide">
                Bí danh / tên gọi khác
                <textarea rows={3} value={form.aliases} maxLength={6000} disabled={saving}
                  className={fieldErrors.aliases ? "field-invalid" : undefined}
                  aria-invalid={Boolean(fieldErrors.aliases)}
                  placeholder={"Mỗi bí danh nằm trên một dòng"}
                  onBlur={() => validateField("aliases")}
                  onChange={(event) => updateFormField("aliases", event.target.value)} />
                <FieldError message={fieldErrors.aliases} />
              </label>
            </div>

            {formError && <p className="error-message" role="alert">{formError}</p>}
            {softDuplicates.length > 0 && (
              <div className="form-warning" role="status">
                <p>
                  {form.entity_type === "individual"
                    ? "Đã có cá nhân khác cùng tên và ngày sinh. Vui lòng kiểm tra trước khi tiếp tục:"
                    : "Có tổ chức khác cùng tên và quốc gia. Vui lòng kiểm tra trước khi tiếp tục:"}
                </p>
                <ul>
                  {softDuplicates.map((duplicate) => (
                    <li key={duplicate.id}>{duplicate.name} (#{duplicate.id})</li>
                  ))}
                </ul>
                <div className="form-actions">
                  <button type="button" className="refresh-btn secondary-btn"
                    onClick={() => setSoftDuplicates([])}>
                    Quay lại chỉnh sửa
                  </button>
                  <button type="button" className="refresh-btn" disabled={saving}
                    onClick={() => {
                      softDuplicateConfirmedRef.current = true;
                      formRef.current?.requestSubmit();
                    }}>
                    Tiếp tục lưu
                  </button>
                </div>
              </div>
            )}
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
