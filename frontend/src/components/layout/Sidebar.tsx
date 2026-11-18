type SidebarProps = {
    currentPage: string;
    onNavigate: (page: string) => void;
};

export default function Sidebar({
    currentPage,
    onNavigate,
}: SidebarProps) {
    const menus = [
      { id: "dashboard", label: "Tổng quan" },
      { id: "document-types", label: "Loại tài liệu" },
      { id: "documents", label: "Tài liệu kỹ thuật" },
      { id: "wmd-groups", label: "Nhóm phân loại VKHDHL" },
      { id: "wmd-types", label: "Loại VKHDHL" },
    ];
    return (
        <aside className="sidebar">
            <div className="sidebar-logo">
                <h2>VKHDHL</h2>
                <p>Quản lý tài khoản</p>
            </div>

            <nav className="sidebar-menu">
                {menus.map((menu) => (
                    <button
                    key={menu.id}
                    className={currentPage === menu.id? "active" :""}
                    onClick={() => onNavigate(menu.id)}>
                        {menu.label}
                    </button>
                ))}
            </nav>
        </aside>
    )
}