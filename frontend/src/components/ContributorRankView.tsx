import {useEffect, useMemo, useState} from 'react';
import {ExternalLink, RefreshCw, Search, Trophy, UserRound, Users} from 'lucide-react';
import type {Contributor, ContributorRanking} from '../types';
import {DEFAULT_REPO_COLOR, formatDateTime, shortRepo} from '../utils';

interface ContributorRankViewProps {
  ranking: ContributorRanking | null;
  loading: boolean;
  syncing: boolean;
  scopeRepo: string;
  repoColors: Record<string, string>;
  onOpen: (url: string) => void;
  onSync: () => void;
}

function contributorKey(item: Contributor): string {
  if (item.key) return item.key;
  return `${item.isAnonymous ? 'anon' : 'user'}:${(item.login || item.name).toLowerCase()}`;
}

function rankClass(rank: number): string {
  if (rank === 1) return 'border-[#FDE68A] bg-[#FEF3C7] text-[#B45309]';
  if (rank === 2) return 'border-[#E5E7EB] bg-[#F3F4F6] text-[#4B5563]';
  if (rank === 3) return 'border-[#FED7AA] bg-[#FFEDD5] text-[#C2410C]';
  return 'border-[#E5E7EB] bg-white text-gray-500';
}

function Avatar({item, size = 'sm'}: {item: Contributor; size?: 'sm' | 'md'}) {
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    setFailed(false);
  }, [item.avatarUrl]);

  const dims = size === 'md' ? 'h-11 w-11 text-sm' : 'h-7 w-7 text-[11px]';
  const initial = (item.name || item.login || '?').trim().charAt(0).toUpperCase();
  if (item.isAnonymous || !item.avatarUrl || failed) {
    return (
      <span
        className={`flex ${dims} shrink-0 items-center justify-center rounded-full bg-[#F3F4F6] text-gray-500`}
      >
        {item.isAnonymous ? <UserRound className="h-4 w-4" /> : initial}
      </span>
    );
  }
  return (
    <span
      className={`relative flex ${dims} shrink-0 items-center justify-center overflow-hidden rounded-full border border-[#E5E7EB] bg-[#F3F4F6] text-gray-500`}
    >
      {initial}
      {!failed && (
        <img
          src={item.avatarUrl}
          alt=""
          loading="lazy"
          referrerPolicy="no-referrer"
          onError={() => setFailed(true)}
          className="absolute inset-0 h-full w-full object-cover"
        />
      )}
    </span>
  );
}

function BreakdownChips({
  items,
  repoColors
}: {
  items?: {repoFullName: string; contributions: number}[];
  repoColors: Record<string, string>;
}) {
  if (!items || items.length === 0) return null;
  const shown = items.slice(0, 3);
  return (
    <div className="mt-1 flex flex-wrap items-center gap-1">
      {shown.map((r) => (
        <span
          key={r.repoFullName}
          className="inline-flex items-center gap-1 rounded-md border border-[#E5E7EB] bg-[#F9FAFB] px-1.5 py-0.5 text-[10px] leading-none text-gray-500"
        >
          <span
            className="h-1.5 w-1.5 shrink-0 rounded-full"
            style={{
              backgroundColor: repoColors[r.repoFullName.toLowerCase()] || DEFAULT_REPO_COLOR
            }}
          />
          <span>{shortRepo(r.repoFullName)}</span>
          <span className="tabular-nums text-gray-400">{r.contributions.toLocaleString()}</span>
        </span>
      ))}
      {items.length > 3 && (
        <span className="text-[10px] text-gray-400">+{items.length - 3}</span>
      )}
    </div>
  );
}

export default function ContributorRankView({
  ranking,
  loading,
  syncing,
  scopeRepo,
  repoColors,
  onOpen,
  onSync
}: ContributorRankViewProps) {
  const [query, setQuery] = useState('');
  const [jumpToken, setJumpToken] = useState(0);

  useEffect(() => {
    setQuery('');
  }, [scopeRepo]);

  const items = ranking?.items ?? [];
  const viewer = ranking?.viewer ?? '';
  const maxContributions = items.length > 0 ? items[0].contributions : 0;
  const barPct = (value: number) => {
    if (maxContributions <= 0) return 0;
    return Math.max(3, Math.round((value / maxContributions) * 100));
  };

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return items;
    return items.filter(
      (c) =>
        c.login.toLowerCase().includes(q) || c.name.toLowerCase().includes(q)
    );
  }, [items, query]);

  useEffect(() => {
    if (!jumpToken) return;
    const login = viewer.toLowerCase();
    if (!login) return;
    const el = document.getElementById(`contributor-row-${login}`);
    el?.scrollIntoView({block: 'center', behavior: 'smooth'});
  }, [jumpToken, query, viewer, ranking]);

  function jumpToViewer() {
    setQuery('');
    setJumpToken((v) => v + 1);
  }

  if (loading && !ranking) {
    return <div className="py-12 text-center text-sm text-gray-400">正在載入貢獻者排名…</div>;
  }

  if (!ranking || items.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-[#E5E7EB] bg-[#F9FAFB] py-12 text-center">
        <Users className="h-7 w-7 text-gray-300" />
        <div className="mt-2 text-sm text-gray-500">暫無貢獻者資料</div>
        <div className="mt-1 text-xs text-gray-400">
          點擊「立即同步」透過 GitHub API 分頁拉取完整貢獻者清單
        </div>
        <button
          type="button"
          onClick={onSync}
          disabled={syncing}
          className="mt-4 inline-flex items-center gap-2 rounded-xl border border-[#E5E7EB] bg-white px-3.5 py-2 text-xs font-medium text-[#111827] transition-colors hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-60"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${syncing ? 'animate-spin' : ''}`} />
          {syncing ? '同步中…' : '立即同步'}
        </button>
      </div>
    );
  }

  return (
    <div>
      <div className="mb-4 flex flex-wrap items-start justify-between gap-3">
        <div className="flex min-w-0 items-start gap-2.5">
          <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-[#E6F4EA] text-[#2E7D32]">
            <Trophy className="h-4 w-4" />
          </span>
          <div className="min-w-0">
            <div className="text-sm font-semibold text-[#111827]">
              {scopeRepo ? `${scopeRepo} 貢獻者排名` : '全部啟用倉庫貢獻者排名'}
            </div>
            <div className="mt-0.5 text-[11px] text-gray-400">
              GitHub REST API 分頁拉取完整清單 · 依貢獻次數降序，同次數並列排名
              {ranking.syncedAt ? ` · 更新於 ${formatDateTime(ranking.syncedAt)}` : ''}
            </div>
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <span className="inline-flex items-center gap-1.5 rounded-full border border-[#E5E7EB] bg-[#F9FAFB] px-2.5 py-1 text-[11px] text-gray-500">
            <Users className="h-3 w-3" />
            貢獻者 <span className="font-semibold tabular-nums text-[#111827]">{ranking.totalContributors.toLocaleString()}</span> 人
          </span>
          <span className="inline-flex items-center gap-1.5 rounded-full border border-[#E5E7EB] bg-[#F9FAFB] px-2.5 py-1 text-[11px] text-gray-500">
            總貢獻 <span className="font-semibold tabular-nums text-[#111827]">{ranking.totalContributions.toLocaleString()}</span> 次
          </span>
          {ranking.viewerRank > 0 && (
            <button
              type="button"
              onClick={jumpToViewer}
              title={`定位到 @${viewer}`}
              className="inline-flex items-center gap-1.5 rounded-full border border-[#A7F3D0] bg-[#F0FDF4] px-2.5 py-1 text-[11px] font-medium text-[#2E7D32] transition-colors hover:bg-[#E6F4EA]"
            >
              <UserRound className="h-3 w-3" />
              我的排名 #{ranking.viewerRank}
            </button>
          )}
        </div>
      </div>

      <div className="mb-3 flex flex-wrap items-center gap-2">
        <div className="relative w-full max-w-[280px]">
          <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-gray-400" />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="搜尋貢獻者，查看其排名位置"
            className="w-full rounded-xl border border-[#E5E7EB] bg-white py-1.5 pl-8 pr-3 text-xs text-[#111827] outline-none transition-colors placeholder:text-gray-400 focus:border-[#9CA3AF]"
          />
        </div>
        {query && (
          <>
            <span className="text-[11px] text-gray-400">
              匹配 {filtered.length} 人（保留原始排名）
            </span>
            <button
              type="button"
              onClick={() => setQuery('')}
              className="text-[11px] text-gray-400 transition-colors hover:text-gray-600"
            >
              清除搜尋
            </button>
          </>
        )}
      </div>

      {!query && (
        <div className="mb-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
          {items.slice(0, 3).map((item) => (
            <button
              key={contributorKey(item)}
              type="button"
              disabled={!item.profileUrl}
              onClick={() => item.profileUrl && onOpen(item.profileUrl)}
              className={`group overflow-hidden rounded-xl border p-3.5 text-left transition-colors disabled:cursor-default ${
                item.rank === 1
                  ? 'border-[#BBF7D0] bg-[#F0FDF4]/70 hover:bg-[#F0FDF4]'
                  : 'border-[#E5E7EB] bg-[#F9FAFB] hover:bg-white'
              }`}
            >
              <div className="flex items-center gap-3">
                <Avatar item={item} size="md" />
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-1.5">
                    <span
                      className={`inline-flex h-5 min-w-[22px] shrink-0 items-center justify-center rounded-md border px-1 text-[11px] font-semibold tabular-nums ${rankClass(item.rank)}`}
                    >
                      #{item.rank}
                    </span>
                    <span className="truncate text-sm font-semibold text-[#111827]">
                      {item.name || item.login}
                    </span>
                  </div>
                  {item.login && (
                    <div className="mt-0.5 truncate text-[11px] text-gray-400">
                      @{item.login}
                    </div>
                  )}
                </div>
                <div className="shrink-0 text-right">
                  <div className="text-base font-semibold tabular-nums text-[#111827]">
                    {item.contributions.toLocaleString()}
                  </div>
                  <div className="text-[10px] text-gray-400">次貢獻</div>
                </div>
              </div>
              <div className="mt-3 h-1.5 overflow-hidden rounded-full bg-[#E5E7EB]">
                <div
                  className="h-full rounded-full bg-[#2E7D32]"
                  style={{width: `${barPct(item.contributions)}%`}}
                />
              </div>
              <BreakdownChips items={item.repoBreakdowns} repoColors={repoColors} />
            </button>
          ))}
        </div>
      )}

      <div className="overflow-hidden rounded-xl border border-[#E5E7EB] bg-white">
        <div className="flex items-center justify-between border-b border-[#F1F3F5] bg-[#F9FAFB] px-4 py-2 text-[11px] font-medium text-gray-400">
          <span>
            {query ? `搜尋結果 · ${filtered.length} 人` : `完整榜單 · ${items.length} 人`}
          </span>
          <span>排名 / 貢獻者 / 貢獻次數</span>
        </div>
        {filtered.length === 0 ? (
          <div className="py-10 text-center text-sm text-gray-400">沒有匹配的貢獻者</div>
        ) : (
          <div className="max-h-[540px] overflow-y-auto">
            {filtered.map((item) => {
              const isViewer =
                viewer !== '' &&
                item.login !== '' &&
                item.login.toLowerCase() === viewer.toLowerCase();
              const key = contributorKey(item);
              return (
                <button
                  key={key}
                  id={item.login ? `contributor-row-${item.login.toLowerCase()}` : undefined}
                  type="button"
                  disabled={!item.profileUrl}
                  onClick={() => item.profileUrl && onOpen(item.profileUrl)}
                  className={`group flex w-full items-center gap-3 border-b border-[#F1F3F5] px-4 py-2.5 text-left transition-colors last:border-b-0 disabled:cursor-default ${
                    isViewer ? 'bg-[#F0FDF4]/70 hover:bg-[#F0FDF4]' : 'hover:bg-gray-50'
                  }`}
                >
                  <span
                    className={`flex h-6 w-8 shrink-0 items-center justify-center rounded-md border text-[11px] font-semibold tabular-nums ${rankClass(item.rank)}`}
                  >
                    {item.rank}
                  </span>
                  <Avatar item={item} />
                  <span className="min-w-0 flex-1">
                    <span className="flex items-center gap-1.5">
                      <span className="truncate text-[13px] font-medium text-[#111827]">
                        {item.name || item.login || '匿名貢獻者'}
                      </span>
                      {item.login && (
                        <span className="shrink-0 truncate text-[11px] text-gray-400">
                          @{item.login}
                        </span>
                      )}
                      {isViewer && (
                        <span className="shrink-0 rounded bg-[#E6F4EA] px-1.5 py-0.5 text-[10px] font-medium leading-none text-[#2E7D32]">
                          我
                        </span>
                      )}
                      {item.isAnonymous && (
                        <span className="shrink-0 rounded bg-gray-100 px-1.5 py-0.5 text-[10px] leading-none text-gray-500">
                          匿名
                        </span>
                      )}
                    </span>
                    <BreakdownChips items={item.repoBreakdowns} repoColors={repoColors} />
                  </span>
                  <span className="hidden w-[130px] shrink-0 md:block">
                    <span className="block h-1.5 overflow-hidden rounded-full bg-[#F1F3F5]">
                      <span
                        className={`block h-full rounded-full ${
                          isViewer ? 'bg-[#2E7D32]' : 'bg-[#5BB974]'
                        }`}
                        style={{width: `${barPct(item.contributions)}%`}}
                      />
                    </span>
                  </span>
                  <span className="w-14 shrink-0 text-right text-[13px] font-semibold tabular-nums text-[#111827]">
                    {item.contributions.toLocaleString()}
                  </span>
                  {item.profileUrl && (
                    <ExternalLink className="h-3.5 w-3.5 shrink-0 text-gray-300 opacity-0 transition-opacity group-hover:opacity-100" />
                  )}
                </button>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}
