import type {Dimension} from './types';
import {api} from './api';

export const HEAT_COLORS = ['#EBEDF0', '#E6F4EA', '#A8DAB5', '#5BB974', '#2E7D32'];

export const DEFAULT_REPO_COLOR = '#5BB974';

export const WEEKDAYS = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'];

export function toDateStr(d: Date): string {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

export function weekdayLabel(dateStr: string): string {
  const [y, m, d] = dateStr.split('-').map(Number);
  if (!y || !m || !d) return '';
  return WEEKDAYS[(new Date(y, m - 1, d).getDay() + 6) % 7];
}

export function formatTime(iso: string): string {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`;
}

export function formatDateTime(iso: string): string {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return `${d.getMonth() + 1}-${String(d.getDate()).padStart(2, '0')} ${formatTime(iso)}`;
}

export function relativeTime(iso: string): string {
  if (!iso) return '';
  const d = new Date(iso);
  const diff = Date.now() - d.getTime();
  if (Number.isNaN(diff)) return '';
  const min = Math.floor(diff / 60000);
  if (min < 1) return '刚刚';
  if (min < 60) return `${min} 分钟前`;
  const hours = Math.floor(min / 60);
  if (hours < 24) return `${hours} 小时前`;
  const days = Math.floor(hours / 24);
  if (days < 30) return `${days} 天前`;
  if (days < 365) return `${Math.floor(days / 30)} 个月前`;
  return `${Math.floor(days / 365)} 年前`;
}

export function shortRepo(fullName: string): string {
  const idx = fullName.indexOf('/');
  return idx >= 0 ? fullName.slice(idx + 1) : fullName;
}

export function levelForCount(count: number): number {
  if (count <= 0) return 0;
  if (count === 1) return 1;
  if (count <= 3) return 2;
  if (count <= 6) return 3;
  return 4;
}

export function heatCountFor(
  day: {count: number; commits: number; prIssue: number} | undefined,
  dimension: Dimension
): number {
  if (!day) return 0;
  if (dimension === 'commits') return day.commits;
  if (dimension === 'prIssue') return day.prIssue;
  return day.count;
}

export function activityMeta(type: string): {label: string; className: string} {
  switch (type) {
    case 'commit':
      return {label: 'Commit', className: 'bg-[#E6F4EA] text-[#2E7D32]'};
    case 'pr_opened':
    case 'pr_merged':
      return {label: 'PR', className: 'bg-[#EEF2FF] text-[#4338CA]'};
    case 'issue_opened':
    case 'issue_closed':
      return {label: 'Issue', className: 'bg-[#FEF3C7] text-[#B45309]'};
    case 'review':
      return {label: 'Review', className: 'bg-[#F3E8FF] text-[#7E22CE]'};
    default:
      return {label: type, className: 'bg-gray-100 text-gray-600'};
  }
}

export function timeRange(first: string, last: string): string {
  if (!first) return last;
  if (!last || first === last) return first;
  return `${first} ~ ${last}`;
}

export async function copyToClipboard(text: string): Promise<void> {
  try {
    await api.CopyText(text);
  } catch {
    await navigator.clipboard?.writeText(text);
  }
}
