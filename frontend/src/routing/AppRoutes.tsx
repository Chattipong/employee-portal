import { createBrowserRouter, createRoutesFromElements, Navigate, Route, RouterProvider } from "react-router-dom";
import { GuestRoute, ProtectedRoute, RoleRoute } from "./ProtectedRoute";
import LoginPage from "@/pages/Login/LoginPage";
import ProfilePage from "@/pages/Profile/ProfilePage";
import EditProfilePage from "@/pages/Profile/EditProfilePage";
import HistoryPage from "@/pages/History/HistoryPage";
import { AppLayout } from "@/layouts/AppLayout";
import ManageCatalogPage from "@/pages/Admin/ManageCatalogPage";
import { PATH, PERMISSION } from "@/config/path";

// A data router: the edit page needs it to block navigation with unsaved changes.
const router = createBrowserRouter(
  createRoutesFromElements(
    <>
      <Route element={<GuestRoute />}>
        <Route path={PATH.LOGIN} element={<LoginPage />} />
      </Route>
      <Route element={<ProtectedRoute />}>
        <Route element={<AppLayout />}>
          <Route path={PATH.PROFILE} element={<ProfilePage />} />
          <Route path={PATH.PROFILE_EDIT} element={<EditProfilePage />} />
          <Route path={PATH.HISTORY} element={<HistoryPage />} />
          <Route element={<RoleRoute permission={PERMISSION.MANAGE_CATALOG} />}>
            <Route path={PATH.MANAGE_CATALOG} element={<Navigate to="skills" replace />} />
            <Route path={`${PATH.MANAGE_CATALOG}/:tab`} element={<ManageCatalogPage />} />
          </Route>
        </Route>
      </Route>
      {/* "/" and anything unknown land on the profile (ProtectedRoute sends guests to login first) */}
      <Route path="*" element={<Navigate to={PATH.PROFILE} replace />} />
    </>,
  ),
);

export function AppRoutes() {
  return <RouterProvider router={router} />;
}
