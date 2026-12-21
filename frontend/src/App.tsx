import {useCallback, useEffect, useMemo, useRef, useState} from 'react';
import {Activity, AlertCircle, CheckCircle2, X} from 'lucide-react';
import {api} from './api';
import type {
  Bootstrap,
  ContributorRanking,
  DailyRecord,
  Dimension,
  HeatmapData,
  ProjectItem,
  Repo,
  SyncProgress,
  SyncStatus,
  TrackedItem
} from './types';
import {formatDateTime} from './utils';
import {EventsOn} from '../wailsjs/runtime/runtime';
import Sidebar from './components/Sidebar';
import HeatmapCard from './components/HeatmapCard';
import DailyRecordView from './components/DailyRecordView';
import TaskTrackView from './components/TaskTrackView';
import ContributorRankView from './components/ContributorRankView';
import RepoManagerModal from './components/RepoManagerModal';
import ScopeBanner from './components/ScopeBanner';

const CURRENT_YEAR = new Date().getFullYear();

function errText(err: unknown): string {
  if (err instanceof Error) return err.message;
  return String(err ?? '操作失敗');
}

type BottomTab = 'daily' | 'tasks' | 'contributors';

export default function App() {
  const [bootstrap, setBootstrap] = useState<Bootstrap | null>(null);
  const [repos, setRepos] = useState<Repo[]>([]);
  const [selectedRepo, setSelectedRepo] = useState('');
  const [year, setYear] = useState(CURRENT_YEAR);
  const [dimension, setDimension] = useState<Dimension>('all');
  const [lockedDate, setLockedDate] = useState<string | null>(null);
  const [bottomTab, setBottomTab] = useState<BottomTab>('daily');
  const [modalOpen, setModalOpen] = useState(false);

  const [heatmap, setHeatmap] = useState<HeatmapData | null>(null);
  const [heatLoading, setHeatLoading] = useState(true);
  const [days, setDays] = useState<{date: string; record: DailyRecord}[]>([]);
  const [dailyLoading, setDailyLoading] = useState(true);
  const [prItems, setPrItems] = useState<TrackedItem[]>([]);
  const [issueItems, setIssueItems] = useState<TrackedItem[]>([]);
  const [projectItems, setProjectItems] = useState<ProjectItem[]>([]);
  const [tasksLoading, setTasksLoading] = useState(true);
  const [contributors, setContributors] = useState<ContributorRanking | null>(null);
  const [contributorsLoading, setContributorsLoading] = useState(false);

  const [syncStatus, setSyncStatus] = useState<SyncStatus | null>(null);
  const [syncing, setSyncing] = useState(false);
  const [progress, setProgress] = useState<SyncProgress | null>(null);
  const [syncError, setSyncError] = useState<string | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [toast, setToast] = useState<{kind: 'success' | 'error'; text: string} | null>(null);
  const [dataVersion, setDataVersion] = useState(0);

  const wasSyncingRef = useRef(false);
  const heatKeyRef = useRef('');
  const dailyRepoRef = useRef(selectedRepo);
  const tasksRepoRef = useRef(selectedRepo);
  const contributorsRepoRef = useRef(selectedRepo);

  const refreshBootstrap = useCallback(async () => {
    try {
      const b = await api.GetBootstrap();
      setBootstrap(b);
      setRepos(b.repos ?? []);
      setLoadError(null);
      setSelectedRepo((prev) => {
        if (!prev) return '';
        const found = (b.repos ?? []).find(
          (r) => r.fullName.toLowerCase() === prev.toLowerCase()
        );
        return found && found.enabled ? found.fullName : '';
      });
    } catch (err) {
      setLoadError(errText(err));
    }
  }, []);

  useEffect(() => {
    let cancelled = false;
    api
      .GetBootstrap()
      .then((b) => {
        if (cancelled) return;
        setBootstrap(b);
        setRepos(b.repos ?? []);
        setLoadError(null);
      })
      .catch((err) => {
        if (!cancelled) setLoadError(errText(err));
      });
    api
      .GetSyncStatus()
      .then((s) => {
        if (cancelled) return;
        setSyncStatus(s);
        setSyncing(s.syncing);
        wasSyncingRef.current = s.syncing;
      })
      .catch(() => {});
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    const offProgress = EventsOn('sync:progress', (payload: SyncProgress) => {
      if (!payload) return;
      wasSyncingRef.current = true;
      setSyncing(true);
      setProgress(payload);
      if (payload.error) setSyncError(payload.error);
    });
    const offDone = EventsOn('sync:done', (payload: any) => {
      wasSyncingRef.current = false;
      setSyncing(false);
      setProgress(null);
      if (payload && payload.error) {
        setSyncError(String(payload.error));
      } else {
        setSyncError(null);
        const s = payload?.summary ?? payload;
        if (s && typeof s.commits === 'number') {
          const warn =
            Array.isArray(s.warnings) && s.warnings.length > 0
              ? ` · ${s.warnings.length} 條警告`
              : '';
          setToast({
            kind: 'success',
            text: `同步完成：${s.commits} commits · ${s.prs} PR · ${s.issues} Issue · ${
              s.contributors ?? 0
            } 條貢獻者記錄 · ${((s.durationMs ?? 0) / 1000).toFixed(1)}s${warn}`
          });
        }
      }
      setDataVersion((v) => v + 1);
      void refreshBootstrap();
    });
    const offRepos = EventsOn('repos:changed', () => {
      void refreshBootstrap();
    });
    return () => {
      offProgress?.();
      offDone?.();
      offRepos?.();
    };
  }, [refreshBootstrap]);

  useEffect(() => {
    const timer = window.setInterval(async () => {
      try {
        const s = await api.GetSyncStatus();
        const was = wasSyncingRef.current;
        wasSyncingRef.current = s.syncing;
        setSyncStatus(s);
        setSyncing(s.syncing);
        if (was && !s.syncing) {
          setDataVersion((v) => v + 1);
          void refreshBootstrap();
        }
      } catch {
        // transient status query failure; next tick retries
      }
    }, 3000);
    return () => window.clearInterval(timer);
  }, [refreshBootstrap]);

  useEffect(() => {
    if (!toast) return;
    const t = window.setTimeout(() => setToast(null), 4200);
    return () => window.clearTimeout(t);
  }, [toast]);

  useEffect(() => {
    let cancelled = false;
    const key = `${year}|${selectedRepo}`;
    if (heatKeyRef.current !== key) {
      heatKeyRef.current = key;
      setHeatmap(null);
    }
    setHeatLoading(true);
    api
      .GetHeatmap(year, selectedRepo)
      .then((d) => {
        if (!cancelled) setHeatmap(d);
      })
      .catch(() => {
        if (!cancelled) setHeatmap(null);
      })
      .finally(() => {
        if (!cancelled) setHeatLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [year, selectedRepo, dataVersion]);

  useEffect(() => {
    let cancelled = false;
    if (dailyRepoRef.current !== selectedRepo) {
      dailyRepoRef.current = selectedRepo;
      setDays([]);
    }
    setDailyLoading(true);
    async function load() {
      try {
        if (lockedDate) {
          const rec = await api.GetDailyRecord(lockedDate, selectedRepo);
          if (!cancelled) setDays(rec ? [{date: lockedDate, record: rec}] : []);
        } else {
          const dates = await api.GetRecentDates(selectedRepo, 7);
          const recs = await Promise.all(
            (dates ?? []).map((d) => api.GetDailyRecord(d.date, selectedRepo))
          );
          if (!cancelled) {
            setDays(
              recs.map((record, i) => ({
                date: dates[i]?.date ?? record?.date ?? '',
                record
              }))
            );
          }
        }
      } catch {
        if (!cancelled) setDays([]);
      } finally {
        if (!cancelled) setDailyLoading(false);
      }
    }
    void load();
    return () => {
      cancelled = true;
    };
  }, [selectedRepo, lockedDate, dataVersion]);

  useEffect(() => {
    let cancelled = false;
    if (tasksRepoRef.current !== selectedRepo) {
      tasksRepoRef.current = selectedRepo;
      setPrItems([]);
      setIssueItems([]);
      setProjectItems([]);
    }
    setTasksLoading(true);
    Promise.all([
      api.GetTrackedItems(selectedRepo, 'pr'),
      api.GetTrackedItems(selectedRepo, 'issue'),
      api.GetProjectItems()
    ])
      .then(([prs, issues, projects]) => {
        if (cancelled) return;
        setPrItems(prs ?? []);
        setIssueItems(issues ?? []);
        const all = projects ?? [];
        const filtered = selectedRepo
          ? all.filter((p) => p.repoFullName.toLowerCase() === selectedRepo.toLowerCase())
          : all;
        setProjectItems(filtered);
      })
      .catch(() => {
        if (!cancelled) {
          setPrItems([]);
          setIssueItems([]);
          setProjectItems([]);
        }
      })
      .finally(() => {
        if (!cancelled) setTasksLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [selectedRepo, dataVersion]);

  useEffect(() => {
    if (bottomTab !== 'contributors') return;
    let cancelled = false;
    if (contributorsRepoRef.current !== selectedRepo) {
      contributorsRepoRef.current = selectedRepo;
      setContributors(null);
    }
    setContributorsLoading(true);
    api
      .GetContributorRanking(selectedRepo)
      .then((r) => {
        if (!cancelled) setContributors(r);
      })
      .catch(() => {
        if (!cancelled) setContributors(null);
      })
      .finally(() => {
        if (!cancelled) setContributorsLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [bottomTab, selectedRepo, dataVersion]);

  const repoColors = useMemo(() => {
    const map: Record<string, string> = {};
    repos.forEach((r) => {
      map[r.fullName.toLowerCase()] = r.colorTag;
    });
    return map;
  }, [repos]);

  const years = useMemo(() => [CURRENT_YEAR, CURRENT_YEAR - 1], []);
  const lastSyncedAt = bootstrap?.lastSyncedAt || syncStatus?.lastSyncedAt || '';
  const projectScopeMissing = Boolean(
    bootstrap?.projectScopeMissing || syncStatus?.projectScopeMissing
  );
  const enabledCount = repos.filter((r) => r.enabled).length;

  function handleSelectRepo(repo: string) {
    if (repo.toLowerCase() === selectedRepo.toLowerCase()) return;
    setSelectedRepo(repo);
  }

  function handleYearChange(y: number) {
    if (y === year) return;
    setYear(y);
  }

  function handleToggleDate(date: string) {
    setLockedDate((prev) => (prev === date ? null : date));
  }

  function handleOpen(url: string) {
    void api.OpenURL(url).catch((err) => {
      setToast({kind: 'error', text: `開啟連結失敗：${errText(err)}`});
    });
  }

  async function handleSync() {
    if (syncing) return;
    setSyncError(null);
    setSyncing(true);
    wasSyncingRef.current = true;
    setProgress({phase: 'start', message: '準備同步…', current: 0, total: 0, done: false});
    try {
      await api.SyncNow();
    } catch (err) {
      wasSyncingRef.current = false;
      setSyncing(false);
      setProgress(null);
      setSyncError(errText(err));
    }
  }

  if (!bootstrap && !loadError) {
    return (
      <div className="flex h-screen items-center justify-center bg-[#F9FAFB] text-sm text-gray-400">
        <Activity className="mr-2 h-4 w-4 animate-pulse" />
        正在載入…
      </div>
    );
  }

  return (
    <div className="flex h-screen overflow-hidden bg-[#F9FAFB] text-[#111827]">
      <Sidebar
        repos={repos}
        selectedRepo={selectedRepo}
        onSelect={handleSelectRepo}
        syncing={syncing}
        progress={progress}
        lastSyncedAt={lastSyncedAt}
        onSync={() => void handleSync()}
        onManage={() => setModalOpen(true)}
      />

      <main className="min-w-0 flex-1 overflow-y-auto">
        <div className="mx-auto max-w-[1240px] space-y-5 px-7 py-6">
          <header className="flex flex-wrap items-end justify-between gap-3">
            <div className="min-w-0">
              <h1 className="truncate text-[20px] font-semibold leading-tight text-[#111827]">
                {selectedRepo || '全部倉庫'}
              </h1>
              <p className="mt-1 text-xs text-gray-400">
                {selectedRepo
                  ? '單倉庫視角 · 熱力圖與活動記錄已依倉庫過濾'
                  : `跨倉庫總覽 · 彙總 ${enabledCount} 個已啟用倉庫的貢獻記錄`}
              </p>
            </div>
            {bootstrap?.auth?.authenticated && (
              <div className="flex items-center gap-2 text-xs text-gray-500">
                <span className="h-1.5 w-1.5 rounded-full bg-[#5BB974]" />
                <span>@{bootstrap.auth.account}</span>
                {lastSyncedAt && (
                  <>
                    <span className="text-gray-300">·</span>
                    <span className="tabular-nums">更新於 {formatDateTime(lastSyncedAt)}</span>
                  </>
                )}
              </div>
            )}
          </header>

          {loadError && (
            <div className="flex items-center gap-2 rounded-2xl border border-[#FECACA] bg-[#FEF2F2] px-4 py-3 text-sm text-[#B91C1C]">
              <AlertCircle className="h-4 w-4 shrink-0" />
              <span className="min-w-0">載入失敗：{loadError}</span>
              <button
                type="button"
                onClick={() => setLoadError(null)}
                aria-label="關閉"
                className="ml-auto rounded-md p-1 text-[#B91C1C]/70 hover:bg-white/60 hover:text-[#B91C1C]"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            </div>
          )}

          {syncError && (
            <div className="flex items-center gap-2 rounded-2xl border border-[#FECACA] bg-[#FEF2F2] px-4 py-3 text-sm text-[#B91C1C]">
              <AlertCircle className="h-4 w-4 shrink-0" />
              <span className="min-w-0 break-words">同步失敗：{syncError}</span>
              <button
                type="button"
                onClick={() => setSyncError(null)}
                aria-label="關閉"
                className="ml-auto shrink-0 rounded-md p-1 text-[#B91C1C]/70 hover:bg-white/60 hover:text-[#B91C1C]"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            </div>
          )}

          <ScopeBanner auth={bootstrap?.auth} projectScopeMissing={projectScopeMissing} />

          <HeatmapCard
            year={year}
            years={years}
            onYearChange={handleYearChange}
            dimension={dimension}
            onDimensionChange={setDimension}
            data={heatmap}
            loading={heatLoading}
            lockedDate={lockedDate}
            onToggleDate={handleToggleDate}
          />

          <section className="rounded-2xl border border-[#E5E7EB] bg-white p-5">
            <div className="mb-4 flex items-center gap-5 border-b border-[#F1F3F5]">
              {(
                [
                  {key: 'daily', label: '每日記錄回溯'},
                  {key: 'tasks', label: '任務進展追蹤'},
                  {key: 'contributors', label: '貢獻者排名'}
                ] as const
              ).map((t) => (
                <button
                  key={t.key}
                  type="button"
                  onClick={() => setBottomTab(t.key)}
                  className={`-mb-px border-b-2 pb-2.5 text-[15px] leading-none transition-colors ${
                    bottomTab === t.key
                      ? 'border-[#111827] font-semibold text-[#111827]'
                      : 'border-transparent font-medium text-[#9CA3AF] hover:text-gray-600'
                  }`}
                >
                  {t.label}
                </button>
              ))}
            </div>

            {bottomTab === 'daily' ? (
              <DailyRecordView
                days={days}
                lockedDate={lockedDate}
                dimension={dimension}
                loading={dailyLoading}
                repoColors={repoColors}
                onLock={(date) => setLockedDate(date)}
                onUnlock={() => setLockedDate(null)}
                onOpen={handleOpen}
              />
            ) : bottomTab === 'tasks' ? (
              <TaskTrackView
                prSections={bootstrap?.prSections ?? []}
                issuesSections={bootstrap?.issuesSections ?? []}
                prItems={prItems}
                issueItems={issueItems}
                projectItems={projectItems}
                projectScopeMissing={projectScopeMissing}
                loading={tasksLoading}
                onOpen={handleOpen}
              />
            ) : (
              <ContributorRankView
                ranking={contributors}
                loading={contributorsLoading}
                syncing={syncing}
                scopeRepo={selectedRepo}
                repoColors={repoColors}
                onOpen={handleOpen}
                onSync={() => void handleSync()}
              />
            )}
          </section>
        </div>
      </main>

      <RepoManagerModal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        repos={repos}
        configPath={bootstrap?.configPath ?? ''}
        dbPath={bootstrap?.dbPath ?? ''}
        onChanged={() => void refreshBootstrap()}
      />

      {toast && (
        <div className="fixed bottom-5 right-5 z-[60] flex max-w-[440px] items-center gap-2 rounded-xl border border-[#E5E7EB] bg-white px-4 py-2.5 text-[13px] text-[#111827] shadow-[0_4px_16px_rgba(0,0,0,0.06)]">
          {toast.kind === 'success' ? (
            <CheckCircle2 className="h-4 w-4 shrink-0 text-[#2E7D32]" />
          ) : (
            <AlertCircle className="h-4 w-4 shrink-0 text-[#DC2626]" />
          )}
          <span className="min-w-0 break-words">{toast.text}</span>
        </div>
      )}
    </div>
  );
}
