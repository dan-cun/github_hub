import {useMemo, useState} from 'react';
import type {MouseEvent} from 'react';
import type {Dimension, HeatmapData, HeatmapDay} from '../types';
import {HEAT_COLORS, heatCountFor, levelForCount, toDateStr} from '../utils';

interface HeatmapCardProps {
  year: number;
  years: number[];
  onYearChange: (year: number) => void;
  dimension: Dimension;
  onDimensionChange: (dimension: Dimension) => void;
  data: HeatmapData | null;
  loading: boolean;
  lockedDate: string | null;
  onToggleDate: (date: string) => void;
}

interface Cell {
  date: string;
  inYear: boolean;
  day?: HeatmapDay;
}

interface Tip {
  text: string;
  x: number;
  y: number;
  below: boolean;
}

const DIMENSIONS: {key: Dimension; label: string}[] = [
  {key: 'all', label: '全部活動'},
  {key: 'commits', label: 'Commits'},
  {key: 'prIssue', label: 'PR & Issue'}
];

export default function HeatmapCard({
  year,
  years,
  onYearChange,
  dimension,
  onDimensionChange,
  data,
  loading,
  lockedDate,
  onToggleDate
}: HeatmapCardProps) {
  const [tip, setTip] = useState<Tip | null>(null);

  const layout = useMemo(() => {
    const jan1 = new Date(year, 0, 1);
    const startOffset = (jan1.getDay() + 6) % 7;
    const start = new Date(year, 0, 1 - startOffset);
    const dec31 = new Date(year, 11, 31);
    const endOffset = (dec31.getDay() + 6) % 7;
    const end = new Date(year, 11, 31 + (6 - endOffset));
    const totalDays = Math.round((end.getTime() - start.getTime()) / 86400000) + 1;
    const weeks = Math.round(totalDays / 7);

    const byDate = new Map<string, HeatmapDay>();
    data?.days.forEach((d) => byDate.set(d.date, d));

    const cells: Cell[] = [];
    for (let i = 0; i < totalDays; i++) {
      const d = new Date(start.getFullYear(), start.getMonth(), start.getDate() + i);
      const date = toDateStr(d);
      const inYear = d.getFullYear() === year;
      cells.push({date, inYear, day: inYear ? byDate.get(date) : undefined});
    }

    const monthCols: {month: number; col: number}[] = [];
    for (let m = 0; m < 12; m++) {
      const first = new Date(year, m, 1);
      const diff = Math.round((first.getTime() - start.getTime()) / 86400000);
      monthCols.push({month: m + 1, col: Math.floor(diff / 7)});
    }
    return {cells, weeks, monthCols};
  }, [year, data]);

  const stats = useMemo(() => {
    let total = 0;
    let activeDays = 0;
    (data?.days ?? []).forEach((d) => {
      const c = heatCountFor(d, dimension);
      total += c;
      if (c > 0) activeDays += 1;
    });
    return {total, activeDays};
  }, [data, dimension]);

  function showTip(e: MouseEvent<HTMLButtonElement>, date: string, count: number, lastTime?: string) {
    const rect = e.currentTarget.getBoundingClientRect();
    const last = count > 0 && lastTime ? ` · 最晚 ${lastTime}` : '';
    const text = `${date} · 共 ${count} 次${last}`;
    const x = Math.min(Math.max(rect.left + rect.width / 2, 120), window.innerWidth - 120);
    const below = rect.top < 72;
    setTip({text, x, y: below ? rect.bottom + 8 : rect.top - 8, below});
  }

  return (
    <section className="rounded-2xl border border-[#E5E7EB] bg-white p-5">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-4">
          {DIMENSIONS.map((d) => (
            <button
              key={d.key}
              type="button"
              onClick={() => onDimensionChange(d.key)}
              className={`text-[15px] leading-none transition-colors ${
                dimension === d.key
                  ? 'font-semibold text-[#111827]'
                  : 'font-medium text-[#9CA3AF] hover:text-gray-600'
              }`}
            >
              {d.label}
            </button>
          ))}
        </div>
        <div className="flex items-center gap-3">
          <div className="flex items-center gap-2 text-xs text-gray-500">
            <span>
              全年 <span className="font-semibold text-[#111827] tabular-nums">{stats.total}</span> 次
            </span>
            <span className="text-gray-300">·</span>
            <span>
              活躍 <span className="font-semibold text-[#111827] tabular-nums">{stats.activeDays}</span> 天
            </span>
          </div>
          <select
            value={year}
            onChange={(e) => onYearChange(Number(e.target.value))}
            className="rounded-lg border border-[#E5E7EB] bg-white px-2.5 py-1.5 text-sm text-[#111827] outline-none transition-colors focus:border-[#9CA3AF]"
          >
            {years.map((y) => (
              <option key={y} value={y}>
                {y}
              </option>
            ))}
          </select>
        </div>
      </div>

      {loading && !data ? (
        <div className="flex h-[140px] items-center justify-center text-sm text-gray-400">
          正在載入熱力圖…
        </div>
      ) : (
        <>
          <div
            className="grid gap-[4px]"
            style={{
              gridAutoFlow: 'column',
              gridTemplateRows: 'repeat(7, auto)',
              gridAutoColumns: 'minmax(0, 1fr)'
            }}
          >
            {layout.cells.map((c) => {
              if (!c.inYear) {
                return <div key={c.date} className="aspect-square w-full rounded-[3px] opacity-0" />;
              }
              const count = heatCountFor(c.day, dimension);
              const level = levelForCount(count);
              const locked = lockedDate === c.date;
              return (
                <button
                  key={c.date}
                  type="button"
                  aria-label={`${c.date} 共 ${count} 次`}
                  onClick={() => onToggleDate(c.date)}
                  onMouseEnter={(e) => showTip(e, c.date, count, c.day?.lastTime)}
                  onMouseLeave={() => setTip(null)}
                  className={`relative aspect-square w-full rounded-[3px] transition-transform duration-100 hover:z-10 hover:scale-125 focus:outline-none ${
                    locked ? 'z-10 outline outline-2 outline-offset-1 outline-[#111827]' : ''
                  }`}
                  style={{backgroundColor: HEAT_COLORS[level]}}
                />
              );
            })}
          </div>

          <div
            className="mt-1.5 grid gap-[4px]"
            style={{gridTemplateColumns: `repeat(${layout.weeks}, minmax(0, 1fr))`}}
          >
            {layout.monthCols.map((m) => (
              <span
                key={m.month}
                style={{gridColumn: m.col + 1, gridRow: 1}}
                className="justify-self-start whitespace-nowrap text-[11px] leading-none text-gray-400"
              >
                {m.month}月
              </span>
            ))}
          </div>
        </>
      )}

      {tip && (
        <div
          className="pointer-events-none fixed z-50 whitespace-nowrap rounded-lg bg-[#111827] px-2.5 py-1.5 text-xs text-white shadow-sm"
          style={{
            left: tip.x,
            top: tip.y,
            transform: tip.below ? 'translate(-50%, 0)' : 'translate(-50%, -100%)'
          }}
        >
          {tip.text}
        </div>
      )}
    </section>
  );
}
