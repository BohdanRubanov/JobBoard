"use client";

import { useState } from "react";

import {
  useDeleteNotificationMutation,
  useGetNotificationsQuery,
  useMarkAllNotificationsReadMutation,
  useMarkNotificationReadMutation
} from "@/entities/notification/api/notificationsApi";
import { getApiErrorMessage } from "@/shared/api/error";
import { text } from "@/shared/text";
import { Button, EmptyState, ErrorState, Skeleton } from "@/shared/ui";

import styles from "./NotificationsPage.module.scss";

const PAGE_LIMIT = 20;

function formatDate(isoDate: string): string {
  try {
    return new Date(isoDate).toLocaleDateString("en-US", {
      year: "numeric",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit"
    });
  } catch {
    return isoDate;
  }
}

export function NotificationsList() {
  const [offset, setOffset] = useState(0);
  const { data, isLoading, isFetching, error, refetch } = useGetNotificationsQuery({ limit: PAGE_LIMIT, offset }, { pollingInterval: 30000 });
  const [markRead] = useMarkNotificationReadMutation();
  const [markAllRead, markAllState] = useMarkAllNotificationsReadMutation();
  const [deleteNotification] = useDeleteNotificationMutation();

  if (isLoading) {
    return (
      <div style={{ display: "grid", gap: "1rem" }}>
        <Skeleton rows={3} />
        <Skeleton rows={3} />
        <Skeleton rows={3} />
      </div>
    );
  }

  if (error) {
    return <ErrorState message={getApiErrorMessage(error)} action={<Button onClick={() => refetch()}>{text.common.retry}</Button>} />;
  }

  if (!data || data.items.length === 0) {
    return (
      <EmptyState
        title={text.candidate.notifications.noNotifs}
        description={text.candidate.notifications.allCaughtUp}
      />
    );
  }

  const hasUnread = data.unreadCount > 0;

  return (
    <div className={styles.stack}>
      {hasUnread ? (
        <div className={styles.toolbar}>
          <span>{data.unreadCount} {text.common.unread}</span>
          <Button
            type="button"
            variant="secondary"
            size="sm"
            loading={markAllState.isLoading}
            onClick={() => markAllRead()}
          >
            {text.candidate.notifications.markAllRead}
          </Button>
        </div>
      ) : null}

      <div className={`${styles.list} ${isFetching ? styles.faded : ""}`}>
        {data.items.map((notification) => (
          <article
            key={notification.id}
            className={`${styles.item} ${!notification.is_read ? styles.unread : ""}`}
          >
            <div className={styles.itemContent}>
              <div className={styles.itemHeader}>
                <span className={styles.itemTitle}>{notification.title}</span>
                <span className={styles.itemDate}>{formatDate(notification.created_at)}</span>
              </div>
              <p className={styles.itemBody}>{notification.body}</p>
            </div>
            <div className={styles.itemActions}>
              {!notification.is_read ? (
                <Button
                  type="button"
                  variant="secondary"
                  size="sm"
                  onClick={() => markRead(notification.id)}
                >
                  {text.candidate.notifications.markRead}
                </Button>
              ) : null}
              <Button
                type="button"
                variant="danger"
                size="sm"
                onClick={() => deleteNotification(notification.id)}
              >
                {text.candidate.notifications.delete}
              </Button>
            </div>
          </article>
        ))}
      </div>

      {data.meta.nextOffset !== undefined || offset > 0 ? (
        <div className={styles.pagination}>
          <Button type="button" variant="secondary" disabled={offset <= 0} onClick={() => setOffset(Math.max(0, offset - PAGE_LIMIT))}>
            {text.candidate.notifications.previous}
          </Button>
          <span>{text.candidate.notifications.page} {Math.floor(offset / PAGE_LIMIT) + 1}</span>
          <Button type="button" variant="secondary" disabled={data.meta.nextOffset === undefined} onClick={() => setOffset(data.meta.nextOffset ?? offset)}>
            {text.candidate.notifications.next}
          </Button>
        </div>
      ) : null}
    </div>
  );
}
