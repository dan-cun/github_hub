import {Activity, Layers, RefreshCw, Settings2} from 'lucide-react';
import type {Repo, SyncProgress} from '../types';
import {DEFAULT_REPO_COLOR, formatDateTime} from '../utils';

interface SidebarProps {
  repos: Repo[];
  selectedRepo: string;
  onSelect: (repo: string) => void;
  syncing: boolean;
  progress: SyncProgress | null;
  lastSyncedAt: string;
  onSync: () => void;
  onManage: () => void;
}

export default function Sidebar({
  repos,
  selectedRepo,
  onSelect,
  syncing,
  progress,
  lastSyncedAt,
  onSync,
  onManage
}: SidebarProps) {
  const enabledRepos = repos.filter((r) => r.enabled);
  const totalOpenPrs = enabledRepos.reduce((sum, r) => sum + r.openPrs, 0);
  const totalOpenIssues = enabledRepos.reduce((sum, r) => sum + r.openIssues, 0);
  const pct =
    progress && progress.total > 0
      ? Math.min(100, Math.round((progress.current / progress.total) * 100))
      : null;

  return (
    <aside className="flex h-screen w-[230px] shrink-0 flex-col border-r border-[#E5E7EB] bg-white">
      <div className="flex items-center gap-2.5 px-4 pb-3 pt-5">
        <span className="flex h-7 w-7 items-center justify-center rounded-lg bg-[#111827] text-white">
          <Activity className="h-4 w-4" />
        </span>
        <div className="min-w-0">
          <div className="text-sm font-semibold leading-tight text-[#111827]">gh-dash</div>
          <div className="text-[11px] leading-tight text-gray-400">GitHub Tracker</div>
        </div>
      </div>

      <div className="px-2.5">
        <button
          type="button"
          onClick={() => onSelect('')}
          className={`flex w-full items-center gap-2 rounded-xl px-3 py-2.5 text-left text-[13px] transition-colors ${
            selectedRepo === ''
              ? 'bg-[#F3F4F6] font-semibold text-[#111827]'
              : 'font-medium text-gray-600 hover:bg-gray-50'
          }`}
        >
          <Layers className="h-4 w-4 shrink-0" />
          <span className="truncate">全部倉庫（總覽）</span>
        </button>
      </div>

      <div className="mt-4 flex min-h-0 flex-1 flex-col">
        <div className="px-4 pb-1.5 text-[11px] font-medium text-gray-400">追蹤倉庫</div>
        <div className="min-h-0 flex-1 space-y-0.5 overflow-y-auto px-2.5 pb-3">
          {enabledRepos.map((repo) => {
            const active = selectedRepo.toLowerCase() === repo.fullName.toLowerCase();
            return (
              <button
                key={repo.fullName}
                type="button"
                onClick={() => onSelect(repo.fullName)}
                className={`flex w-full items-start gap-2.5 rounded-xl px-3 py-2 text-left transition-colors ${
                  active ? 'bg-[#F3F4F6]' : 'hover:bg-gray-50'
                }`}
              >
                <span
                  className="mt-[5px] h-2 w-2 shrink-0 rounded-full"
                  style={{backgroundColor: repo.colorTag || DEFAULT_REPO_COLOR}}
                />
                <span className="min-w-0 flex-1">
                  <span
                    className={`block truncate text-[13px] leading-tight ${
                      active ? 'font-semibold text-[#111827]' : 'font-medium text-[#111827]'
                    }`}
                  >
                    {repo.name}
                  </span>
                  <span className="mt-1 block text-[11px] leading-tight text-gray-400 tabular-nums">
                    {repo.openPrs} PR · {repo.openIssues} Issue
                  </span>
                </span>
              </button>
            );
          })}
          {enabledRepos.length === 0 && (
            <div className="px-3 py-2 text-xs text-gray-400">暫無啟用倉庫</div>
          )}
        </div>
        <div className="px-4 pb-2 text-[11px] text-gray-400 tabular-nums">
          {enabledRepos.length} 個倉庫 · {totalOpenPrs} PR · {totalOpenIssues} Issue
        </div>
      </div>

      <div className="space-y-2 border-t border-[#E5E7EB] p-3">
        {syncing && (
          <div className="space-y-1.5">
            <div className="truncate text-[11px] text-gray-500">
              {progress?.message || '正在同步…'}
            </div>
            <div className="h-1 overflow-hidden rounded-full bg-gray-100">
              <div
                className={`h-full rounded-full bg-[#2E7D32] transition-all duration-300 ${
                  pct === null ? 'w-1/3 animate-pulse' : ''
                }`}
                style={pct === null ? undefined : {width: `${Math.max(pct, 6)}%`}}
              />
            </div>
          </div>
        )}
        <div className="text-[11px] text-gray-400 tabular-nums">
          上次同步：{lastSyncedAt ? formatDateTime(lastSyncedAt) : '尚未同步'}
        </div>
        <button
          type="button"
          onClick={onSync}
          disabled={syncing}
          className="flex w-full items-center justify-center gap-2 rounded-xl border border-[#E5E7EB] bg-white py-2 text-[13px] font-medium text-[#111827] transition-colors hover:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-60"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${syncing ? 'animate-spin' : ''}`} />
          {syncing ? '同步中…' : '立即同步'}
        </button>
        <button
          type="button"
          onClick={onManage}
          className="flex w-full items-center justify-center gap-2 rounded-xl py-2 text-[13px] text-gray-600 transition-colors hover:bg-gray-50"
        >
          <Settings2 className="h-3.5 w-3.5" />
          倉庫管理
        </button>
      </div>
    </aside>
  );
}
