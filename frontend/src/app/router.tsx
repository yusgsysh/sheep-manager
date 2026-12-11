import { Navigate, Route, Routes, useLocation } from "react-router-dom";
import type { ReactNode } from "react";
import { useAuth } from "../lib/auth";
import { Layout } from "../components/Layout";
import { Spinner } from "../components/ui";
import { Brand } from "../components/Brand";
import { LoginPage } from "../features/login/LoginPage";
import { DashboardPage } from "../features/dashboard/DashboardPage";
import { SheepListPage } from "../features/sheep/SheepListPage";
import { SheepNewPage } from "../features/sheep/SheepNewPage";
import { SheepDetailPage } from "../features/sheep/SheepDetailPage";
import { SheepEditPage } from "../features/sheep/SheepEditPage";
import { BreedingListPage } from "../features/breeding/BreedingListPage";
import { BreedingNewPage } from "../features/breeding/BreedingNewPage";
import { BreedingDetailPage } from "../features/breeding/BreedingDetailPage";
import { BirthListPage } from "../features/birth/BirthListPage";
import { BirthNewPage } from "../features/birth/BirthNewPage";
import { BirthDetailPage } from "../features/birth/BirthDetailPage";
import { CalendarPage } from "../features/calendar/CalendarPage";
import { ArchivePage } from "../features/archive/ArchivePage";
import { SettingsPage } from "../features/settings/SettingsPage";
import { SetupPage } from "../features/setup/SetupPage";
import { MorePage } from "../features/more/MorePage";

function RequireAuth({ children }: { children: ReactNode }) {
  const { user, loading, setupRequired } = useAuth();
  const location = useLocation();
  if (loading) {
    return (
      <div className="flex min-h-[70vh] flex-col items-center justify-center gap-4 text-brand-700">
        <Brand />
        <Spinner className="h-6 w-6" />
      </div>
    );
  }
  if (setupRequired) return <Navigate to="/setup" replace />;
  if (!user) return <Navigate to="/login" replace state={{ from: `${location.pathname}${location.search}${location.hash}` }} />;
  return <>{children}</>;
}

export function AppRouter() {
  const { user, loading, setupRequired } = useAuth();
  if (loading) {
    return (
      <div className="flex min-h-[100dvh] flex-col items-center justify-center gap-4 bg-canvas text-brand-700">
        <Brand />
        <Spinner className="h-6 w-6" />
        <p className="text-xs text-stone-400">正在准备你的牧场工作台…</p>
      </div>
    );
  }
  if (setupRequired) {
    return (
      <Routes>
        <Route path="/setup" element={<SetupPage />} />
        <Route path="*" element={<Navigate to="/setup" replace />} />
      </Routes>
    );
  }
  return (
    <Routes>
      <Route path="/setup" element={<Navigate to={user ? "/" : "/login"} replace />} />
      <Route path="/login" element={user ? <Navigate to="/" replace /> : <LoginPage />} />
      <Route
        element={
          <RequireAuth>
            <Layout />
          </RequireAuth>
        }
      >
        <Route path="/" element={<DashboardPage />} />
        <Route path="/sheep" element={<SheepListPage />} />
        <Route path="/sheep/new" element={<SheepNewPage />} />
        <Route path="/sheep/:id" element={<SheepDetailPage />} />
        <Route path="/sheep/:id/edit" element={<SheepEditPage />} />
        <Route path="/breeding" element={<BreedingListPage />} />
        <Route path="/breeding/new" element={<BreedingNewPage />} />
        <Route path="/breeding/:id" element={<BreedingDetailPage />} />
        <Route path="/births" element={<BirthListPage />} />
        <Route path="/birth/new" element={<BirthNewPage />} />
        <Route path="/births/:id" element={<BirthDetailPage />} />
        <Route path="/calendar" element={<CalendarPage />} />
        <Route path="/archive" element={<ArchivePage />} />
        <Route path="/settings" element={<SettingsPage />} />
        <Route path="/more" element={<MorePage />} />
      </Route>
      <Route path="*" element={<Navigate to={user ? "/" : "/login"} replace />} />
    </Routes>
  );
}
