import {useEffect, useState} from 'react';
import {Plus, Trash2, X} from 'lucide-react';
import type {Repo} from '../types';
import {api} from '../api';
import {DEFAULT_REPO_COLOR} from '../utils';

interface RepoManagerModalProps {
  open: boolean;
  onClose: () => void;
  repos: Repo[];
  configPath: string;
  dbPath: string;
  onChanged: () => void;
}

function errText(err: unknown): string {
  if (err instanceof Error) return err.message;
  return String(err ?? '操作失败');
}

export default function RepoManagerModal({
  open,
  onClose,
  repos,
  configPath,
  dbPath,
  onChanged
}: RepoManagerModalProps) {
  const [input, setInput] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, onClose]);

  useEffect(() => {
    if (open) setError(null);
  }, [open]);

  if (!open) return null;

  async function handleAdd() {
    const value = input.trim();
    if (!value || busy) return;
    setBusy(true);
    setError(null);
    try {
      await api.AddRepo(value);
      setInput('');
      onChanged();
    } catch (err) {
      setError(errText(err));
    } finally {
      setBusy(false);
    }
  }

  async function handleToggle(repo: Repo) {
    setError(null);
    try {
      await api.SetRepoEnabled(repo.fullName, !repo.enabled);
      onChanged();
    } catch (err) {
      setError(errText(err));
    }
  }

  async function handleRemove(repo: Repo) {
    if (!window.confirm(`移除追踪仓库 ${repo.fullName}？已有历史记录会保留。`)) return;
    setError(null);
    try {
      await api.RemoveRepo(repo.fullName);
      onChanged();
    } catch (err) {
      setError(errText(err));
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/25 p-6"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div className="flex max-h-[82vh] w-full max-w-[540px] flex-col overflow-hidden rounded-2xl border border-[#E5E7EB] bg-white">
        <div className="flex items-center justify-between border-b border-[#E5E7EB] px-5 py-4">
          <div>
            <div className="text-[15px] font-semibold text-[#111827]">仓库管理</div>
            <div className="mt-0.5 text-[11px] text-gray-400">
              新增、启用或移除追踪的 GitHub 仓库
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="关闭"
            className="flex h-8 w-8 items-center justify-center rounded-lg text-gray-400 transition-colors hover:bg-gray-50 hover:text-gray-600"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="flex items-center gap-2 border-b border-[#E5E7EB] px-5 py-3.5">
          <input
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') void handleAdd();
            }}
            placeholder="owner/repo 或 https://github.com/owner/repo"
            className="min-w-0 flex-1 rounded-xl border border-[#E5E7EB] bg-white px-3 py-2 text-[13px] text-[#111827] outline-none transition-colors placeholder:text-gray-400 focus:border-[#9CA3AF]"
          />
          <button
            type="button"
            onClick={() => void handleAdd()}
            disabled={busy || !input.trim()}
            className="flex shrink-0 items-center gap-1.5 rounded-xl bg-[#111827] px-3.5 py-2 text-[13px] font-medium text-white transition-opacity hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-40"
          >
            <Plus className="h-3.5 w-3.5" />
            新增
          </button>
        </div>

        {error && (
          <div className="border-b border-[#FEE2E2] bg-[#FEF2F2] px-5 py-2.5 text-xs text-[#B91C1C]">
            {error}
          </div>
        )}

        <div className="min-h-0 flex-1 overflow-y-auto px-5 py-2">
          {repos.length === 0 && (
            <div className="py-8 text-center text-sm text-gray-400">
              暂无追踪仓库，请在上方输入 owner/repo 新增
            </div>
          )}
          {repos.map((repo) => (
            <div
              key={repo.fullName}
              className="flex items-center justify-between gap-3 border-b border-[#F1F3F5] py-3 last:border-b-0"
            >
              <div className="flex min-w-0 items-center gap-2.5">
                <span
                  className={`h-2 w-2 shrink-0 rounded-full ${repo.enabled ? '' : 'opacity-30'}`}
                  style={{backgroundColor: repo.colorTag || DEFAULT_REPO_COLOR}}
                />
                <div className="min-w-0">
                  <div
                    className={`truncate text-[13px] font-medium ${
                      repo.enabled ? 'text-[#111827]' : 'text-gray-400'
                    }`}
                  >
                    {repo.fullName}
                  </div>
                  <div className="mt-0.5 text-[11px] text-gray-400 tabular-nums">
                    {repo.openPrs} PR · {repo.openIssues} Issue
                    {!repo.enabled && ' · 已停用'}
                  </div>
                </div>
              </div>
              <div className="flex shrink-0 items-center gap-2">
                <button
                  type="button"
                  role="switch"
                  aria-checked={repo.enabled}
                  aria-label={`${repo.enabled ? '停用' : '启用'} ${repo.fullName}`}
                  onClick={() => void handleToggle(repo)}
                  className={`relative h-5 w-9 rounded-full transition-colors ${
                    repo.enabled ? 'bg-[#2E7D32]' : 'bg-gray-200'
                  }`}
                >
                  <span
                    className={`absolute top-0.5 h-4 w-4 rounded-full bg-white transition-transform ${
                      repo.enabled ? 'translate-x-[18px]' : 'translate-x-0.5'
                    }`}
                  />
                </button>
                <button
                  type="button"
                  aria-label={`移除 ${repo.fullName}`}
                  title="移除仓库"
                  onClick={() => void handleRemove(repo)}
                  className="flex h-8 w-8 items-center justify-center rounded-lg text-gray-400 transition-colors hover:bg-[#FEF2F2] hover:text-[#DC2626]"
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
          ))}
        </div>

        <div className="space-y-1 border-t border-[#E5E7EB] bg-[#F9FAFB] px-5 py-3 text-[11px] text-gray-400">
          <div className="truncate" title={configPath}>
            配置文件：{configPath || '未设置'}
          </div>
          <div className="truncate" title={dbPath}>
            本地数据库：{dbPath || '未初始化'}
          </div>
        </div>
      </div>
    </div>
  );
}
