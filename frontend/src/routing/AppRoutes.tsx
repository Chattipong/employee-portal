import { Navigate, Route, Routes } from "react-router-dom";
import { GuestRoute, ProtectedRoute } from "./ProtectedRoute";
import LoginPage from "@/pages/Login/LoginPage";
import HomePage from "@/pages/Home/HomePage";
import { PATH } from "@/config/path";

export function AppRoutes() {
  return (
    <Routes>
      <Route element={<GuestRoute />}>
        <Route path={PATH.login} element={<LoginPage />} />
      </Route>
      <Route element={<ProtectedRoute />}>
        <Route path={PATH.home} element={<HomePage />} />
      </Route>
      <Route path="*" element={<Navigate to={PATH.home} replace />} />
    </Routes>
  );
}
