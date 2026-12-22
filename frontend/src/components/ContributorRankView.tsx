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

interface RankSection {
  key: string;
  domKey: string;
  repoFullName: string;
  items: Contributor[];
  totalContributors: number;
  totalContributions: number;
  syncedAt: string;
  viewerRank: number;
}

function contributorKey(item: Contributor): string {
  if (item.key) return item.key;
  return `${item.isAnonymous ? 'anon' : 'user'}:${(item.login || item.name).toLowerCase()}`;
}

function repoDomKey(fullName: string): string {
  return fullName.toLowerCase().replace(/[^a-z0-9]+/g, '-');
}

function rankClass(rank: number): string {
  if (rank === 1) return 'border-[#FDE68A] bg-[#FEF3C7] text-[#B45309]';
  if (rank === 2) return 'border-[#E5E7EB] bg-[#F3F4F6] text-[#4B5563]';
  if (rank === 3) return 'border-[#FED7AA] bg-[#FFEDD5] text-[#C2410C]';
  return 'border-[#E5E7EB] bg-white text-gray-500';
}

function roleLabel(role?: string): string {
  if (role === 'admin') return 'Admin';
  if (role === 'committer') return 'Committer';
  return role ?? '';
}

function roleClass(role?: string): string {
  if (role === 'admin') return 'border-[#FDE68A] bg-[#FEF3C7] text-[#B45309]';
  if (role === 'committer') return 'border-[#C7D2FE] bg-[#EEF2FF] text-[#4338CA]';
  return 'border-[#E5E7EB] bg-white text-gray-500';
}

function RoleBadge({role}: {role?: string}) {
  if (!role) return null;
  return (
    <span
      title={role === 'admin' ? 'Apache PMC 管理员' : 'Apache Committer'}
      className={`shrink-0 rounded-md border px-1.5 py-0.5 text-[10px] font-semibold leading-none ${roleClass(role)}`}
    >
      {roleLabel(role)}
    </span>
  );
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

function buildSections(ranking: ContributorRanking | null, scopeRepo: string): RankSection[] {
  if (!ranking) return [];
  if (scopeRepo) {
    return [
      {
        key: scopeRepo.toLowerCase(),
        domKey: repoDomKey(scopeRepo),
        repoFullName: scopeRepo,
        items: ranking.items ?? [],
        totalContributors: ranking.totalContributors,
        totalContributions: ranking.totalContributions,
        syncedAt: ranking.syncedAt,
        viewerRank: ranking.viewerRank
      }
    ];
  }
  return (ranking.groups ?? []).map((group) => ({
    key: group.repoFullName.toLowerCase(),
    domKey: repoDomKey(group.repoFullName),
    repoFullName: group.repoFullName,
    items: group.items ?? [],
    totalContributors: group.totalContributors,
    totalContributions: group.totalContributions,
    syncedAt: group.syncedAt,
    viewerRank: group.viewerRank
  }));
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
  const [jumpTarget, setJumpTarget] = useState<{domKey: string; token: number} | null>(null);

  useEffect(() => {
    setQuery('');
    setJumpTarget(null);
  }, [scopeRepo]);

  const sections = useMemo(() => buildSections(ranking, scopeRepo), [ranking, scopeRepo]);
  const viewer = ranking?.viewer ?? '';
  const normalizedQuery = query.trim().toLowerCase();

  const filteredSections = useMemo(() => {
    if (!normalizedQuery) return sections;
    return sections.map((section) => ({
      ...section,
      items: section.items.filter(
        (c) =>
          c.login.toLowerCase().includes(normalizedQuery) ||
          c.name.toLowerCase().includes(normalizedQuery)
      )
    }));
  }, [sections, normalizedQuery]);

  const matchedCount = filteredSections.reduce((sum, section) => sum + section.items.length, 0);
  const visibleSections = normalizedQuery
    ? filteredSections.filter((section) => section.items.length > 0)
    : filteredSections;
  const hasAnyItems = sections.some((section) => section.items.length > 0);
  const singleSection = scopeRepo ? sections[0] : undefined;

  useEffect(() => {
    if (!jumpTarget) return;
    const login = viewer.toLowerCase();
    if (!login) return;
    const el = document.getElementById(`contributor-row-${jumpTarget.domKey}-${login}`);
    el?.scrollIntoView({block: 'center', behavior: 'smooth'});
  }, [jumpTarget, query, viewer, ranking]);

  function jumpToViewer(section: RankSection) {
    setQuery('');
    setJumpTarget((prev) => ({domKey: section.domKey, token: (prev?.token ?? 0) + 1}));
  }

  if (loading && !ranking) {
    return <div className="py-12 text-center text-sm text-gray-400">正在加载贡献者排名…</div>;
  }

  if (!ranking || sections.length === 0 || !hasAnyItems) {
    return (
      <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-[#E5E7EB] bg-[#F9FAFB] py-12 text-center">
        <Users className="h-7 w-7 text-gray-300" />
        <div className="mt-2 text-sm text-gray-500">暂无贡献者资料</div>
        <div className="mt-1 text-xs text-gray-400">
          点击「立即同步」通过 GitHub API 分页拉取完整贡献者清单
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

  const maxContributions = singleSection?.items.length
    ? singleSection.items[0].contributions
    : 0;
  const barPct = (value: number, max: number) => {
    if (max <= 0) return 0;
    return Math.max(3, Math.round((value / max) * 100));
  };

  return (
    <div>
      <div className="mb-4 flex flex-wrap items-start justify-between gap-3">
        <div className="flex min-w-0 items-start gap-2.5">
          <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-[#E6F4EA] text-[#2E7D32]">
            <Trophy className="h-4 w-4" />
          </span>
          <div className="min-w-0">
            <div className="text-sm font-semibold text-[#111827]">
              {scopeRepo ? `${scopeRepo} 贡献者排名` : '各仓库贡献者排名'}
            </div>
            <div className="mt-0.5 text-[11px] text-gray-400">
              {scopeRepo
                ? 'GitHub REST API 分页拉取完整清单 · 仅统计当前仓库 · 按贡献次数降序，同次数并列排名'
                : '按仓库分别展示完整排名 · 仅统计各自仓库内的贡献，不跨仓库合并'}
            </div>
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {scopeRepo ? (
            <>
              <span className="inline-flex items-center gap-1.5 rounded-full border border-[#E5E7EB] bg-[#F9FAFB] px-2.5 py-1 text-[11px] text-gray-500">
                <Users className="h-3 w-3" />
                贡献者{' '}
                <span className="font-semibold tabular-nums text-[#111827]">
                  {ranking.totalContributors.toLocaleString()}
                </span>{' '}
                人
              </span>
              <span className="inline-flex items-center gap-1.5 rounded-full border border-[#E5E7EB] bg-[#F9FAFB] px-2.5 py-1 text-[11px] text-gray-500">
                总贡献{' '}
                <span className="font-semibold tabular-nums text-[#111827]">
                  {ranking.totalContributions.toLocaleString()}
                </span>{' '}
                次
              </span>
              {ranking.viewerRank > 0 && (
                <button
                  type="button"
                  onClick={() => singleSection && jumpToViewer(singleSection)}
                  title={`定位到 @${viewer}`}
                  className="inline-flex items-center gap-1.5 rounded-full border border-[#A7F3D0] bg-[#F0FDF4] px-2.5 py-1 text-[11px] font-medium text-[#2E7D32] transition-colors hover:bg-[#E6F4EA]"
                >
                  <UserRound className="h-3 w-3" />
                  我的排名 #{ranking.viewerRank}
                </button>
              )}
            </>
          ) : (
            <>
              <span className="inline-flex items-center gap-1.5 rounded-full border border-[#E5E7EB] bg-[#F9FAFB] px-2.5 py-1 text-[11px] text-gray-500">
                <Users className="h-3 w-3" />
                仓库{' '}
                <span className="font-semibold tabular-nums text-[#111827]">
                  {sections.length.toLocaleString()}
                </span>{' '}
                个
              </span>
              <span className="inline-flex items-center gap-1.5 rounded-full border border-[#E5E7EB] bg-[#F9FAFB] px-2.5 py-1 text-[11px] text-gray-500">
                总贡献{' '}
                <span className="font-semibold tabular-nums text-[#111827]">
                  {sections
                    .reduce((sum, section) => sum + section.totalContributions, 0)
                    .toLocaleString()}
                </span>{' '}
                次
              </span>
            </>
          )}
        </div>
      </div>

      <div className="mb-3 flex flex-wrap items-center gap-2">
        <div className="relative w-full max-w-[280px]">
          <Search className="pointer-events-none absolute left-2.5 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-gray-400" />
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="搜索贡献者，查看其排名位置"
            className="w-full rounded-xl border border-[#E5E7EB] bg-white py-1.5 pl-8 pr-3 text-xs text-[#111827] outline-none transition-colors placeholder:text-gray-400 focus:border-[#9CA3AF]"
          />
        </div>
        {query && (
          <>
            <span className="text-[11px] text-gray-400">
              匹配 {matchedCount} 人（保留原始排名）
            </span>
            <button
              type="button"
              onClick={() => setQuery('')}
              className="text-[11px] text-gray-400 transition-colors hover:text-gray-600"
            >
              清除搜索
            </button>
          </>
        )}
      </div>

      {!normalizedQuery && singleSection && singleSection.items.length > 0 && (
        <div className="mb-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
          {singleSection.items.slice(0, 3).map((item) => (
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
                    <RoleBadge role={item.role} />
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
                  <div className="text-[10px] text-gray-400">次贡献</div>
                </div>
              </div>
              <div className="mt-3 h-1.5 overflow-hidden rounded-full bg-[#E5E7EB]">
                <div
                  className="h-full rounded-full bg-[#2E7D32]"
                  style={{width: `${barPct(item.contributions, maxContributions)}%`}}
                />
              </div>
            </button>
          ))}
        </div>
      )}

      {normalizedQuery && matchedCount === 0 ? (
        <div className="rounded-xl border border-[#E5E7EB] bg-white py-10 text-center text-sm text-gray-400">
          没有匹配的贡献者
        </div>
      ) : (
        <div className="space-y-5">
          {visibleSections.map((section) => {
            const color =
              repoColors[section.repoFullName.toLowerCase()] || DEFAULT_REPO_COLOR;
            const sectionMax = section.items.length > 0 ? section.items[0].contributions : 0;
            return (
              <div
                key={section.key}
                className="overflow-hidden rounded-xl border border-[#E5E7EB] bg-white"
              >
                <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#E5E7EB] bg-[#F9FAFB] px-4 py-2.5">
                  <div className="flex min-w-0 items-center gap-2">
                    <span
                      className="h-2 w-2 shrink-0 rounded-full"
                      style={{backgroundColor: color}}
                    />
                    <span className="truncate text-[13px] font-semibold text-[#111827]">
                      {section.repoFullName}
                    </span>
                  </div>
                  <div className="flex flex-wrap items-center gap-2 text-[11px] text-gray-400">
                    <span className="tabular-nums">
                      贡献者{' '}
                      <span className="font-semibold text-[#111827]">
                        {section.totalContributors.toLocaleString()}
                      </span>{' '}
                      人
                    </span>
                    <span className="text-gray-300">·</span>
                    <span className="tabular-nums">
                      总贡献{' '}
                      <span className="font-semibold text-[#111827]">
                        {section.totalContributions.toLocaleString()}
                      </span>{' '}
                      次
                    </span>
                    {section.syncedAt && (
                      <>
                        <span className="text-gray-300">·</span>
                        <span className="tabular-nums">
                          更新于 {formatDateTime(section.syncedAt)}
                        </span>
                      </>
                    )}
                    {section.viewerRank > 0 && (
                      <button
                        type="button"
                        onClick={() => jumpToViewer(section)}
                        title={`定位到 @${viewer}`}
                        className="inline-flex items-center gap-1 rounded-full border border-[#A7F3D0] bg-[#F0FDF4] px-2 py-0.5 text-[11px] font-medium text-[#2E7D32] transition-colors hover:bg-[#E6F4EA]"
                      >
                        <UserRound className="h-3 w-3" />
                        我的排名 #{section.viewerRank}
                      </button>
                    )}
                  </div>
                </div>
                <div className="flex items-center justify-between border-b border-[#F1F3F5] px-4 py-2 text-[11px] font-medium text-gray-400">
                  <span>
                    {normalizedQuery
                      ? `匹配 ${section.items.length} / ${section.totalContributors} 人`
                      : `完整榜单 · ${section.items.length} 人`}
                  </span>
                  <span>排名 / 贡献者 / 贡献次数</span>
                </div>
                {section.items.length === 0 ? (
                  <div className="py-10 text-center text-sm text-gray-400">
                    没有匹配的贡献者
                  </div>
                ) : (
                  <div className="max-h-[540px] overflow-y-auto">
                    {section.items.map((item) => {
                      const isViewer =
                        viewer !== '' &&
                        item.login !== '' &&
                        item.login.toLowerCase() === viewer.toLowerCase();
                      const key = contributorKey(item);
                      return (
                        <button
                          key={key}
                          id={
                            item.login
                              ? `contributor-row-${section.domKey}-${item.login.toLowerCase()}`
                              : undefined
                          }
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
                                {item.name || item.login || '匿名贡献者'}
                              </span>
                              {item.login && (
                                <span className="shrink-0 truncate text-[11px] text-gray-400">
                                  @{item.login}
                                </span>
                              )}
                              <RoleBadge role={item.role} />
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
                          </span>
                          <span className="hidden w-[130px] shrink-0 md:block">
                            <span className="block h-1.5 overflow-hidden rounded-full bg-[#F1F3F5]">
                              <span
                                className={`block h-full rounded-full ${
                                  isViewer ? 'bg-[#2E7D32]' : 'bg-[#5BB974]'
                                }`}
                                style={{
                                  width: `${barPct(item.contributions, sectionMax)}%`
                                }}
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
            );
          })}
        </div>
      )}
    </div>
  );
}
