import { baseApi } from "@/shared/api/baseApi";
import type { ApiSuccessResponse, PaginationMeta } from "@/shared/types/api";

export type Notification = {
  id: string;
  user_id: string;
  type: string;
  title: string;
  body: string;
  payload: Record<string, unknown>;
  is_read: boolean;
  read_at?: string;
  created_at: string;
};

export type NotificationsQuery = {
  is_read?: "true" | "false";
  limit?: number;
  offset?: number;
};

type BackendListMeta = {
  limit?: number;
  offset?: number;
  returned?: number;
  next_offset?: number;
  unread_count?: number;
};

export type NotificationsListResult = {
  items: Notification[];
  meta: PaginationMeta;
  unreadCount: number;
};

function mapMeta(meta: BackendListMeta | undefined, itemCount: number): PaginationMeta {
  return {
    limit: meta?.limit ?? itemCount,
    offset: meta?.offset ?? 0,
    returned: meta?.returned ?? itemCount,
    nextOffset: meta?.next_offset
  };
}

type MessageResponse = { message: string };

export const notificationsApi = baseApi.injectEndpoints({
  endpoints: (builder) => ({
    getNotifications: builder.query<NotificationsListResult, NotificationsQuery | void>({
      query: (params) => ({
        url: "/notifications/",
        params: params
          ? Object.fromEntries(
              Object.entries(params).filter(([, v]) => v != null && String(v) !== "")
            )
          : {}
      }),
      keepUnusedDataFor: 120,
      transformResponse: (response: ApiSuccessResponse<Notification[], BackendListMeta>) => {
        const meta = (response as { meta?: BackendListMeta }).meta;
        return {
          items: response.data,
          meta: mapMeta(meta, response.data.length),
          unreadCount: meta?.unread_count ?? 0
        };
      },
      providesTags: (result) =>
        result
          ? [
              ...result.items.map((n) => ({ type: "Notification" as const, id: n.id })),
              { type: "Notification", id: "LIST" }
            ]
          : [{ type: "Notification", id: "LIST" }]
    }),

    markNotificationRead: builder.mutation<MessageResponse, string>({
      query: (id) => ({
        url: `/notifications/${id}/read`,
        method: "POST"
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data,
      invalidatesTags: (_result, _error, id) => [
        { type: "Notification", id },
        { type: "Notification", id: "LIST" }
      ]
    }),

    markAllNotificationsRead: builder.mutation<MessageResponse, void>({
      query: () => ({
        url: "/notifications/read-all",
        method: "POST"
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data,
      invalidatesTags: [{ type: "Notification", id: "LIST" }]
    }),

    deleteNotification: builder.mutation<MessageResponse, string>({
      query: (id) => ({
        url: `/notifications/${id}`,
        method: "DELETE"
      }),
      transformResponse: (response: ApiSuccessResponse<MessageResponse>) => response.data,
      invalidatesTags: (_result, _error, id) => [
        { type: "Notification", id },
        { type: "Notification", id: "LIST" }
      ]
    })
  })
});

export const {
  useGetNotificationsQuery,
  useMarkNotificationReadMutation,
  useMarkAllNotificationsReadMutation,
  useDeleteNotificationMutation
} = notificationsApi;
