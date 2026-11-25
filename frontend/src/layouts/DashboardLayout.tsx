import type { ReactNode } from "react";
import Sidebar from "../components/layout/Sidebar";
import Topbar from "../components/layout/Topbar";
import type { LoginUser } from "../pages/LoginPage";

type DashboardLayoutProps = {
  children: ReactNode;
  title: string;
  currentPage: string;
  onNavigate: (page: string) => void;
  onLogout?: () => void;
  user: LoginUser;
};

export default function DashboardLayout({
  children,
  title,
  currentPage,
  onNavigate,
  onLogout,
  user,
}: DashboardLayoutProps) {
  return (
    <div className="app-layout">
      <Sidebar currentPage={currentPage} onNavigate={onNavigate} onLogout={onLogout} user={user} />

      <div className="main-area">
        <Topbar title={title} />

        <main className="page-content">{children}</main>
      </div>
    </div>
  );
}
