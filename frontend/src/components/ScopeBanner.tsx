import {useState} from 'react';
import {AlertTriangle, Check, Copy, LogIn} from 'lucide-react';
import type {AuthInfo} from '../types';
import {copyToClipboard} from '../utils';

const PROJECT_CMD = 'gh auth refresh -s read:project';
const LOGIN_CMD = 'gh auth login';

export default function ScopeBanner({
  auth,
  projectScopeMissing
}: {
  auth?: AuthInfo;
  projectScopeMissing: boolean;
}) {
  const [copied, setCopied] = useState<string | null>(null);

  async function copy(cmd: string) {
    await copyToClipboard(cmd);
    setCopied(cmd);
    window.setTimeout(() => setCopied((cur) => (cur === cmd ? null : cur)), 1600);
  }

  if (auth && !auth.authenticated) {
    return (
      <div className="flex flex-wrap items-center gap-3 rounded-2xl border border-[#FDE68A] bg-[#FFFBEB] px-4 py-3 text-sm text-[#92400E]">
        <LogIn className="h-4 w-4 shrink-0" />
        <span className="min-w-0">
          未偵測到 GitHub 登入{auth.error ? `：${auth.error}` : ''}，請先完成授權後同步資料。
        </span>
        <button
          type="button"
          onClick={() => copy(LOGIN_CMD)}
          className="ml-auto flex shrink-0 items-center gap-1.5 rounded-lg border border-[#FDE68A] bg-white/80 px-2.5 py-1 font-mono text-xs text-[#78350F] transition-colors hover:bg-white"
        >
          {LOGIN_CMD}
          {copied === LOGIN_CMD ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
        </button>
      </div>
    );
  }

  if (!projectScopeMissing) return null;

  return (
    <div className="flex flex-wrap items-center gap-3 rounded-2xl border border-[#FDE68A] bg-[#FFFBEB] px-4 py-3 text-sm text-[#92400E]">
      <AlertTriangle className="h-4 w-4 shrink-0" />
      <span className="min-w-0">
        缺少 <span className="font-medium">read:project</span> 權限，Projects v2 暫時無法使用；Commits / PR / Issue 同步不受影響。
      </span>
      <button
        type="button"
        onClick={() => copy(PROJECT_CMD)}
        className="ml-auto flex shrink-0 items-center gap-1.5 rounded-lg border border-[#FDE68A] bg-white/80 px-2.5 py-1 font-mono text-xs text-[#78350F] transition-colors hover:bg-white"
      >
        {PROJECT_CMD}
        {copied === PROJECT_CMD ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
      </button>
    </div>
  );
}
