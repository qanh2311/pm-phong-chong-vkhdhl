import { useState } from "react";
import DashboardLayout from "./layouts/DashboardLayout";
import DocumentTypesPage from "./pages/documents/DocumentTypesPage";
import DocumentsPage from "./pages/documents/DocumentsPage";
import WMDGroupsPage from "./pages/wmd/WMDGroupsPage";
import WMDTypesPage from "./pages/wmd/WMDTypesPage";

import "./App.css";

function App() {
  const [page, setPage] = useState("dashboard");

  const titles: Record<string, string> = {
    dashboard: "Tổng quan",
    "document-types": "Quản lý loại tài liệu",
    documents: "Quản lý tài liệu kỹ thuật",
    "wmd-groups": "Quản lý nhóm phân loại VKHDHL",
    "wmd-types": "Quản lý loại VKHDHL",
  };

  return (
    <DashboardLayout
      title={titles[page] ?? "Trang chưa có"}
      currentPage={page}
      onNavigate={setPage}
    >
      {page === "document-types" ? (
        <DocumentTypesPage />
      ) : page === "documents" ? (
        <DocumentsPage />
      ) : page === "wmd-groups" ? (
        <WMDGroupsPage />
      ) : page === "wmd-types" ? (
        <WMDTypesPage />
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
