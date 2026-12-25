import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Provider } from "react-redux";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryRouter, createRoutesFromElements, Route, RouterProvider } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AxiosError } from "axios";
import { makeStore } from "@/store";
import ManageCatalogPage from "@/pages/Admin/ManageCatalogPage";
import ProfilePage from "@/pages/Profile/ProfilePage";
import { AppLayout } from "@/layouts/AppLayout";
import { ProtectedRoute, RoleRoute } from "@/routing/ProtectedRoute";
import { PATH, PERMISSION } from "@/config/path";
import { catalogApi, userApi } from "@/utils/axios";
import { makeToken } from "@/test/token";
import { tokensReceived } from "@/slices/authSlice";

const skill = (id: string, name: string, isActive = true, description: string | null = null) => ({ id, name, description, isActive });
const skills = [skill("s1", "Go", true, "Backend services"), skill("s2", "Legacy SOAP", false)];

let total = skills.length;

function setup(role: "admin" | "employee", path: string = `${PATH.MANAGE_CATALOG}/skills`) {
  vi.spyOn(userApi, "get").mockResolvedValue({
    data: { id: "u", employeeCode: "EMP001", firstName: "Suda", lastName: "Rakdee", email: "s@x.com", mobilePhone: "", address: "", photoUrl: "", departmentId: "", positionId: "", skillIds: [], updatedAt: "" },
  } as never);
  vi.spyOn(catalogApi, "get").mockImplementation(async (url, config) => {
    if (!url.startsWith("/api/v1/admin/")) return { data: skills } as never; // departments, positions, skills for the profile page
    const { page = 1, pageSize = 10, search } = (config?.params ?? {}) as { page?: number; pageSize?: number; search?: string };
    // like the server: a search keeps only the rows whose name contains it
    const items = search ? skills.filter((x) => x.name.toLowerCase().includes(search.toLowerCase())) : skills;
    const count = search ? items.length : total;
    return { data: { items, pagination: { page, pageSize, totalPage: Math.ceil(count / pageSize), totalCount: count } } } as never;
  });
  const store = makeStore();
  store.dispatch(tokensReceived({ accessToken: makeToken({ role }), refreshToken: "r" }));
  const router = createMemoryRouter(
    createRoutesFromElements(
      <Route element={<ProtectedRoute />}>
        <Route element={<AppLayout />}>
          <Route path={PATH.PROFILE} element={<ProfilePage />} />
          <Route element={<RoleRoute permission={PERMISSION.MANAGE_CATALOG} />}>
            <Route path={`${PATH.MANAGE_CATALOG}/:tab`} element={<ManageCatalogPage />} />
          </Route>
        </Route>
      </Route>,
    ),
    { initialEntries: [path] },
  );
  render(
    <Provider store={store}>
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </Provider>,
  );
  return { user: userEvent.setup() };
}

beforeEach(() => {
  sessionStorage.clear();
  total = skills.length;
});
afterEach(() => vi.restoreAllMocks());

describe("Manage catalog (admin)", () => {
  it("lists every skill, inactive ones included, and shows the nav tab to admins", async () => {
    setup("admin");
    expect(await screen.findByRole("heading", { level: 1, name: "Manage Catalog" })).toBeInTheDocument();
    expect(await screen.findByText("Legacy SOAP")).toBeInTheDocument();
    expect(screen.getByRole("switch", { name: "Toggle Go active status" })).toBeChecked();
    expect(screen.getByRole("switch", { name: "Toggle Legacy SOAP active status" })).not.toBeChecked();
    expect(catalogApi.get).toHaveBeenCalledWith("/api/v1/admin/skills", { params: { page: 1, pageSize: 10 } });
    expect(screen.getAllByRole("link", { name: "Manage Catalog" }).length).toBeGreaterThan(0);
  });

  it("keeps employees out: no nav tab, and the URL goes back to the profile", async () => {
    setup("employee");
    expect(await screen.findByRole("heading", { level: 1, name: "Suda Rakdee" })).toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Manage Catalog" })).toBeNull();
    expect(screen.queryByRole("heading", { name: "Manage Catalog" })).toBeNull();
  });

  it("pages through the list (page and size in the URL) and goes back to page 1 after adding", async () => {
    total = 25;
    vi.spyOn(catalogApi, "post").mockResolvedValue({ data: skill("s3", "TypeScript") } as never);
    const { user } = setup("admin", `${PATH.MANAGE_CATALOG}/skills?page=2&pageSize=10`);
    expect(await screen.findByText("Legacy SOAP")).toBeInTheDocument();
    expect(catalogApi.get).toHaveBeenCalledWith("/api/v1/admin/skills", { params: { page: 2, pageSize: 10 } });
    expect(screen.getByText("11 - 20 of 25")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "Page 3" }));
    await waitFor(() => expect(catalogApi.get).toHaveBeenCalledWith("/api/v1/admin/skills", { params: { page: 3, pageSize: 10 } }));

    await user.click(screen.getByRole("button", { name: "Add skill" }));
    const dialog = screen.getByRole("dialog");
    await user.type(within(dialog).getByLabelText(/Skill name/), "TypeScript");
    await user.click(within(dialog).getByRole("button", { name: "Add skill" }));
    await waitFor(() => expect(catalogApi.get).toHaveBeenLastCalledWith("/api/v1/admin/skills", { params: { page: 1, pageSize: 10 } }));
  });

  it("searches while typing (after a pause), from page 1, and keeps the search in the URL", async () => {
    total = 25;
    const { user } = setup("admin", `${PATH.MANAGE_CATALOG}/skills?page=3&pageSize=10`);
    await screen.findByText("Legacy SOAP");
    await user.type(screen.getByRole("searchbox", { name: "Search skills" }), "soap");
    await waitFor(() => expect(catalogApi.get).toHaveBeenLastCalledWith("/api/v1/admin/skills", { params: { page: 1, pageSize: 10, search: "soap" } }));
    expect(screen.queryByText("Go")).toBeNull();
    expect(screen.getByText("Legacy SOAP")).toBeInTheDocument();
    // typed in one go: only the settled text was asked for
    expect(vi.mocked(catalogApi.get).mock.calls.filter(([, c]) => (c?.params as { search?: string } | undefined)?.search).length).toBe(1);

    await user.click(screen.getByRole("button", { name: "Clear search" }));
    await waitFor(() => expect(catalogApi.get).toHaveBeenLastCalledWith("/api/v1/admin/skills", { params: { page: 1, pageSize: 10 } }));
  });

  it("says when nothing matches and offers to show everything again", async () => {
    const { user } = setup("admin", `${PATH.MANAGE_CATALOG}/skills?search=zzz`);
    expect(await screen.findByText(/No skills match "zzz"/)).toBeInTheDocument();
    expect(screen.getByRole("searchbox", { name: "Search skills" })).toHaveValue("zzz");
    await user.click(screen.getByRole("button", { name: "Show all skills" }));
    expect(await screen.findByText("Legacy SOAP")).toBeInTheDocument();
  });

  it("deactivates a skill with PATCH isActive", async () => {
    const patch = vi.spyOn(catalogApi, "patch").mockResolvedValue({ data: skill("s1", "Go", false) } as never);
    const { user } = setup("admin");
    await user.click(await screen.findByRole("switch", { name: "Toggle Go active status" }));
    await waitFor(() => expect(patch).toHaveBeenCalledWith("/api/v1/skills/s1", { isActive: false }));
  });

  it("adds a skill, and reports a duplicate name under the field", async () => {
    const post = vi
      .spyOn(catalogApi, "post")
      .mockRejectedValueOnce(new AxiosError("conflict", "ERR", undefined, undefined, { status: 409, data: { code: "E409", message: "skill name already exists", data: null } } as never))
      .mockResolvedValue({ data: skill("s3", "TypeScript") } as never);
    const { user } = setup("admin");
    await user.click(await screen.findByRole("button", { name: "Add skill" }));
    const dialog = screen.getByRole("dialog");

    await user.click(within(dialog).getByRole("button", { name: "Add skill" }));
    expect(await within(dialog).findByText("Skill name is required")).toBeInTheDocument();

    await user.type(within(dialog).getByLabelText(/Skill name/), "Go");
    await user.click(within(dialog).getByRole("button", { name: "Add skill" }));
    expect(await within(dialog).findByText("Skill name already exists")).toBeInTheDocument();

    await user.clear(within(dialog).getByLabelText(/Skill name/));
    await user.type(within(dialog).getByLabelText(/Skill name/), "TypeScript");
    await user.click(within(dialog).getByRole("button", { name: "Add skill" }));
    await waitFor(() => expect(post).toHaveBeenLastCalledWith("/api/v1/skills", { name: "TypeScript" }));
  });

  it("edits a skill's name and description", async () => {
    const patch = vi.spyOn(catalogApi, "patch").mockResolvedValue({ data: skill("s1", "Golang") } as never);
    const { user } = setup("admin");
    await user.click(await screen.findByRole("button", { name: "Edit Go" }));
    const dialog = screen.getByRole("dialog");
    const name = within(dialog).getByLabelText(/Skill name/);
    expect(name).toHaveValue("Go");
    await user.clear(name);
    await user.type(name, "Golang");
    await user.clear(within(dialog).getByLabelText("Description"));
    await user.click(within(dialog).getByRole("button", { name: "Save" }));
    await waitFor(() => expect(patch).toHaveBeenCalledWith("/api/v1/skills/s1", { name: "Golang", description: "" }));
  });

  it("deletes a skill only after confirming", async () => {
    const del = vi.spyOn(catalogApi, "delete").mockResolvedValue({ data: null } as never);
    const { user } = setup("admin");
    await user.click(await screen.findByRole("button", { name: "Delete Go" }));
    expect(del).not.toHaveBeenCalled();
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Delete" }));
    await waitFor(() => expect(del).toHaveBeenCalledWith("/api/v1/skills/s1"));
  });

  it("switches tabs, and a new position needs a department", async () => {
    const post = vi.spyOn(catalogApi, "post").mockResolvedValue({ data: skill("p1", "Tester") } as never);
    const { user } = setup("admin");
    await user.click(await screen.findByRole("link", { name: "Positions" }));
    await waitFor(() => expect(catalogApi.get).toHaveBeenCalledWith("/api/v1/admin/positions", { params: { page: 1, pageSize: 10 } }));
    await user.click(screen.getByRole("button", { name: "Add position" }));
    const dialog = screen.getByRole("dialog");
    await user.type(within(dialog).getByLabelText(/Position name/), "Tester");
    await user.click(within(dialog).getByRole("button", { name: "Add position" }));
    expect(await within(dialog).findByText("Department is required")).toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();
    await user.click(within(dialog).getByLabelText(/Department/));
    expect(within(dialog).queryByRole("option", { name: "Legacy SOAP" })).toBeNull(); // inactive ones are not offered
    await user.click(await within(dialog).findByRole("option", { name: "Go" }));
    await user.click(within(dialog).getByRole("button", { name: "Add position" }));
    await waitFor(() => expect(post).toHaveBeenCalledWith("/api/v1/positions", { name: "Tester", departmentId: "s1" }));
  });
});
