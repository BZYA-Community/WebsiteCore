export type NotificationKind = 'mention' | 'comment' | 'reply' | 'follow' | 'column' | 'review' | 'system';

export interface SystemNotification {
  kind: NotificationKind;
  senderName: string;
  profilePath?: string;
  postPath?: string;
  columnPath?: string;
  linkPath?: string;
  brief: string;
  content: string;
  timestamp: number;
}

function kindOf(message: Item.ChatHistoryItem): NotificationKind {
  if (/[@＠]/.test(message.brief || '') && message.type !== 99) return 'mention';
  if (message.column_id) return 'column';
  if (message.type === 1) return 'mention';
  if (message.type === 2) return 'comment';
  if (message.type === 3) return 'reply';
  if (message.sender_id > 0) return 'follow';
  return message.post_id ? 'review' : 'system';
}

/** Keep notification text separate from links; never interpret user text as HTML. */
export function toSystemNotification(
  message: Item.ChatHistoryItem,
): SystemNotification {
  const comment = message.comment_id ? `&comment_id=${message.comment_id}` : '';
  const columnPath =
    message.column_id && message.column_id > 0
      ? `#/columns?view=${message.column_returned ? 'returned' : message.type === 99 && !message.sender_id && !message.comment_id ? 'edit' : 'read'}&id=${message.column_id}${comment}`
      : undefined;
  // Only the pages notices are known to lead to; anything else is not a link.
  const linkPath = /^\/(?:project|event|digest)\?id=\d+$/.test(message.link ?? '') ? `#${message.link}` : undefined;
  return {
    kind: kindOf(message),
    senderName: message.sender_name || message.sender_username || '',
    profilePath:
      message.sender_id > 0 && message.sender_username
        ? `#/u?s=${encodeURIComponent(message.sender_username)}`
        : undefined,
    // Audit/comment notifications carry post_id; column notices use columnPath instead.
    postPath:
      !columnPath && message.post_id && message.post_id > 0
        ? `#/post?id=${message.post_id}${comment}`
        : undefined,
    columnPath,
    linkPath,
    brief: message.brief || '',
    content: message.content,
    timestamp: message.timestamp,
  };
}
