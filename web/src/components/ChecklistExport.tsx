import { useEffect, useRef, useState } from 'react';
import { Check, Copy, Download, FileJson, ListChecks } from 'lucide-react';
import { analysisStore, useAnalysisStore } from '../store/useAnalysisStore';

const PRIORITY_STYLES: Record<string, string> = {
  high: 'border-rose-500/30 bg-rose-500/15 text-rose-200',
  medium: 'border-amber-500/30 bg-amber-500/15 text-amber-200',
  low: 'border-sky-500/30 bg-sky-500/15 text-sky-200',
};

function downloadFile(filename: string, content: string, mimeType: string) {
  const blob = new Blob([content], { type: mimeType });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}

export function ChecklistExport() {
  const { report, completedChecklistIds } = useAnalysisStore();
  const [copyState, setCopyState] = useState<'idle' | 'copied' | 'failed'>('idle');
  const [liveMessage, setLiveMessage] = useState('');
  const timerRef = useRef<number | null>(null);
  const lastAnnouncementRef = useRef('');

  useEffect(() => {
    return () => {
      if (timerRef.current !== null) {
        window.clearTimeout(timerRef.current);
      }
    };
  }, []);

  if (!report) {
    return null;
  }

  const completedCount = report.checklist.filter((item) => completedChecklistIds[item.id]).length;

  const handleCopyMarkdown = async () => {
    if (timerRef.current !== null) {
      window.clearTimeout(timerRef.current);
    }

    try {
      await navigator.clipboard.writeText(report.markdownReport);
      setCopyState('copied');
      let msg = 'Copied';
      if (msg === lastAnnouncementRef.current) {
        msg += '\u00A0';
      }
      lastAnnouncementRef.current = msg;
      setLiveMessage(msg);
    } catch {
      setCopyState('failed');
      let msg = 'Copy failed';
      if (msg === lastAnnouncementRef.current) {
        msg += '\u00A0';
      }
      lastAnnouncementRef.current = msg;
      setLiveMessage(msg);
    }

    timerRef.current = window.setTimeout(() => {
      setCopyState('idle');
      setLiveMessage('');
    }, 2200);
  };

  return (
    <section
      aria-label="Actionable Rewrite Checklist and Export"
      className="rounded-2xl border border-slate-800 bg-slate-900/70 p-6 shadow-xl"
    >
      <div className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-800 pb-4">
        <div>
          <h2 className="flex items-center gap-2 text-base font-semibold text-white">
            <ListChecks className="h-5 w-5 text-indigo-400" aria-hidden="true" />
            Actionable Rewrite Checklist
          </h2>
          <p className="mt-0.5 text-xs text-slate-400">
            {completedCount} of {report.checklist.length} action item(s) checked off
          </p>
        </div>

        {/* Copy & Export Toolbar */}
        <div className="flex flex-wrap items-center gap-2">
          <div className="relative inline-flex items-center gap-2">
            <button
              type="button"
              onClick={() => void handleCopyMarkdown()}
              aria-label="Copy rewrite checklist as Markdown"
              className="inline-flex min-h-[34px] items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-950 px-3 py-1.5 text-xs font-medium text-slate-200 transition hover:border-indigo-500/50 hover:text-white focus-visible:ring-2 focus-visible:ring-indigo-400 focus-visible:outline-none"
            >
              {copyState === 'copied' ? (
                <Check className="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
              ) : (
                <Copy className="h-3.5 w-3.5 text-slate-400" aria-hidden="true" />
              )}
              <span>
                {copyState === 'copied'
                  ? 'Copied!'
                  : copyState === 'failed'
                    ? 'Copy failed'
                    : 'Copy Checklist (.md)'}
              </span>
            </button>
            <span
              role="status"
              className={`visually-hidden transition-opacity ${
                liveMessage ? 'opacity-100' : 'opacity-0'
              }`}
            >
              {liveMessage}
            </span>
          </div>

          <button
            type="button"
            onClick={() =>
              downloadFile(
                `ats-checklist-${report.role.toLowerCase()}.md`,
                report.markdownReport,
                'text/markdown;charset=utf-8',
              )
            }
            className="inline-flex min-h-[34px] items-center gap-1.5 rounded-lg border border-indigo-500/30 bg-indigo-500/10 px-3 py-1.5 text-xs font-medium text-indigo-200 transition hover:bg-indigo-500/20 focus-visible:ring-2 focus-visible:ring-indigo-400 focus-visible:outline-none"
          >
            <Download className="h-3.5 w-3.5" aria-hidden="true" />
            Download .md
          </button>

          <button
            type="button"
            onClick={() =>
              downloadFile(
                `ats-report-${report.role.toLowerCase()}.json`,
                JSON.stringify(report, null, 2),
                'application/json;charset=utf-8',
              )
            }
            className="inline-flex min-h-[34px] items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-950 px-3 py-1.5 text-xs font-medium text-slate-200 transition hover:border-slate-600 hover:text-white focus-visible:ring-2 focus-visible:ring-indigo-400 focus-visible:outline-none"
          >
            <FileJson className="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
            Download .json
          </button>
        </div>
      </div>

      <ul className="mt-4 space-y-2.5">
        {report.checklist.map((item) => {
          const checked = Boolean(completedChecklistIds[item.id]);
          const badgeStyle = PRIORITY_STYLES[item.priority] ?? PRIORITY_STYLES.low;
          return (
            <li
              key={item.id}
              className={`rounded-xl border p-3.5 transition ${
                checked
                  ? 'border-emerald-500/30 bg-emerald-500/5 opacity-75'
                  : 'border-slate-800 bg-slate-950/60'
              }`}
            >
              <label className="flex cursor-pointer items-start gap-3">
                <input
                  type="checkbox"
                  checked={checked}
                  onChange={() => analysisStore.toggleChecklistItem(item.id)}
                  className="mt-0.5 h-4 w-4 rounded border-slate-600 bg-slate-900 text-indigo-500 focus:ring-2 focus:ring-indigo-500"
                />
                <div className="min-w-0 flex-1 space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span
                      className={`rounded border px-1.5 py-0.5 text-[10px] font-bold uppercase ${badgeStyle}`}
                    >
                      {item.priority}
                    </span>
                    <span
                      className={`text-sm font-semibold ${
                        checked ? 'line-through text-slate-400' : 'text-slate-100'
                      }`}
                    >
                      {item.title}
                    </span>
                  </div>
                  <p className="text-xs leading-relaxed text-slate-400">{item.description}</p>
                </div>
              </label>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
