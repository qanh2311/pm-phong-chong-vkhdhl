import { useState } from "react";
import type { ReactNode } from "react";
import type { LoginUser } from "../../pages/LoginPage";

type SidebarProps = {
  currentPage: string;
  onNavigate: (page: string) => void;
  onLogout?: () => void;
  user: LoginUser;
};

type MenuItem = {
  id: string;
  label: string;
  icon: (props: { className?: string }) => ReactNode;
};

type MenuSection = {
  id: string;
  label: string;
  icon?: (props: { className?: string }) => ReactNode;
  items: MenuItem[];
};

// ==========================================
// CÁC BIỂU TƯỢNG SVG
// ==========================================

function DashboardIcon({ className = "menu-icon" }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <rect width="7" height="9" x="3" y="3" rx="1" />
      <rect width="7" height="5" x="14" y="3" rx="1" />
      <rect width="7" height="9" x="14" y="12" rx="1" />
      <rect width="7" height="5" x="3" y="16" rx="1" />
    </svg>
  );
}

function FolderDocIcon({ className = "menu-icon" }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M4 20h16a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.93a2 2 0 0 1-1.66-.9l-.82-1.2A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13c0 1.1.9 2 2 2Z" />
    </svg>
  );
}

function TagIcon({ className = "menu-icon" }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M12 2H2v10l9.29 9.29c.94.94 2.48.94 3.42 0l6.58-6.58c.94-.94.94-2.48 0-3.42L12 2Z" />
      <path d="M7 7h.01" />
    </svg>
  );
}

function FileTextIcon({ className = "menu-icon" }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M14.5 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7.5L14.5 2z" />
      <polyline points="14 2 14 8 20 8" />
      <line x1="16" x2="8" y1="13" y2="13" />
      <line x1="16" x2="8" y1="17" y2="17" />
      <line x1="10" x2="8" y1="9" y2="9" />
    </svg>
  );
}

function ShieldAlertIcon({ className = "menu-icon" }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10" />
      <line x1="12" x2="12" y1="8" y2="12" />
      <line x1="12" x2="12.01" y1="16" y2="16" />
    </svg>
  );
}

function BuildingIcon({ className = "menu-icon" }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <rect x="3" y="3" width="18" height="18" rx="2" />
      <path d="M9 21V9h6v12M9 9V3m6 6V3M7 13h2m6 0h2M7 17h2m6 0h2" />
    </svg>
  );
}

function LayersIcon({ className = "menu-icon" }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <polygon points="12 2 2 7 12 12 22 7 12 2" />
      <polyline points="2 17 12 22 22 17" />
      <polyline points="2 12 12 17 22 12" />
    </svg>
  );
}

function TargetIcon({ className = "menu-icon" }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <circle cx="12" cy="12" r="10" />
      <circle cx="12" cy="12" r="6" />
      <circle cx="12" cy="12" r="2" />
    </svg>
  );
}

function ChevronDownIcon({
  className = "chevron-icon",
}: {
  className?: string;
}) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <polyline points="6 9 12 15 18 9" />
    </svg>
  );
}

function ShieldLogoIcon({
  className = "logo-badge-icon",
}: {
  className?: string;
}) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10" />
      <path d="m9 12 2 2 4-4" />
    </svg>
  );
}

function LogOutIcon({ className = "action-icon" }: { className?: string }) {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
      <polyline points="16 17 21 12 16 7" />
      <line x1="21" x2="9" y1="12" y2="12" />
    </svg>
  );
}

// ==========================================
// CẤU HÌNH MENU
// ==========================================

const menuSections: MenuSection[] = [
  {
    id: "master-data",
    label: "Danh mục dùng chung",
    icon: LayersIcon,
    items: [{ id: "countries", label: "Quốc gia", icon: TagIcon }],
  },
  {
    id: "documents",
    label: "Quản lý tài liệu",
    icon: FolderDocIcon,
    items: [
      { id: "document-types", label: "Loại tài liệu", icon: TagIcon },
      { id: "documents", label: "Tài liệu kỹ thuật", icon: FileTextIcon },
    ],
  },
  {
    id: "legal",
    label: "Văn bản pháp luật",
    icon: FileTextIcon,
    items: [
      {
        id: "legal-doc-types",
        label: "Loại văn bản pháp lý",
        icon: TagIcon,
      },
      {
        id: "issuing-authorities",
        label: "Cơ quan ban hành",
        icon: FileTextIcon,
      },
      {
        id: "legal-documents",
        label: "Văn bản pháp lý",
        icon: FolderDocIcon,
      },
    ],
  },
  {
    id: "wmd",
    label: "Vũ khí hủy diệt hàng loạt",
    icon: ShieldAlertIcon,
    items: [
      { id: "wmd-groups", label: "Nhóm phân loại VKHDHL", icon: LayersIcon },
      { id: "wmd-types", label: "Loại vũ khí hủy diệt", icon: TargetIcon },
    ],
  },
  {
    id: "dual-use",
    label: "Hàng hóa lưỡng dụng",
    icon: LayersIcon,
    items: [
      {
        id: "dual-use-groups",
        label: "Nhóm hàng hóa lưỡng dụng",
        icon: TagIcon,
      },
      {
        id: "dual-use-goods",
        label: "Hàng hóa lưỡng dụng",
        icon: TargetIcon,
      },
    ],
  },
  {
    id: "designated",
    label: "Đối tượng bị chỉ định",
    icon: ShieldAlertIcon,
    items: [
      {
        id: "designated-entities",
        label: "Cá nhân, tổ chức bị chỉ định",
        icon: BuildingIcon,
      },
    ],
  },
];

// ==========================================
// COMPONENT SIDEBAR CHÍNH
// ==========================================

export default function Sidebar({
  currentPage,
  onNavigate,
  onLogout,
  user,
}: SidebarProps) {
  const [openSections, setOpenSections] = useState<Record<string, boolean>>({
    "master-data": true,
    documents: true,
    legal: true,
    wmd: true,
    designated: true,
  });

  const toggleSection = (sectionId: string) => {
    setOpenSections((prev) => ({
      ...prev,
      [sectionId]: !prev[sectionId],
    }));
  };

  const handleLogout = () => {
    if (onLogout) {
      onLogout();
    } else {
      alert("Đăng xuất tài khoản thành công!");
    }
  };

  return (
    <aside className="sidebar">
      {/* Header Logo & Tên ứng dụng */}
      <div className="sidebar-logo">
        <div className="logo-badge">
          <ShieldLogoIcon className="logo-badge-icon" />
        </div>
        <div className="logo-info">
          <div className="logo-title-row">
            <h2 className="logo-title">VKHDHL</h2>
            <span className="logo-tag">PRO</span>
          </div>
          <p className="logo-subtitle">Hệ thống phòng chống VKHDHL</p>
        </div>
      </div>

      {/* Menu Điều Hướng */}
      <nav className="sidebar-menu" aria-label="Điều hướng chính">
        <div className="sidebar-single-item">
          <button
            className={`sidebar-link${currentPage === "dashboard" ? " active" : ""}`}
            aria-current={currentPage === "dashboard" ? "page" : undefined}
            onClick={() => onNavigate("dashboard")}
          >
            <DashboardIcon className="menu-icon" />
            <span className="link-text">Tổng quan</span>
            {currentPage === "dashboard" && <span className="active-dot" />}
          </button>
        </div>

        {menuSections.map((section) => {
          const isOpen = openSections[section.id] ?? true;
          const SectionIcon = section.icon;
          const hasActiveChild = section.items.some(
            (item) => item.id === currentPage,
          );

          return (
            <div
              className={`sidebar-section ${isOpen ? "is-open" : "is-collapsed"} ${
                hasActiveChild ? "has-active" : ""
              }`}
              key={section.id}
            >
              <button
                type="button"
                className="sidebar-section-header"
                onClick={() => toggleSection(section.id)}
                aria-expanded={isOpen}
              >
                <div className="section-title-wrap">
                  {SectionIcon && <SectionIcon className="section-lead-icon" />}
                  <span className="sidebar-section-title">{section.label}</span>
                </div>
                <ChevronDownIcon
                  className={`chevron-icon ${isOpen ? "rotate" : ""}`}
                />
              </button>

              <div className="sidebar-section-links-wrapper">
                <div className="sidebar-section-links">
                  {section.items.map((item) => {
                    const ItemIcon = item.icon;
                    const isActive = currentPage === item.id;

                    return (
                      <button
                        key={item.id}
                        className={`sidebar-link sub-link${isActive ? " active" : ""}`}
                        aria-current={isActive ? "page" : undefined}
                        onClick={() => onNavigate(item.id)}
                      >
                        <ItemIcon className="menu-icon" />
                        <span className="link-text">{item.label}</span>
                        {isActive && <span className="active-indicator" />}
                      </button>
                    );
                  })}
                </div>
              </div>
            </div>
          );
        })}
      </nav>

      {/* Footer người dùng */}
      <div className="sidebar-footer">
        <div className="user-profile">
          <div className="user-avatar-wrap">
            <div className="user-avatar">AD</div>
            <span className="user-status-dot" title="Đang trực tuyến" />
          </div>
          <div className="user-info">
            <p className="user-name">{user.full_name || user.username}</p>
            <p className="user-role">{user.username}</p>
          </div>
        </div>

        <button
          type="button"
          className="logout-button"
          onClick={handleLogout}
          title="Đăng xuất khỏi hệ thống"
          aria-label="Đăng xuất"
        >
          <LogOutIcon className="action-icon" />
        </button>
      </div>
    </aside>
  );
}
