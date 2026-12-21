import {useEffect, useMemo, useState} from 'react';
import {
  AlertCircle,
  CheckCircle2,
  CircleDot,
  Clock,
  Eye,
  ExternalLink,
  GitMerge,
  GitPullRequest,
  GitPullRequestClosed,
  GitPullRequestDraft,
  Inbox,
  Layers,
  XCircle
} from 'lucide-react';
import type {ProjectItem, Section, TrackedItem} from '../types';
import {relativeTime} from '../utils';

interface TaskTrackViewProps {
  prSections: Section[];
  issuesSections: Section[];
  prItems: TrackedItem[];
  issueItems: TrackedItem[];
  projectItems: ProjectItem[];
  projectScopeMissing: boolean;
  loading: boolean;
  onOpen: (url: string) => void;
}

type SubTab = 'projects' | 'pr' | 'issue';

function prStateLabel(item: TrackedItem): string {
  if (item.isDraft) return 'Draft';
  switch (item.state) {
    case 'OPEN':
      return 'Open';
    case 'MERGED':
      return 'Merged';
    case 'CLOSED':
      return 'Closed';
    default:
      return item.state || 'Open';
  }
}

function prStateClass(item: TrackedItem): string {
  if (item.isDraft) return 'bg-gray-100 text-gray-600';
  switch (item.state) {
    case 'OPEN':
      return 'bg-[#E6F4EA] text-[#2E7D32]';
    case 'MERGED':
      return 'bg-[#F3E8FF] text-[#7E22CE]';
    case 'CLOSED':
      return 'bg-[#FEE2E2] text-[#B91C1C]';
    default:
      return 'bg-gray-100 text-gray-600';
  }
}

function StateIcon({item}: {item: TrackedItem}) {
  if (item.itemType === 'issue') {
    return item.state === 'CLOSED' ? (
      <CheckCircle2 className="h-4 w-4 shrink-0 text-[#7E22CE]" />
    ) : (
      <CircleDot className="h-4 w-4 shrink-0 text-[#2E7D32]" />
    );
  }
  if (item.isDraft) return <GitPullRequestDraft className="h-4 w-4 shrink-0 text-gray-400" />;
  if (item.state === 'MERGED') return <GitMerge className="h-4 w-4 shrink-0 text-[#7E22CE]" />;
  if (item.state === 'CLOSED') {
    return <GitPullRequestClosed className="h-4 w-4 shrink-0 text-[#DC2626]" />;
  }
  return <GitPullRequest className="h-4 w-4 shrink-0 text-[#2E7D32]" />;
}

function ReviewIcon({decision}: {decision: string}) {
  if (!decision) return null;
  if (decision === 'APPROVED') {
    return (
      <span title="Review 已通過" className="inline-flex items-center text-[#2E7D32]">
        <CheckCircle2 className="h-3.5 w-3.5" />
      </span>
    );
  }
  if (decision === 'CHANGES_REQUESTED') {
    return (
      <span title="Review 需要修改" className="inline-flex items-center text-[#DC2626]">
        <XCircle className="h-3.5 w-3.5" />
      </span>
    );
  }
  if (decision === 'REVIEW_REQUIRED') {
    return (
      <span title="等待 Review" className="inline-flex items-center text-[#B45309]">
        <Eye className="h-3.5 w-3.5" />
      </span>
    );
  }
  return null;
}

function CiIcon({status}: {status: string}) {
  if (!status || status === 'NONE') return null;
  if (status === 'SUCCESS') {
    return (
      <span title="CI 通過" className="inline-flex items-center text-[#2E7D32]">
        <CheckCircle2 className="h-3.5 w-3.5" />
      </span>
    );
  }
  if (status === 'FAILURE' || status === 'ERROR') {
    return (
      <span title="CI 失敗" className="inline-flex items-center text-[#DC2626]">
        <XCircle className="h-3.5 w-3.5" />
      </span>
    );
  }
  if (status === 'PENDING' || status === 'EXPECTED') {
    return (
      <span title="CI 進行中" className="inline-flex items-center text-[#B45309]">
        <Clock className="h-3.5 w-3.5" />
      </span>
    );
  }
  return (
    <span title={`CI ${status}`} className="inline-flex items-center text-gray-400">
      <AlertCircle className="h-3.5 w-3.5" />
    </span>
  );
}

function TrackedRow({item, onOpen}: {item: TrackedItem; onOpen: (url: string) => void}) {
  const statusLabel =
    item.itemType === 'issue' ? (item.state === 'CLOSED' ? 'Closed' : 'Open') : prStateLabel(item);
  const statusClass =
    item.itemType === 'issue'
      ? item.state === 'CLOSED'
        ? 'bg-gray-100 text-gray-600'
        : 'bg-[#E6F4EA] text-[#2E7D32]'
      : prStateClass(item);
  const projectTags = item.projectStatus ?? [];

  return (
    <button
      type="button"
      disabled={!item.url}
      onClick={() => item.url && onOpen(item.url)}
      className="group flex w-full items-center gap-3 px-4 py-3 text-left transition-colors hover:bg-gray-50 disabled:cursor-default"
    >
      <StateIcon item={item} />
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-1.5">
          <span className="shrink-0 font-mono text-xs text-gray-400">#{item.number}</span>
          <span className="truncate text-sm font-medium text-[#111827]">{item.title}</span>
        </div>
        <div className="mt-1.5 flex flex-wrap items-center gap-1.5 text-[11px] text-gray-400">
          <span className="truncate">{item.repoFullName}</span>
          <span className="text-gray-300">·</span>
          <span className={`rounded-md px-1.5 py-0.5 font-medium leading-none ${statusClass}`}>
            {statusLabel}
          </span>
          {item.itemType === 'pr' && <ReviewIcon decision={item.reviewDecision} />}
          {item.itemType === 'pr' && <CiIcon status={item.ciStatus} />}
          {projectTags.map((tag) => (
            <span
              key={tag}
              className="rounded-md bg-[#F3E8FF] px-1.5 py-0.5 font-medium leading-none text-[#7E22CE]"
            >
              {tag}
            </span>
          ))}
        </div>
      </div>
      <div className="flex shrink-0 items-center gap-2 text-[11px] text-gray-400">
        <span className="tabular-nums">{relativeTime(item.updatedAt)}</span>
        <ExternalLink className="h-3.5 w-3.5 text-gray-300 opacity-0 transition-opacity group-hover:opacity-100" />
      </div>
    </button>
  );
}

function FilterChips({
  sections,
  selected,
  onSelect
}: {
  sections: Section[];
  selected: string;
  onSelect: (title: string) => void;
}) {
  if (sections.length === 0) return null;
  return (
    <div className="mb-3 flex flex-wrap gap-2">
      <button
        type="button"
        onClick={() => onSelect('')}
        className={`rounded-full border px-3 py-1 text-xs transition-colors ${
          selected === ''
            ? 'border-[#111827] bg-[#111827] font-medium text-white'
            : 'border-[#E5E7EB] bg-white text-gray-600 hover:bg-gray-50'
        }`}
      >
        全部
      </button>
      {sections.map((s) => (
        <button
          key={s.title}
          type="button"
          title={s.filters}
          onClick={() => onSelect(s.title)}
          className={`rounded-full border px-3 py-1 text-xs transition-colors ${
            selected === s.title
              ? 'border-[#111827] bg-[#111827] font-medium text-white'
              : 'border-[#E5E7EB] bg-white text-gray-600 hover:bg-gray-50'
          }`}
        >
          {s.title}
        </button>
      ))}
    </div>
  );
}

function FallbackItem({item, onOpen}: {item: TrackedItem; onOpen: (url: string) => void}) {
  return (
    <button
      type="button"
      disabled={!item.url}
      onClick={() => item.url && onOpen(item.url)}
      className="w-full rounded-lg border border-[#E5E7EB] bg-white p-2.5 text-left transition-colors hover:border-[#D1D5DB] disabled:cursor-default"
    >
      <div className="flex items-start gap-1.5">
        <StateIcon item={item} />
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-1">
            <span className="font-mono text-[11px] text-gray-400">#{item.number}</span>
            {item.isDraft && (
              <span className="rounded bg-gray-100 px-1 py-0.5 text-[10px] leading-none text-gray-500">
                Draft
              </span>
            )}
          </div>
          <div className="mt-1 line-clamp-2 text-[13px] leading-snug text-[#111827]">
            {item.title}
          </div>
          <div className="mt-1.5 flex items-center justify-between gap-2 text-[11px] text-gray-400">
            <span className="truncate">{item.repoFullName}</span>
            <span className="shrink-0 tabular-nums">{relativeTime(item.updatedAt)}</span>
          </div>
        </div>
      </div>
    </button>
  );
}

function Column({
  title,
  items,
  onOpen
}: {
  title: string;
  items: TrackedItem[];
  onOpen: (url: string) => void;
}) {
  return (
    <div className="flex min-h-[130px] flex-col rounded-xl border border-[#E5E7EB] bg-[#F9FAFB] p-3">
      <div className="mb-2 flex items-center justify-between">
        <span className="text-xs font-semibold text-gray-600">{title}</span>
        <span className="rounded-full border border-[#E5E7EB] bg-white px-1.5 py-0.5 text-[11px] tabular-nums text-gray-500">
          {items.length}
        </span>
      </div>
      <div className="space-y-2">
        {items.map((it) => (
          <FallbackItem key={it.id} item={it} onOpen={onOpen} />
        ))}
        {items.length === 0 && <div className="py-4 text-center text-[11px] text-gray-400">暫無</div>}
      </div>
    </div>
  );
}

function ProjectBoard({
  projectItems,
  onOpen
}: {
  projectItems: ProjectItem[];
  onOpen: (url: string) => void;
}) {
  const projects = useMemo(() => {
    const map = new Map<string, {title: string; columns: Map<string, ProjectItem[]>}>();
    for (const it of projectItems) {
      const key = it.projectId || it.projectTitle;
      let proj = map.get(key);
      if (!proj) {
        proj = {title: it.projectTitle || '未命名專案', columns: new Map()};
        map.set(key, proj);
      }
      const status = it.statusName || '未分組';
      const list = proj.columns.get(status) ?? [];
      list.push(it);
      proj.columns.set(status, list);
    }
    return Array.from(map.values());
  }, [projectItems]);

  return (
    <div className="space-y-5">
      {projects.map((proj) => (
        <div key={proj.title}>
          <div className="mb-2 flex items-center gap-2">
            <Layers className="h-3.5 w-3.5 text-gray-400" />
            <span className="text-sm font-semibold text-[#111827]">{proj.title}</span>
          </div>
          <div className="flex gap-3 overflow-x-auto pb-1">
            {Array.from(proj.columns.entries()).map(([status, items]) => (
              <div
                key={status}
                className="flex w-[240px] shrink-0 flex-col rounded-xl border border-[#E5E7EB] bg-[#F9FAFB] p-2.5"
              >
                <div className="mb-2 flex items-center justify-between">
                  <span className="text-xs font-semibold text-gray-600">{status}</span>
                  <span className="rounded-full border border-[#E5E7EB] bg-white px-1.5 py-0.5 text-[11px] tabular-nums text-gray-500">
                    {items.length}
                  </span>
                </div>
                <div className="space-y-2">
                  {items.map((it) => (
                    <button
                      key={it.id}
                      type="button"
                      disabled={!it.url}
                      onClick={() => it.url && onOpen(it.url)}
                      className="w-full rounded-lg border border-[#E5E7EB] bg-white p-2.5 text-left transition-colors hover:border-[#D1D5DB] disabled:cursor-default"
                    >
                      <div className="flex items-center gap-1 text-[11px] text-gray-400">
                        {it.contentType === 'PULL_REQUEST' ? (
                          <GitPullRequest className="h-3 w-3" />
                        ) : (
                          <CircleDot className="h-3 w-3" />
                        )}
                        <span className="truncate">{it.repoFullName || '未關聯倉庫'}</span>
                        {it.contentNumber > 0 && (
                          <span className="font-mono">#{it.contentNumber}</span>
                        )}
                      </div>
                      <div className="mt-1 line-clamp-2 text-[13px] leading-snug text-[#111827]">
                        {it.title}
                      </div>
                      <div className="mt-1.5 flex flex-wrap items-center gap-1.5 text-[11px] text-gray-400">
                        {it.priority && (
                          <span className="rounded bg-[#FEF3C7] px-1.5 py-0.5 leading-none text-[#B45309]">
                            {it.priority}
                          </span>
                        )}
                        {it.iteration && (
                          <span className="rounded bg-[#EEF2FF] px-1.5 py-0.5 leading-none text-[#4338CA]">
                            {it.iteration}
                          </span>
                        )}
                        <span className="ml-auto tabular-nums">{relativeTime(it.updatedAt)}</span>
                      </div>
                    </button>
                  ))}
                </div>
              </div>
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}

export default function TaskTrackView({
  prSections,
  issuesSections,
  prItems,
  issueItems,
  projectItems,
  projectScopeMissing,
  loading,
  onOpen
}: TaskTrackViewProps) {
  const [subTab, setSubTab] = useState<SubTab>('projects');
  const [prSection, setPrSection] = useState('');
  const [issueSection, setIssueSection] = useState('');

  useEffect(() => {
    if (prSection && !prSections.some((s) => s.title === prSection)) setPrSection('');
  }, [prSections, prSection]);

  useEffect(() => {
    if (issueSection && !issuesSections.some((s) => s.title === issueSection)) {
      setIssueSection('');
    }
  }, [issuesSections, issueSection]);

  const filteredPrs = useMemo(() => {
    const list = prSection ? prItems.filter((i) => i.sectionTitles.includes(prSection)) : prItems;
    return [...list].sort((a, b) => b.updatedAt.localeCompare(a.updatedAt));
  }, [prItems, prSection]);

  const filteredIssues = useMemo(() => {
    const list = issueSection
      ? issueItems.filter((i) => i.sectionTitles.includes(issueSection))
      : issueItems;
    return [...list].sort((a, b) => b.updatedAt.localeCompare(a.updatedAt));
  }, [issueItems, issueSection]);

  const subTabs: {key: SubTab; label: string}[] = [
    {key: 'projects', label: 'Projects 進度'},
    {key: 'pr', label: 'PR 追蹤'},
    {key: 'issue', label: 'Issue 追蹤'}
  ];

  function renderProjects() {
    if (loading && projectItems.length === 0 && prItems.length === 0 && issueItems.length === 0) {
      return <div className="py-10 text-center text-sm text-gray-400">正在載入任務資料…</div>;
    }
    if (projectItems.length > 0) {
      return <ProjectBoard projectItems={projectItems} onOpen={onOpen} />;
    }
    const columns = [
      {title: 'Open PR', items: prItems.filter((i) => i.state === 'OPEN')},
      {title: 'Merged PR', items: prItems.filter((i) => i.state === 'MERGED')},
      {title: 'Open Issue', items: issueItems.filter((i) => i.state === 'OPEN')},
      {
        title: 'Closed PR / Issue',
        items: [
          ...prItems.filter((i) => i.state === 'CLOSED'),
          ...issueItems.filter((i) => i.state === 'CLOSED')
        ]
      }
    ];
    const hasAny = columns.some((c) => c.items.length > 0);
    return (
      <div className="space-y-3">
        <div className="flex flex-wrap items-center gap-2 rounded-xl border border-[#E5E7EB] bg-[#F9FAFB] px-3.5 py-2.5 text-xs text-gray-500">
          <AlertCircle className="h-3.5 w-3.5 shrink-0 text-[#B45309]" />
          <span>
            {projectScopeMissing
              ? '缺少 read:project 權限，暫未取得 Projects v2 資料，已依 PR / Issue 狀態聚合。授權後點擊「立即同步」即可查看專案看板。'
              : '暫未同步到 Projects v2 資料，已依 PR / Issue 狀態聚合顯示。'}
          </span>
        </div>
        {hasAny ? (
          <div className="grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-4">
            {columns.map((c) => (
              <Column key={c.title} title={c.title} items={c.items} onOpen={onOpen} />
            ))}
          </div>
        ) : (
          <div className="flex flex-col items-center justify-center py-10 text-center">
            <Inbox className="h-6 w-6 text-gray-300" />
            <div className="mt-2 text-sm text-gray-500">暫無任務資料</div>
            <div className="mt-1 text-xs text-gray-400">點擊「立即同步」取得 PR / Issue 進展</div>
          </div>
        )}
      </div>
    );
  }

  function renderList(
    items: TrackedItem[],
    sections: Section[],
    selected: string,
    onSelect: (title: string) => void,
    emptyText: string
  ) {
    if (loading && items.length === 0) {
      return <div className="py-10 text-center text-sm text-gray-400">正在載入任務資料…</div>;
    }
    return (
      <>
        <FilterChips sections={sections} selected={selected} onSelect={onSelect} />
        {items.length === 0 ? (
          <div className="py-10 text-center text-sm text-gray-400">{emptyText}</div>
        ) : (
          <div className="divide-y divide-[#F1F3F5] overflow-hidden rounded-xl border border-[#E5E7EB] bg-white">
            {items.map((it) => (
              <TrackedRow key={it.id} item={it} onOpen={onOpen} />
            ))}
          </div>
        )}
      </>
    );
  }

  return (
    <div>
      <div className="mb-4 flex w-fit items-center gap-1 rounded-xl bg-[#F3F4F6] p-1">
        {subTabs.map((t) => (
          <button
            key={t.key}
            type="button"
            onClick={() => setSubTab(t.key)}
            className={`rounded-lg px-3 py-1.5 text-[13px] transition-colors ${
              subTab === t.key
                ? 'bg-white font-medium text-[#111827]'
                : 'text-gray-500 hover:text-gray-700'
            }`}
          >
            {t.label}
          </button>
        ))}
      </div>

      {subTab === 'projects' && renderProjects()}
      {subTab === 'pr' &&
        renderList(filteredPrs, prSections, prSection, setPrSection, '暫無匹配的 PR')}
      {subTab === 'issue' &&
        renderList(filteredIssues, issuesSections, issueSection, setIssueSection, '暫無匹配的 Issue')}
    </div>
  );
}
