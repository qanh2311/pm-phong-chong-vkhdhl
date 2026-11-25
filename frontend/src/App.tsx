import { useState } from "react";
import DashboardLayout from "./layouts/DashboardLayout";
import DocumentTypesPage from "./pages/documents/DocumentTypesPage";
import DocumentsPage from "./pages/documents/DocumentsPage";
import WMDGroupsPage from "./pages/wmd/WMDGroupsPage";
import WMDTypesPage from "./pages/wmd/WMDTypesPage";
import DualUseGroupsPage from "./pages/dualUse/DualUseGroupsPage";


import "./App.css";
import DualUseGoodsPage from "./pages/dualUse/DualUseGoodsPage";
import LoginPage, { type LoginUser } from "./pages/LoginPage";

function App() {
  const [page, setPage] = useState("dashboard");
  const [user, setUser] = useState<LoginUser | null>(() => {
    const stored = sessionStorage.getItem("login_user");
    if (!stored) return null;
    try {
      return JSON.parse(stored) as LoginUser;
    } catch {
      sessionStorage.removeItem("login_user");
      sessionStorage.removeItem("access_token");
      return null;
    }
  });

  const handleLogin = (nextUser: LoginUser, accessToken: string) => {
    sessionStorage.setItem("login_user", JSON.stringify(nextUser));
    sessionStorage.setItem("access_token", accessToken);
    setUser(nextUser);
  };

  const handleLogout = () => {
    sessionStorage.removeItem("login_user");
    sessionStorage.removeItem("access_token");
    setUser(null);
  };

  if (!user) {
    return <LoginPage onLogin={handleLogin} />;
  }

  const titles: Record<string, string> = {
    dashboard: "Tổng quan",
    "document-types": "Quản lý loại tài liệu",
    documents: "Quản lý tài liệu kỹ thuật",
    "wmd-groups": "Quản lý nhóm phân loại VKHDHL",
    "wmd-types": "Quản lý loại VKHDHL",
    "dual-use-groups": "Quản lý nhóm hàng hóa lưỡng dụng",
    "dual-use-goods":"Quản lý hàng hóa lưỡng dụng"
  };

  return (
    <DashboardLayout
      title={titles[page] ?? "Trang chưa có"}
      currentPage={page}
      onNavigate={setPage}
      onLogout={handleLogout}
      user={user}
    >
      {page === "document-types" ? (
        <DocumentTypesPage />
      ) : page === "documents" ? (
        <DocumentsPage />
      ) : page === "wmd-groups" ? (
        <WMDGroupsPage />
      ) : page === "wmd-types" ? (
        <WMDTypesPage />
      ) : page === "dual-use-groups" ? (
        <DualUseGroupsPage />
      ) : page === "dual-use-goods" ? (
        <DualUseGoodsPage/>
      ) : (
        <section className="content-card">
          <h2>{titles[page]}</h2>
          <p>Nội dung trang này sẽ được phát triển sau.</p>
        </section>
      )}
    </DashboardLayout>
  );
}

export default App;
