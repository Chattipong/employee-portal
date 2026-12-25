import { act, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Provider } from "react-redux";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { vi } from "vitest";
import { toast } from "react-toastify";
import { makeStore } from "@/store";
import LoginPage from "@/pages/Login/LoginPage";
import { GuestRoute, ProtectedRoute } from "@/routing/ProtectedRoute";
import { userApi } from "@/utils/axios";
import { makeToken } from "@/test/token";
import { sessionExpired } from "@/slices/authSlice";

function setup(initial = "/login") {
  const store = makeStore();
  render(
    <Provider store={store}>
      <QueryClientProvider client={new QueryClient({ defaultOptions: { mutations: { retry: false } } })}>
        <MemoryRouter initialEntries={[initial]}>
          <Routes>
            <Route element={<GuestRoute />}>
              <Route path="/login" element={<LoginPage />} />
            </Route>
            <Route element={<ProtectedRoute />}>
              <Route path="/profile" element={<h1>Home</h1>} />
            </Route>
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>
    </Provider>,
  );
  return { store, user: userEvent.setup() };
}

const fill = async (user: ReturnType<typeof userEvent.setup>, email: string, pw: string) => {
  if (email) await user.type(screen.getByLabelText("Email"), email);
  if (pw) await user.type(screen.getByLabelText("Password"), pw);
  await user.click(screen.getByRole("button", { name: "Sign in" }));
};

beforeEach(() => {
  sessionStorage.clear();
  vi.restoreAllMocks();
});

describe("Login", () => {
  it("shows a message under each empty field and does not call the API", async () => {
    const post = vi.spyOn(userApi, "post");
    const { user } = setup();
    await fill(user, "", "");
    expect(await screen.findByText("Email is required")).toBeInTheDocument();
    expect(screen.getByText("Password is required")).toBeInTheDocument();
    expect(screen.getByLabelText("Email")).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByLabelText("Email")).toHaveAccessibleDescription("Email is required");
    expect(post).not.toHaveBeenCalled();
  });

  it("rejects an email that is not formatted as an email", async () => {
    const post = vi.spyOn(userApi, "post");
    const { user } = setup();
    await fill(user, "not-an-email", "secret");
    expect(await screen.findByText("Enter a valid email address")).toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();
  });

  it("requires the password when only the email is given", async () => {
    const { user } = setup();
    await fill(user, "a@b.com", "");
    expect(await screen.findByText("Password is required")).toBeInTheDocument();
    expect(screen.queryByText("Email is required")).toBeNull();
    expect(screen.getByLabelText("Email")).not.toHaveAttribute("aria-invalid");
  });

  it("signs in, stores the session and goes home", async () => {
    const token = makeToken();
    const post = vi.spyOn(userApi, "post").mockResolvedValue({ data: { accessToken: token, refreshToken: "refresh-1", tokenType: "Bearer", expiresIn: 900 } });
    const { user, store } = setup();
    await fill(user, "  somchai@example.com ", "secret");
    expect(await screen.findByRole("heading", { name: "Home" })).toBeInTheDocument();
    expect(post).toHaveBeenCalledWith("/api/v1/auth/login", { email: "somchai@example.com", password: "secret" });
    expect(store.getState().auth.token).toBe(token);
    expect(store.getState().auth.refreshToken).toBe("refresh-1");
  });

  it("shows the same message for a rejected login and keeps the user on the page", async () => {
    const error = vi.spyOn(toast, "error").mockImplementation(() => 0);
    vi.spyOn(userApi, "post").mockRejectedValue(Object.assign(new Error("x"), { isAxiosError: true, response: { status: 401, data: { code: "E401", message: "invalid credentials", data: null } } }));
    const { user } = setup();
    await fill(user, "a@b.com", "wrong");
    await waitFor(() => expect(error).toHaveBeenCalledWith("Invalid email or password"));
    expect(screen.getByLabelText("Email")).toBeInTheDocument();
  });

  it("shows a generic message when the server is unreachable", async () => {
    const error = vi.spyOn(toast, "error").mockImplementation(() => 0);
    vi.spyOn(userApi, "post").mockRejectedValue(new Error("Network Error"));
    const { user } = setup();
    await fill(user, "a@b.com", "pw");
    await waitFor(() => expect(error).toHaveBeenCalledWith("Something went wrong, please try again"));
  });

  it("disables the button and shows progress while signing in", async () => {
    let resolve!: (v: unknown) => void;
    vi.spyOn(userApi, "post").mockReturnValue(new Promise((r) => (resolve = r)) as never);
    const { user } = setup();
    await fill(user, "a@b.com", "pw");
    const btn = await screen.findByRole("button", { name: "Signing in..." });
    expect(btn).toBeDisabled();
    resolve({ data: { accessToken: makeToken(), refreshToken: "r", tokenType: "Bearer", expiresIn: 1 } });
    await waitFor(() => expect(screen.getByRole("heading", { name: "Home" })).toBeInTheDocument());
  });

  it("toggles password visibility", async () => {
    const { user } = setup();
    const pw = screen.getByLabelText("Password");
    expect(pw).toHaveAttribute("type", "password");
    await user.click(screen.getByRole("button", { name: "Show password" }));
    expect(pw).toHaveAttribute("type", "text");
    await user.click(screen.getByRole("button", { name: "Hide password" }));
    expect(pw).toHaveAttribute("type", "password");
  });

  it("shows the session-expired notice only after a session expired", () => {
    const { store } = setup();
    expect(screen.queryByText("Your session expired, please sign in again")).toBeNull();
    act(() => void store.dispatch(sessionExpired()));
    expect(screen.getByRole("status")).toHaveTextContent("Your session expired, please sign in again");
  });

  it("redirects anonymous visitors to login", () => {
    setup("/profile");
    expect(screen.getByLabelText("Email")).toBeInTheDocument();
  });
});
