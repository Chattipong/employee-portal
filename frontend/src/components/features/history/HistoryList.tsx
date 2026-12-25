import { Card, Icon } from "@/components/common";
import { IHistoryItem } from "@/interface/IHistory";
import { ChangeValue } from "./ChangeValue";
import { fieldIcon, fieldLabel, formatDateTime, formatRelative } from "./format";

function HistoryRow({ item }: { item: IHistoryItem }) {
  return (
    <li className="p-gutter-md sm:p-gutter-lg flex flex-col sm:flex-row sm:items-start sm:justify-between gap-gutter-sm sm:gap-gutter-lg">
      <div className="flex items-start gap-gutter-md min-w-0">
        <div className="w-9 h-9 rounded bg-light-surface-container flex items-center justify-center text-light-on-surface-variant shrink-0">
          <Icon name={fieldIcon(item.fieldName)} className="text-[20px]" />
        </div>
        <div className="flex flex-col gap-gutter-xs min-w-0">
          {item.fieldName === "photo_url" ? (
            // stored values are file paths: saying that it changed is all a reader needs
            <span className="font-title text-title-sm text-light-on-surface leading-9">Change profile photo</span>
          ) : (
            <>
              <span className="font-title text-title-sm text-light-on-surface">{fieldLabel(item.fieldName)}</span>
              <ChangeValue item={item} />
            </>
          )}
        </div>
      </div>
      <time
        dateTime={item.changedAt}
        title={formatDateTime(item.changedAt)}
        className="font-body text-body-sm text-light-on-surface-variant tabular-nums sm:shrink-0 cursor-help pl-[52px] sm:pl-0"
      >
        {formatRelative(item.changedAt)}
      </time>
    </li>
  );
}

export function HistoryList({ items }: { items: IHistoryItem[] }) {
  return (
    <Card>
      <ul aria-label="Profile changes" className="divide-y divide-light-outline-variant/40">
        {items.map((item) => (
          <HistoryRow key={item.id} item={item} />
        ))}
      </ul>
    </Card>
  );
}
