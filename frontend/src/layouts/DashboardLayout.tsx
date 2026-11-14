import type { ReactNode } from "react";
import Sidebar from "../components/layout/Sidebar";
import Topbar from "../components/layout/Topbar";

type DashboardLayoutProps = {
  children: ReactNode;
  title: string;
  currentPage: string;
  onNavigate: (page: string) => void;
};

export default function DashboardLayout({
  children,
  title,
  currentPage,
  onNavigate,
}: DashboardLayoutProps) {
  return (
    <div className="app-layout">
      <Sidebar currentPage={currentPage} onNavigate={onNavigate} />

      <div className="main-area">
        <Topbar title={title} />

        <main className="page-content">{children}</main>
      </div>
    </div>
  );
}
