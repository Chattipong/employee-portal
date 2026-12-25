import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Provider } from "react-redux";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryRouter, createRoutesFromElements, Route, RouterProvider } from "react-router-dom";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { makeStore } from "@/store";
import ProfilePage from "@/pages/Profile/ProfilePage";
import EditProfilePage from "@/pages/Profile/EditProfilePage";
import { AppLayout } from "@/layouts/AppLayout";
import { ProtectedRoute } from "@/routing/ProtectedRoute";
import { catalogApi, userApi } from "@/utils/axios";
import { makeToken } from "@/test/token";
import { tokensReceived } from "@/slices/authSlice";
import { IProfile } from "@/interface/IProfile";

const profile: IProfile = {
  id: "e1",
  employeeCode: "EMP001",
  firstName: "Somchai",
  lastName: "Jaidee",
  email: "somchai@example.com",
  mobilePhone: "0811111111",
  address: "1 Rongmuang Rd, Bangkok",
  photoUrl: "",
  departmentId: "d1",
  positionId: "p1",
  skillIds: ["s1", "s2", "gone"],
  updatedAt: "2026-12-24T00:00:00Z",
};
const item = (id: string, name: string) => ({ id, name, description: null, isActive: true });
const catalog: Record<string, unknown[]> = {
  "/api/v1/skills": [item("s1", "Go"), item("s2", "React"), item("s3", "Flutter")],
  "/api/v1/departments": [item("d1", "Engineering"), item("d2", "People & HR")],
  "/api/v1/positions": [
    { ...item("p1", "Full Stack Developer"), departmentId: "d1" },
    { ...item("p2", "HR Specialist"), departmentId: "d2" },
  ],
};

function mockApis(p: IProfile | Error, skills: unknown[] | Error = catalog["/api/v1/skills"]) {
  vi.spyOn(userApi, "get").mockImplementation(async () => {
    if (p instanceof Error) throw p;
    return { data: p } as never;
  });
  vi.spyOn(catalogApi, "get").mockImplementation(async (url: string) => {
    if (url === "/api/v1/skills" && skills instanceof Error) throw skills;
    return { data: url === "/api/v1/skills" ? skills : catalog[url] } as never;
  });
}

function setup(path = "/profile") {
  const store = makeStore();
  store.dispatch(tokensReceived({ accessToken: makeToken(), refreshToken: "r" }));
  // a data router, as in the app: the unsaved-changes guard needs it
  const router = createMemoryRouter(
    createRoutesFromElements(
      <>
        <Route path="/login" element={<h1>Login screen</h1>} />
        <Route element={<ProtectedRoute />}>
          <Route element={<AppLayout />}>
            <Route path="/profile" element={<ProfilePage />} />
            <Route path="/profile/edit" element={<EditProfilePage />} />
          </Route>
        </Route>
      </>,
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
  return { store, user: userEvent.setup() };
}

beforeEach(() => {
  sessionStorage.clear();
});
afterEach(() => vi.restoreAllMocks());

describe("ProfilePage", () => {
  it("shows the profile with department, position, contact info and skill names", async () => {
    mockApis(profile);
    setup();
    expect(screen.getByLabelText("Loading profile")).toBeInTheDocument();

    expect(await screen.findByRole("heading", { level: 1, name: "Somchai Jaidee" })).toBeInTheDocument();
    expect(screen.getAllByText("EMP001").length).toBeGreaterThan(0);
    await screen.findByText("Engineering");
    expect(screen.getByText("Full Stack Developer")).toBeInTheDocument();
    expect(screen.getByText("0811111111")).toBeInTheDocument();
    expect(screen.getByText("somchai@example.com")).toBeInTheDocument();
    expect(screen.getByText("1 Rongmuang Rd, Bangkok")).toBeInTheDocument();

    const skills = await screen.findByRole("list", { name: "Skills" });
    // ids are shown by name; an id that is no longer in the catalog is skipped
    expect(within(skills).getAllByRole("listitem").map((li) => li.textContent)).toEqual(["Go", "React"]);
  });

  it("falls back to initials when there is no photo, and uses the photo when there is one", async () => {
    mockApis(profile);
    setup();
    expect((await screen.findAllByLabelText("Somchai Jaidee initials")).length).toBeGreaterThan(0);
    expect(screen.getAllByText("SJ").length).toBeGreaterThan(0);
  });

  it("shows the photo when photoUrl is set", async () => {
    mockApis({ ...profile, photoUrl: "http://x/files/a.png" });
    setup();
    const img = await screen.findAllByRole("img", { name: "Somchai Jaidee" });
    expect(img[0]).toHaveAttribute("src", "http://x/files/a.png");
  });

  it("marks missing contact values as 'Not provided' and shows the empty skills state", async () => {
    mockApis({ ...profile, mobilePhone: "", address: "", skillIds: [], departmentId: "", positionId: "" });
    setup();
    await screen.findByRole("heading", { level: 1 });
    expect(screen.getAllByText("Not provided")).toHaveLength(2);
    expect(screen.getByText("No skills selected yet")).toBeInTheDocument();
    expect(screen.queryByText("Engineering")).not.toBeInTheDocument();
  });

  it("still renders the profile when the catalog is unavailable", async () => {
    mockApis(profile, new Error("catalog down"));
    setup();
    expect(await screen.findByRole("heading", { level: 1, name: "Somchai Jaidee" })).toBeInTheDocument();
    expect(await screen.findByText("Skill names could not be loaded")).toBeInTheDocument();
  });

  it("shows an error with Retry, and recovers", async () => {
    mockApis(new Error("boom"));
    const { user } = setup();
    expect(await screen.findByRole("alert")).toHaveTextContent("Unable to load your profile");

    mockApis(profile);
    await user.click(screen.getByRole("button", { name: "Retry" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Somchai Jaidee" })).toBeInTheDocument();
  });

  it("signs out from the user menu", async () => {
    mockApis(profile);
    const post = vi.spyOn(userApi, "post").mockResolvedValue({ data: null } as never);
    const { store, user } = setup();
    await user.click(await screen.findByRole("button", { name: /Somchai Jaidee/ }));
    await user.click(screen.getByRole("menuitem", { name: "Sign out" }));

    expect(await screen.findByRole("heading", { name: "Login screen" })).toBeInTheDocument();
    expect(post).toHaveBeenCalledWith("/api/v1/auth/logout", { refreshToken: "r" });
    expect(store.getState().auth.token).toBeNull();
  });

  it("opens a hamburger menu with the nav links and closes it after navigating", async () => {
    mockApis(profile);
    const { user } = setup();
    await screen.findByRole("heading", { level: 1, name: "Somchai Jaidee" });
    const panel = () => document.getElementById("mobile-nav")!;
    expect(panel()).toHaveAttribute("aria-hidden", "true");
    expect(screen.queryByRole("navigation", { name: "Mobile navigation" })).toBeNull();

    await user.click(screen.getByRole("button", { name: "Open menu" }));
    expect(panel()).toHaveAttribute("aria-hidden", "false");
    expect(screen.getByRole("button", { name: "Close menu" })).toHaveAttribute("aria-expanded", "true");

    await user.click(within(screen.getByRole("navigation", { name: "Mobile navigation" })).getByRole("link", { name: "My Profile" }));
    expect(panel()).toHaveAttribute("aria-hidden", "true"); // also when the link is the current page
    expect(screen.getByRole("button", { name: "Open menu" })).toHaveAttribute("aria-expanded", "false");
  });

  it("closes the user menu with Escape and links to Change History", async () => {
    mockApis(profile);
    const { user } = setup();
    await user.click(await screen.findByRole("button", { name: /Somchai Jaidee/ }));
    expect(screen.getByRole("menu")).toBeInTheDocument();
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("menu")).not.toBeInTheDocument());
    expect(screen.getByRole("link", { name: "Change History" })).toHaveAttribute("href", "/history");
    expect(screen.getByRole("link", { name: "My Profile" })).toHaveAttribute("aria-current", "page");
  });
});

describe("EditProfilePage", () => {
  const save = () => screen.getByRole("button", { name: "Save" });
  const openEdit = async () => {
    const ctx = setup("/profile/edit");
    await screen.findByLabelText("Mobile phone");
    return ctx;
  };

  it("opens from the Edit profile button, with only the name locked", async () => {
    mockApis(profile);
    const { user } = setup();
    await user.click(await screen.findByRole("button", { name: "Edit profile" }));
    expect(await screen.findByLabelText("First name")).toBeDisabled();
    expect(screen.getByLabelText("Last name")).toBeDisabled();
    await waitFor(() => expect(screen.getByLabelText("Department")).toBeEnabled());
    expect(screen.getByText("Engineering")).toBeInTheDocument();
    expect(screen.getByText("Full Stack Developer")).toBeInTheDocument();
    expect(screen.getByLabelText("Email")).toHaveAttribute("readonly");
    expect(save()).toBeDisabled();
  });

  it("changes department and position together, offering only that department's positions", async () => {
    mockApis(profile);
    const patch = vi
      .spyOn(userApi, "patch")
      .mockResolvedValue({ data: { ...profile, departmentId: "d2", positionId: "p2" } } as never);
    const { user } = await openEdit();
    await waitFor(() => expect(screen.getByLabelText("Department")).toBeEnabled());
    await user.click(screen.getByLabelText("Department"));
    await user.click(await screen.findByRole("option", { name: "People & HR" }));
    expect(save()).toBeDisabled(); // a position is still needed
    await user.click(screen.getByLabelText("Position"));
    expect(screen.queryByRole("option", { name: "Full Stack Developer" })).not.toBeInTheDocument();
    await user.click(await screen.findByRole("option", { name: "HR Specialist" }));
    await user.click(save());
    await waitFor(() =>
      expect(patch).toHaveBeenCalledWith("/api/v1/profile/me", { departmentId: "d2", positionId: "p2" }),
    );
  });

  it("sends only the changed fields and stays clean afterwards", async () => {
    mockApis(profile);
    const patch = vi
      .spyOn(userApi, "patch")
      .mockResolvedValue({ data: { ...profile, mobilePhone: "0822222222" } } as never);
    const put = vi.spyOn(userApi, "put");
    const { user } = await openEdit();
    const phone = screen.getByLabelText("Mobile phone");
    await user.clear(phone);
    await user.type(phone, "0822222222");
    await user.click(save());

    await waitFor(() => expect(patch).toHaveBeenCalledWith("/api/v1/profile/me", { mobilePhone: "0822222222" }));
    expect(put).not.toHaveBeenCalled();
    await waitFor(() => expect(save()).toBeDisabled());
  });

  it("rejects a malformed phone number without calling the API", async () => {
    mockApis(profile);
    const patch = vi.spyOn(userApi, "patch");
    const { user } = await openEdit();
    await user.clear(screen.getByLabelText("Mobile phone"));
    await user.type(screen.getByLabelText("Mobile phone"), "081abc234");
    expect(screen.getByLabelText("Mobile phone")).toHaveValue("081234"); // letters are filtered out
    expect(await screen.findByText(/10-digit phone number/)).toBeInTheDocument();
    expect(save()).toBeDisabled();
    expect(patch).not.toHaveBeenCalled();
  });

  it("saves the selected skills, keeping ids that are no longer in the catalog", async () => {
    mockApis(profile);
    const put = vi.spyOn(userApi, "put").mockResolvedValue({ data: { ...profile, skillIds: ["s1", "s2", "gone", "s3"] } } as never);
    const { user } = await openEdit();
    await user.click(await screen.findByRole("button", { name: "Flutter" }));
    await user.click(save());
    await waitFor(() =>
      expect(put).toHaveBeenCalledWith("/api/v1/profile/me/skills", { skillIds: ["s1", "s2", "gone", "s3"] }),
    );
  });

  it("rejects a photo of the wrong type", async () => {
    mockApis(profile);
    await openEdit();
    const user = userEvent.setup({ applyAccept: false });
    await user.upload(screen.getByLabelText("Change profile photo"), new File(["x"], "a.gif", { type: "image/gif" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Must be a JPG, PNG or WebP image");
    expect(save()).toBeDisabled();
  });

  it("changes the email with the current password, and shows a wrong password on the field", async () => {
    mockApis(profile);
    const patch = vi
      .spyOn(userApi, "patch")
      .mockRejectedValueOnce({ isAxiosError: true, response: { status: 403 } })
      .mockResolvedValue({ data: { userId: "e1", role: "employee", email: "new@example.com" } } as never);
    const { user } = await openEdit();
    await user.click(screen.getByRole("button", { name: "Change email" }));
    const dialog = screen.getByRole("dialog", { name: "Change email" });
    const submit = within(dialog).getByRole("button", { name: "Update email" });
    expect(submit).toBeDisabled();

    await user.type(within(dialog).getByLabelText("New email"), "new@example.com");
    await user.type(within(dialog).getByLabelText("Current password"), "test-pass");
    await user.click(submit);
    expect(await within(dialog).findByText("Current password is incorrect")).toBeInTheDocument();

    await user.click(submit);
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(patch).toHaveBeenLastCalledWith("/api/v1/auth/me/email", { email: "new@example.com", currentPassword: "test-pass" });
    expect(screen.getByLabelText("Email")).toHaveValue("new@example.com");
  });

  it("keeps the unsaved skills when only part of the save succeeds", async () => {
    mockApis(profile);
    vi.spyOn(userApi, "patch").mockResolvedValue({ data: { ...profile, mobilePhone: "0822222222" } } as never);
    const put = vi.spyOn(userApi, "put").mockRejectedValue(new Error("boom"));
    const { user } = await openEdit();
    await user.clear(screen.getByLabelText("Mobile phone"));
    await user.type(screen.getByLabelText("Mobile phone"), "0822222222");
    await user.click(await screen.findByRole("button", { name: "Flutter" }));
    await user.click(save());

    await waitFor(() => expect(put).toHaveBeenCalled());
    await waitFor(() => expect(save()).toBeEnabled());
    expect(screen.getByRole("button", { name: "Flutter" })).toHaveAttribute("aria-pressed", "true");
  });

  it("keeps unsaved edits when the profile data changes underneath (email change)", async () => {
    mockApis(profile);
    vi.spyOn(userApi, "patch").mockResolvedValue({
      data: { userId: "e1", role: "employee", email: "new@example.com" },
    } as never);
    const { user } = await openEdit();
    await user.clear(screen.getByLabelText("Mobile phone"));
    await user.type(screen.getByLabelText("Mobile phone"), "0833333333");
    await user.click(await screen.findByRole("button", { name: "Flutter" }));
    await waitFor(() => expect(screen.getByLabelText("Department")).toBeEnabled());
    await user.click(screen.getByLabelText("Department"));
    await user.click(await screen.findByRole("option", { name: "People & HR" }));
    await user.click(screen.getByLabelText("Position"));
    await user.click(await screen.findByRole("option", { name: "HR Specialist" }));

    await user.click(screen.getByRole("button", { name: "Change email" }));
    const dialog = screen.getByRole("dialog", { name: "Change email" });
    await user.type(within(dialog).getByLabelText("New email"), "new@example.com");
    await user.type(within(dialog).getByLabelText("Current password"), "test-pass");
    await user.click(within(dialog).getByRole("button", { name: "Update email" }));
    await waitFor(() => expect(screen.getByLabelText("Email")).toHaveValue("new@example.com"));

    expect(screen.getByLabelText("Mobile phone")).toHaveValue("0833333333");
    expect(screen.getByRole("button", { name: "Flutter" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByText("People & HR")).toBeInTheDocument();
    expect(screen.getByText("HR Specialist")).toBeInTheDocument();
  });

  it("asks before leaving with unsaved changes", async () => {
    mockApis(profile);
    const { user } = await openEdit();
    await user.clear(screen.getByLabelText("Mobile phone"));
    await user.click(screen.getByRole("link", { name: "Back to My Profile" }));
    await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Stay on page" }));
    expect(screen.getByLabelText("Mobile phone")).toBeInTheDocument();

    await user.click(screen.getByRole("link", { name: "Back to My Profile" }));
    await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Discard changes" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Somchai Jaidee" })).toBeInTheDocument();
  });
});
