import { useEffect, useRef, useState } from 'react';
import { Check, Copy, Download, FileJson, ListChecks } from 'lucide-react';
import { analysisStore, useAnalysisStore } from '../store/useAnalysisStore';

const PRIORITY_STYLES: Record<string, string> = {
  high: 'border-red-200 bg-red-50 text-red-700',
  medium: 'border-amber-200 bg-amber-50 text-amber-800',
  low: 'border-slate-200 bg-slate-100 text-slate-700',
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
      className="rounded-xl border border-slate-200 bg-white p-6"
    >
      <div className="flex flex-wrap items-center justify-between gap-4 border-b border-slate-200 pb-4">
        <div>
          <h2 className="flex items-center gap-2 text-sm font-semibold text-slate-900">
            <ListChecks className="h-4.5 w-4.5 text-slate-600" aria-hidden="true" />
            Actionable Rewrite Checklist
          </h2>
          <p className="mt-0.5 text-xs text-slate-500 tabular-nums">
            {completedCount} of {report.checklist.length} action item(s) completed
          </p>
        </div>

        {/* Copy & Export Toolbar */}
        <div className="flex flex-wrap items-center gap-2">
          <div className="relative inline-flex items-center gap-2">
            <button
              type="button"
              onClick={() => void handleCopyMarkdown()}
              aria-label="Copy rewrite checklist as Markdown"
              className="inline-flex min-h-[34px] items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-100 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
            >
              {copyState === 'copied' ? (
                <Check className="h-3.5 w-3.5 text-emerald-600" aria-hidden="true" />
              ) : (
                <Copy className="h-3.5 w-3.5 text-slate-500" aria-hidden="true" />
              )}
              <span>
                {copyState === 'copied'
                  ? 'Copied'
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
            className="inline-flex min-h-[34px] items-center gap-1.5 rounded-lg border border-slate-900 bg-slate-900 px-3 py-1.5 text-xs font-medium text-white transition-colors hover:bg-slate-800 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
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
            className="inline-flex min-h-[34px] items-center gap-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition-colors hover:bg-slate-100 focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none"
          >
            <FileJson className="h-3.5 w-3.5 text-slate-500" aria-hidden="true" />
            Download .json
          </button>
        </div>
      </div>

      <ul className="mt-4 divide-y divide-slate-200 rounded-lg border border-slate-200">
        {report.checklist.map((item) => {
          const checked = Boolean(completedChecklistIds[item.id]);
          const badgeStyle = PRIORITY_STYLES[item.priority] ?? PRIORITY_STYLES.low;
          return (
            <li
              key={item.id}
              className={`p-3.5 transition-colors ${
                checked ? 'bg-slate-50 opacity-75' : 'bg-white hover:bg-slate-50/60'
              }`}
            >
              <label className="flex cursor-pointer items-start gap-3">
                <input
                  type="checkbox"
                  checked={checked}
                  onChange={() => analysisStore.toggleChecklistItem(item.id)}
                  className="mt-0.5 h-4 w-4 rounded border-slate-300 text-blue-600 focus:ring-2 focus:ring-blue-600"
                />
                <div className="min-w-0 flex-1 space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span
                      className={`rounded border px-1.5 py-0.5 text-[10px] font-semibold uppercase ${badgeStyle}`}
                    >
                      {item.priority}
                    </span>
                    <span
                      className={`text-sm font-medium ${
                        checked ? 'line-through text-slate-500' : 'text-slate-900'
                      }`}
                    >
                      {item.title}
                    </span>
                  </div>
                  <p className="text-xs leading-relaxed text-slate-600">{item.description}</p>
                </div>
              </label>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
