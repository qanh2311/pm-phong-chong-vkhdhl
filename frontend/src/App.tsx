import { useState } from "react";
import DashboardLayout from "./layouts/DashboardLayout";
import DocumentTypesPage from "./pages/documents/DocumentTypesPage";
import DocumentsPage from "./pages/documents/DocumentsPage";

import "./App.css";

function App() {
  const [page, setPage] = useState("dashboard");

  const titles: Record<string, string> = {
    dashboard: "Tổng quan",
    "document-types": "Quản lý loại tài liệu",
    documents: "Quản lý tài liệu kỹ thuật",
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
