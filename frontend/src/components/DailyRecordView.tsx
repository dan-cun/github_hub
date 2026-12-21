import {CalendarDays, ExternalLink, X} from 'lucide-react';
import type {Activity, DailyRecord, Dimension} from '../types';
import {
  activityMeta,
  DEFAULT_REPO_COLOR,
  formatTime,
  timeRange,
  weekdayLabel
} from '../utils';

interface DailyRecordViewProps {
  days: {date: string; record: DailyRecord}[];
  lockedDate: string | null;
  dimension: Dimension;
  loading: boolean;
  repoColors: Record<string, string>;
  onLock: (date: string) => void;
  onUnlock: () => void;
  onOpen: (url: string) => void;
}

interface FilteredGroup {
  repoFullName: string;
  activities: Activity[];
  firstTime: string;
  lastTime: string;
}

interface FilteredDay {
  date: string;
  total: number;
  groups: FilteredGroup[];
}

function filterDay(record: DailyRecord, dimension: Dimension): FilteredDay {
  const groups: FilteredGroup[] = [];
  let total = 0;
  for (const g of record.groups) {
    const acts = g.activities
      .filter((a) =>
        dimension === 'all'
          ? true
          : dimension === 'commits'
            ? a.activityType === 'commit'
            : a.activityType !== 'commit'
      )
      .sort((a, b) => a.occurredAt.localeCompare(b.occurredAt));
    if (acts.length === 0) continue;
    groups.push({
      repoFullName: g.repoFullName,
      activities: acts,
      firstTime: formatTime(acts[0].occurredAt),
      lastTime: formatTime(acts[acts.length - 1].occurredAt)
    });
    total += acts.length;
  }
  return {date: record.date, total, groups};
}

function ActivityRow({activity, onOpen}: {activity: Activity; onOpen: (url: string) => void}) {
  const meta = activityMeta(activity.activityType);
  const hasDiff = activity.additions > 0 || activity.deletions > 0;
  return (
    <button
      type="button"
      disabled={!activity.url}
      onClick={() => activity.url && onOpen(activity.url)}
      className="group flex w-full items-start gap-3 px-4 py-2.5 text-left transition-colors hover:bg-gray-50 disabled:cursor-default disabled:hover:bg-transparent"
    >
      <span className="w-10 shrink-0 pt-0.5 text-xs tabular-nums text-gray-400">
        {formatTime(activity.occurredAt)}
      </span>
      <span
        className={`shrink-0 rounded-md px-1.5 py-0.5 text-[11px] font-medium leading-none ${meta.className}`}
      >
        {meta.label}
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex items-center gap-1.5">
          <span className="truncate text-sm text-[#111827]">
            {activity.title || activity.summary || activity.id}
          </span>
          {activity.url && (
            <ExternalLink className="h-3 w-3 shrink-0 text-gray-300 opacity-0 transition-opacity group-hover:opacity-100" />
          )}
        </span>
        {activity.summary && activity.summary !== activity.title && (
          <span className="mt-0.5 block truncate text-xs text-gray-400">{activity.summary}</span>
        )}
      </span>
      {hasDiff && (
        <span className="shrink-0 pt-0.5 text-xs tabular-nums">
          <span className="text-[#2E7D32]">+{activity.additions}</span>
          <span className="ml-1 text-[#DC2626]">-{activity.deletions}</span>
        </span>
      )}
    </button>
  );
}

function RepoGroupCard({
  group,
  repoColors,
  onOpen
}: {
  group: FilteredGroup;
  repoColors: Record<string, string>;
  onOpen: (url: string) => void;
}) {
  const color = repoColors[group.repoFullName.toLowerCase()] || DEFAULT_REPO_COLOR;
  return (
    <div className="overflow-hidden rounded-xl border border-[#E5E7EB] bg-white">
      <div className="flex items-center justify-between gap-3 border-b border-[#E5E7EB] bg-[#F9FAFB] px-4 py-2.5">
        <div className="flex min-w-0 items-center gap-2">
          <span
            className="h-2 w-2 shrink-0 rounded-full"
            style={{backgroundColor: color}}
          />
          <span className="truncate text-[13px] font-medium text-[#111827]">
            {group.repoFullName}
          </span>
        </div>
        <div className="flex shrink-0 items-center gap-2 text-[11px] text-gray-400">
          <span className="rounded-md border border-[#E5E7EB] bg-white px-1.5 py-0.5 font-medium text-gray-600">
            {group.activities.length} 次
          </span>
          <span className="tabular-nums">
            {timeRange(group.firstTime, group.lastTime)}
          </span>
        </div>
      </div>
      <div className="divide-y divide-[#F1F3F5]">
        {group.activities.map((a) => (
          <ActivityRow key={a.id} activity={a} onOpen={onOpen} />
        ))}
      </div>
    </div>
  );
}

export default function DailyRecordView({
  days,
  lockedDate,
  dimension,
  loading,
  repoColors,
  onLock,
  onUnlock,
  onOpen
}: DailyRecordViewProps) {
  const filtered = days
    .map((d) => filterDay(d.record, dimension))
    .filter((d) => d.groups.length > 0);

  if (loading && days.length === 0) {
    return <div className="py-10 text-center text-sm text-gray-400">正在載入記錄…</div>;
  }

  if (!lockedDate && filtered.length === 0) {
    return (
      <div className="py-10 text-center">
        <div className="text-sm text-gray-500">暫無活動記錄</div>
        <div className="mt-1.5 text-xs text-gray-400">
          點擊上方熱力圖任意日期可鎖定查看該日明細，或點擊「立即同步」重新整理資料。
        </div>
      </div>
    );
  }

  if (lockedDate) {
    const day = filtered[0];
    return (
      <div>
        <div className="mb-3 flex items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <CalendarDays className="h-4 w-4 text-gray-400" />
            <span className="text-sm font-semibold text-[#111827] tabular-nums">
              {lockedDate}
            </span>
            <span className="text-xs text-gray-400">{weekdayLabel(lockedDate)}</span>
            <span className="text-xs text-gray-400">· 共 {day?.total ?? 0} 次</span>
          </div>
          <button
            type="button"
            onClick={onUnlock}
            className="flex items-center gap-1 rounded-lg border border-[#E5E7EB] bg-white px-2.5 py-1.5 text-xs text-gray-600 transition-colors hover:bg-gray-50"
          >
            <X className="h-3 w-3" />
            查看全部
          </button>
        </div>
        {day ? (
          <div className="space-y-3">
            {day.groups.map((g) => (
              <RepoGroupCard key={g.repoFullName} group={g} repoColors={repoColors} onOpen={onOpen} />
            ))}
          </div>
        ) : (
          <div className="py-10 text-center text-sm text-gray-400">
            該日期在所選維度下暫無活動記錄
          </div>
        )}
      </div>
    );
  }

  return (
    <div>
      <div className="mb-3 text-xs text-gray-400">近期活躍日期（點擊日期可鎖定該日）</div>
      <div className="space-y-5">
        {filtered.map((day) => (
          <div key={day.date}>
            <button
              type="button"
              onClick={() => onLock(day.date)}
              className="group mb-2 flex w-full items-center justify-between gap-3 rounded-lg text-left"
            >
              <span className="flex items-center gap-2">
                <span className="text-sm font-semibold text-[#111827] tabular-nums group-hover:underline">
                  {day.date}
                </span>
                <span className="text-xs text-gray-400">{weekdayLabel(day.date)}</span>
              </span>
              <span className="text-xs text-gray-400 tabular-nums">共 {day.total} 次</span>
            </button>
            <div className="space-y-3">
              {day.groups.map((g) => (
                <RepoGroupCard
                  key={g.repoFullName}
                  group={g}
                  repoColors={repoColors}
                  onOpen={onOpen}
                />
              ))}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
