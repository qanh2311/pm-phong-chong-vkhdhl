import { useState } from "react";
import {
  Navigate,
  Outlet,
  Route,
  Routes,
  useLocation,
  useNavigate,
} from "react-router-dom";

import DashboardLayout from "./layouts/DashboardLayout";

import DocumentTypesPage from "./pages/documents/DocumentTypesPage";
import DocumentsPage from "./pages/documents/DocumentsPage";

import WMDGroupsPage from "./pages/wmd/WMDGroupsPage";
import WMDTypesPage from "./pages/wmd/WMDTypesPage";

import DualUseGroupsPage from "./pages/dualUse/DualUseGroupsPage";
import DualUseGoodsPage from "./pages/dualUse/DualUseGoodsPage";

import CountriesPage from "./pages/CountriesPage";
import LegalDocTypesPage from "./pages/legal/LegalDocTypesPage";
import IssuingAuthoritiesPage from "./pages/legal/IssuingAuthoritiesPage";
import LegalDocumentsPage from "./pages/legal/LegalDocumentsPage";
import DesignatedEntitiesPage from "./pages/DesignatedEntitiesPage";

import LoginPage, { type LoginUser } from "./pages/LoginPage";

import "./App.css";

const pageRoutes: Record<string, string> = {
  dashboard: "/dashboard",
  "document-types": "/document-types",
  documents: "/documents",
  "wmd-groups": "/wmd-groups",
  "wmd-types": "/wmd-types",
  "dual-use-groups": "/dual-use-groups",
  "dual-use-goods": "/dual-use-goods",
  countries: "/countries",
  "legal-doc-types": "/legal-doc-types",
  "issuing-authorities": "/issuing-authorities",
  "legal-documents": "/legal-documents",
  "designated-entities": "/designated-entities",
};

const pageTitles: Record<string, string> = {
  dashboard: "Tổng quan",
  "document-types": "Quản lý loại tài liệu",
  documents: "Quản lý tài liệu kỹ thuật",
  "wmd-groups": "Quản lý nhóm phân loại VKHDHL",
  "wmd-types": "Quản lý loại VKHDHL",
  "dual-use-groups": "Quản lý nhóm hàng hóa lưỡng dụng",
  "dual-use-goods": "Quản lý hàng hóa lưỡng dụng",
  countries: "Quản lý quốc gia",
  "legal-doc-types": "Loại văn bản pháp lý",
  "issuing-authorities": "Cơ quan ban hành",
  "legal-documents": "Quản lý văn bản pháp lý",
  "designated-entities": "Danh sách cá nhân, tổ chức bị chỉ định",
};

function readStoredUser(): LoginUser | null {
  const stored = sessionStorage.getItem("login_user");

  if (!stored) return null;

  try {
    return JSON.parse(stored) as LoginUser;
  } catch {
    sessionStorage.removeItem("login_user");
    sessionStorage.removeItem("access_token");
    return null;
  }
}

function AuthenticatedLayout({
  user,
  onLogout,
}: {
  user: LoginUser;
  onLogout: () => void;
}) {
  const location = useLocation();
  const navigate = useNavigate();

  const currentPage =
    Object.entries(pageRoutes).find(
      ([, path]) =>
        path === location.pathname || location.pathname.startsWith(`${path}/`),
    )?.[0] ?? "not-found";

  return (
    <DashboardLayout
      title={pageTitles[currentPage] ?? "Trang chưa có"}
      currentPage={currentPage}
      onNavigate={(page) => {
        const path = pageRoutes[page];

        if (path) navigate(path);
      }}
      onLogout={onLogout}
      user={user}
    >
      <Outlet />
    </DashboardLayout>
  );
}

function App() {
  const [user, setUser] = useState<LoginUser | null>(readStoredUser);

  const handleLogin = (nextUser: LoginUser, accessToken: string) => {
    sessionStorage.setItem("login_user", JSON.stringify(nextUser));
    sessionStorage.setItem("access_token", accessToken);

    setUser(nextUser);
  };

  const handleLogout = async () => {
    try {
      // 1. Gọi backend để thu hồi session.
      const response = await fetch("/api/logout", {
        method: "POST",
        credentials: "same-origin",
      });

      if (!response.ok) {
        throw new Error("Không thể đăng xuất");
      }

      // 2. Xóa thông tin đăng nhập trên frontend.
      sessionStorage.removeItem("login_user");
      sessionStorage.removeItem("access_token");

      // 3. Cập nhật trạng thái React.
      setUser(null);
    } catch {
      window.alert("Đăng xuất thất bại. Vui lòng kiểm tra kết nối và thử lại.");
    }
  };

  return (
    <Routes>
      {/* Trang đăng nhập */}
      <Route
        path="/login"
        element={
          user ? (
            <Navigate to="/dashboard" replace />
          ) : (
            <LoginPage onLogin={handleLogin} />
          )
        }
      />

      {/* Các trang yêu cầu đăng nhập */}
      <Route element={user ? <Outlet /> : <Navigate to="/login" replace />}>
        <Route
          element={
            user ? (
              <AuthenticatedLayout user={user} onLogout={handleLogout} />
            ) : null
          }
        >
          <Route index element={<Navigate to="/dashboard" replace />} />

          {/* Dashboard */}
          <Route
            path="dashboard"
            element={
              <section className="content-card">
                <h2>Tổng quan</h2>
                <p>Nội dung trang này sẽ được phát triển sau.</p>
              </section>
            }
          />

          {/* Documents */}
          <Route path="document-types" element={<DocumentTypesPage />} />
          <Route path="document-types/new" element={<DocumentTypesPage />} />
          <Route
            path="document-types/:id/edit"
            element={<DocumentTypesPage />}
          />

          <Route path="documents" element={<DocumentsPage />} />
          <Route path="documents/new" element={<DocumentsPage />} />
          <Route path="documents/:id" element={<DocumentsPage />} />
          <Route path="documents/:id/edit" element={<DocumentsPage />} />
          <Route path="documents/:id/files/new" element={<DocumentsPage />} />

          {/* WMD */}
          <Route path="wmd-groups" element={<WMDGroupsPage />} />
          <Route path="wmd-groups/new" element={<WMDGroupsPage />} />
          <Route path="wmd-groups/:id/edit" element={<WMDGroupsPage />} />

          <Route path="wmd-types" element={<WMDTypesPage />} />
          <Route path="wmd-types/new" element={<WMDTypesPage />} />
          <Route path="wmd-types/:id" element={<WMDTypesPage />} />
          <Route path="wmd-types/:id/edit" element={<WMDTypesPage />} />

          {/* Dual Use */}
          <Route path="dual-use-groups" element={<DualUseGroupsPage />} />
          <Route path="dual-use-groups/new" element={<DualUseGroupsPage />} />
          <Route path="dual-use-groups/:id" element={<DualUseGroupsPage />} />
          <Route
            path="dual-use-groups/:id/edit"
            element={<DualUseGroupsPage />}
          />

          <Route path="dual-use-goods" element={<DualUseGoodsPage />} />
          <Route path="dual-use-goods/new" element={<DualUseGoodsPage />} />
          <Route path="dual-use-goods/:id" element={<DualUseGoodsPage />} />
          <Route
            path="dual-use-goods/:id/edit"
            element={<DualUseGoodsPage />}
          />

          {/* Countries */}
          <Route path="countries" element={<CountriesPage />} />
          <Route path="countries/new" element={<CountriesPage />} />
          <Route
            path="countries/:id/edit"
            element={<CountriesPage />}
          />

          {/* Legal document catalogs */}
          <Route path="legal-doc-types" element={<LegalDocTypesPage />} />
          <Route path="legal-doc-types/new" element={<LegalDocTypesPage />} />
          <Route path="legal-doc-types/:id" element={<LegalDocTypesPage />} />
          <Route
            path="legal-doc-types/:id/edit"
            element={<LegalDocTypesPage />}
          />

          <Route
            path="issuing-authorities"
            element={<IssuingAuthoritiesPage />}
          />
          <Route
            path="issuing-authorities/new"
            element={<IssuingAuthoritiesPage />}
          />
          <Route
            path="issuing-authorities/:id"
            element={<IssuingAuthoritiesPage />}
          />
          <Route
            path="issuing-authorities/:id/edit"
            element={<IssuingAuthoritiesPage />}
          />

          <Route path="legal-documents" element={<LegalDocumentsPage />} />
          <Route path="legal-documents/new" element={<LegalDocumentsPage />} />
          <Route path="legal-documents/:id" element={<LegalDocumentsPage />} />
          <Route
            path="legal-documents/:id/edit"
            element={<LegalDocumentsPage />}
          />
          <Route
            path="legal-documents/:id/files/new"
            element={<LegalDocumentsPage />}
          />

          {/* Designated entities */}
          <Route
            path="designated-entities"
            element={<DesignatedEntitiesPage />}
          />
          <Route
            path="designated-entities/new"
            element={<DesignatedEntitiesPage />}
          />
          <Route
            path="designated-entities/:id"
            element={<DesignatedEntitiesPage />}
          />
          <Route
            path="designated-entities/:id/edit"
            element={<DesignatedEntitiesPage />}
          />

          {/* 404 */}
          <Route
            path="*"
            element={
              <section className="content-card">
                <h2>Không tìm thấy trang</h2>
                <p>Đường dẫn bạn truy cập không tồn tại.</p>
              </section>
            }
          />
        </Route>
      </Route>
    </Routes>
  );
}

export default App;
