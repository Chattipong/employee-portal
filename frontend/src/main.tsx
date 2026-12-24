import React from "react";
import ReactDOM from "react-dom/client";
import store from "@/store";
import { queryClient } from "@/config/queryClient";
import { ProvidersWrapper } from "@/providers/ProvidersWrapper";
import { AppRoutes } from "@/routing/AppRoutes";
import { selectRefreshToken, selectToken, sessionExpired, tokensReceived } from "@/slices/authSlice";
import { setupAxios } from "@/utils/axios";
import "@/scss/index.scss";

setupAxios({
  getToken: () => selectToken(store.getState()),
  getRefreshToken: () => selectRefreshToken(store.getState()),
  onTokens: (t) => store.dispatch(tokensReceived(t)),
  onUnauthorized: () => {
    store.dispatch(sessionExpired()); // routing then redirects to /login
    queryClient.clear();
  },
});

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <ProvidersWrapper>
      <AppRoutes />
    </ProvidersWrapper>
  </React.StrictMode>,
);
