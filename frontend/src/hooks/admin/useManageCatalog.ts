import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CatalogKind } from "@/constants/catalog";
import { catalogKey } from "@/constants/queryKeys";
import { ICatalogItem, ICatalogPage } from "@/interface/IProfile";
import { catalogApi } from "@/utils/axios";

export interface ICatalogInput {
  name: string;
  description: string;
  /** positions only, and only when creating */
  departmentId?: string;
}

/** One page of everything of a kind (matching `search` when given), inactive included, newest first (admin screen only). */
export const useCatalogPage = (kind: CatalogKind, page: number, pageSize: number, search = "") =>
  useQuery({
    queryKey: [...catalogKey(kind), "admin", page, pageSize, search],
    queryFn: async () => (await catalogApi.get<ICatalogPage>(`/api/v1/admin/${kind}`, { params: { page, pageSize, ...(search && { search }) } })).data,
    // keep the previous page while the next one of the same tab loads, never another tab's rows
    placeholderData: (previous, query) => (query?.queryKey[1] === kind ? keepPreviousData(previous) : undefined),
  });

/** All departments, inactive included: to name a position's department. */
export const useAllDepartments = (enabled: boolean) =>
  useQuery({
    queryKey: [...catalogKey("departments"), "all"],
    queryFn: async () =>
      (await catalogApi.get<ICatalogItem[]>("/api/v1/departments", { params: { include_inactive: true } })).data,
    enabled,
  });

const useCatalogWrite = <T,>(kind: CatalogKind, send: (input: T) => Promise<unknown>) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: send,
    // the profile pickers read the same catalog: refresh them as well
    onSuccess: () => qc.invalidateQueries({ queryKey: catalogKey(kind) }),
  });
};

/** Creates when there is no id, otherwise updates name and description. */
export const useSaveCatalogItem = (kind: CatalogKind) =>
  useCatalogWrite(kind, ({ id, name, description, departmentId }: ICatalogInput & { id?: string }) =>
    id
      ? catalogApi.patch(`/api/v1/${kind}/${id}`, { name, description })
      : catalogApi.post(`/api/v1/${kind}`, { name, ...(description && { description }), ...(departmentId && { departmentId }) }),
  );

export const useDeleteCatalogItem = (kind: CatalogKind) =>
  useCatalogWrite(kind, (id: string) => catalogApi.delete(`/api/v1/${kind}/${id}`));

export const useSetCatalogActive = (kind: CatalogKind) =>
  useCatalogWrite(kind, ({ id, isActive }: { id: string; isActive: boolean }) =>
    catalogApi.patch(`/api/v1/${kind}/${id}`, { isActive }),
  );
