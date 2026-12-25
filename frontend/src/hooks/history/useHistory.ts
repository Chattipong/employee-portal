import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { IPage } from "@/interface/IApi";
import { IHistoryItem } from "@/interface/IHistory";
import { historyApi } from "@/utils/axios";

/** The server decides how far back history goes (HISTORY_RETENTION_DAYS, 7). */
export const useHistory = (page: number, pageSize: number) =>
  useQuery({
    queryKey: ["history", page, pageSize],
    queryFn: async () =>
      (await historyApi.get<IPage<IHistoryItem>>("/api/v1/profile/me/history", { params: { page, pageSize } }))
        .data,
    // changes arrive through Kafka shortly after saving, so always ask again
    staleTime: 0,
    refetchOnMount: "always",
    placeholderData: keepPreviousData,
  });
