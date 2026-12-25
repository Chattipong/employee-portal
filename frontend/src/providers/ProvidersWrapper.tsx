import { ReactNode } from "react";
import { Provider } from "react-redux";
import { QueryClientProvider } from "@tanstack/react-query";
import { ToastContainer } from "react-toastify";
import "react-toastify/dist/ReactToastify.css";
import store from "@/store";
import { queryClient } from "@/config/queryClient";

export function ProvidersWrapper({ children }: { children: ReactNode }) {
  return (
    <Provider store={store}>
      <QueryClientProvider client={queryClient}>
        {children}
        <ToastContainer
          position="top-right"
          style={{ top: 64 }}
          autoClose={3200}
          hideProgressBar
          theme="colored"
        />
      </QueryClientProvider>
    </Provider>
  );
}
