import { useQuery } from "@tanstack/react-query";
import { catalogApi } from "@/utils/axios";
import { ICatalogItem, IPosition } from "@/interface/IProfile";

// Catalog data changes rarely: keep it for 10 minutes.
const staleTime = 10 * 60_000;

const useCatalogList = <T,>(key: string, path: string) =>
  useQuery({ queryKey: ["catalog", key], queryFn: async () => (await catalogApi.get<T[]>(path)).data, staleTime });

export const useSkills = () => useCatalogList<ICatalogItem>("skills", "/api/v1/skills");
export const useDepartments = () => useCatalogList<ICatalogItem>("departments", "/api/v1/departments");
export const usePositions = () => useCatalogList<IPosition>("positions", "/api/v1/positions");
