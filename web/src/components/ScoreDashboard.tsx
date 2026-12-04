import type { CSSProperties } from 'react';
import { BarChart3, Cpu, Clock } from 'lucide-react';
import { analysisStore, useAnalysisStore } from '../store/useAnalysisStore';
import { ROLE_LABELS } from '../data/samples';
import type { RoleProfile } from '../types/ats';

const CATEGORY_META: Record<string, { label: string; color: string }> = {
  hard_skills: { label: 'Hard & Technical Skills', color: '#1d4ed8' },
  keywords: { label: 'Keyword Density & Alignment', color: '#0f766e' },
  action_verbs: { label: 'Action Verbs & Quantified Impact', color: '#059669' },
  formatting: { label: 'ATS Formatting & Hygiene', color: '#d97706' },
};

function getRingColor(score: number): string {
  if (score >= 85) return '#059669';
  if (score >= 70) return '#1d4ed8';
  if (score >= 55) return '#d97706';
  return '#dc2626';
}

function getGradeBadgeClass(score: number): string {
  if (score >= 85) return 'border-emerald-200 bg-emerald-50 text-emerald-800';
  if (score >= 70) return 'border-blue-200 bg-blue-50 text-blue-800';
  if (score >= 55) return 'border-amber-200 bg-amber-50 text-amber-800';
  return 'border-red-200 bg-red-50 text-red-800';
}

export function ScoreDashboard() {
  const { report, role, isLoading } = useAnalysisStore();

  if (!report) {
    return (
      <section
        aria-label="ATS Score Dashboard"
        className="flex flex-col items-center justify-center rounded-xl border border-dashed border-slate-300 bg-white px-6 py-10 text-center"
      >
        <BarChart3 className="mb-2.5 h-8 w-8 text-slate-400" aria-hidden="true" />
        <h2 className="text-sm font-semibold text-slate-900">No analysis run yet</h2>
        <p className="mt-1 max-w-md text-xs leading-relaxed text-slate-500">
          Upload a resume PDF/Word file or paste your text above, verify the target job
          description, and click <span className="font-semibold text-slate-800">Analyze ATS Match</span>.
        </p>
      </section>
    );
  }

  const roundedScore = Math.round(report.overallScore);
  const ringStyle = {
    '--value': roundedScore,
    '--fill-color': getRingColor(report.overallScore),
  } as CSSProperties;

  return (
    <section
      aria-label="ATS Score Dashboard"
      className="rounded-xl border border-slate-200 bg-white p-6"
    >
      <div className="flex flex-col gap-6 lg:flex-row lg:items-center lg:justify-between">
        {/* Overall Semantic Progress Ring */}
        <div className="flex flex-col items-center gap-5 sm:flex-row">
          <div className="progress-ring-wrapper shrink-0">
            <progress
              value={roundedScore}
              max={100}
              aria-label="Overall ATS Match Score"
              aria-valuetext={`${report.overallScore.toFixed(1)} out of 100, ${report.grade}`}
              className="progress-ring"
              style={ringStyle}
            />
            <div className="progress-ring-content" aria-hidden="true">
              <span className="text-3xl font-bold tracking-tight text-slate-900 tabular-nums">
                {report.overallScore.toFixed(1)}
              </span>
              <span className="text-[11px] font-semibold tracking-wider text-slate-500 uppercase">
                / 100
              </span>
            </div>
          </div>

          <div className="space-y-2 text-center sm:text-left">
            <span
              className={`inline-flex items-center rounded-md border px-2.5 py-0.5 text-xs font-semibold ${getGradeBadgeClass(report.overallScore)}`}
            >
              {report.grade}
            </span>
            <h2 className="text-lg font-bold text-slate-900">
              {ROLE_LABELS[report.role].label} Scoring Strategy
            </h2>
            <p className="text-xs text-slate-500">{ROLE_LABELS[report.role].summary}</p>
            <div className="flex flex-wrap items-center justify-center gap-4 pt-1 text-xs text-slate-600 sm:justify-start">
              <span className="inline-flex items-center gap-1.5">
                <Cpu className="h-3.5 w-3.5 text-slate-500" aria-hidden="true" />
                {report.ruleResults.length} concurrent Go rules
              </span>
              <span className="inline-flex items-center gap-1.5 tabular-nums">
                <Clock className="h-3.5 w-3.5 text-slate-500" aria-hidden="true" />
                {report.processingTimeMs} ms
              </span>
            </div>
          </div>
        </div>

        {/* Interactive Strategy Role Switcher */}
        <div className="flex flex-col gap-2 lg:items-end">
          <span className="text-xs font-semibold tracking-wide text-slate-500 uppercase">
            Compare Role Weighting
          </span>
          <div className="flex flex-wrap gap-1.5" role="group" aria-label="Role strategy switcher">
            {(Object.keys(ROLE_LABELS) as RoleProfile[]).map((key) => {
              const active = role === key;
              return (
                <button
                  key={key}
                  type="button"
                  disabled={isLoading}
                  aria-pressed={active}
                  onClick={() => void analysisStore.setRole(key, true)}
                  className={`rounded-lg border px-3 py-1.5 text-xs font-medium transition-colors focus-visible:ring-2 focus-visible:ring-blue-600 focus-visible:outline-none ${
                    active
                      ? 'border-slate-900 bg-slate-900 text-white'
                      : 'border-slate-300 bg-white text-slate-700 hover:bg-slate-100'
                  }`}
                >
                  {ROLE_LABELS[key].label}
                </button>
              );
            })}
          </div>
        </div>
      </div>

      {/* Category Breakdown Grid */}
      <div className="mt-6 grid grid-cols-1 gap-4 border-t border-slate-200 pt-6 md:grid-cols-2">
        {report.ruleResults.map((rule) => {
          const meta = CATEGORY_META[rule.category] ?? {
            label: rule.ruleName,
            color: '#1d4ed8',
          };
          const weightPct = Math.round(rule.weight * 100);
          return (
            <div
              key={rule.ruleName}
              className="rounded-lg border border-slate-200 bg-slate-50/70 p-4"
            >
              <div className="mb-2.5 flex items-start justify-between gap-2">
                <div>
                  <h3 className="text-sm font-semibold text-slate-900">{meta.label}</h3>
                  <p className="mt-0.5 text-xs text-slate-500">
                    Rule <code className="text-slate-700">{rule.ruleName}</code> • Weight{' '}
                    {weightPct}% • {rule.durationMs}ms
                  </p>
                </div>
                <div className="text-right tabular-nums">
                  <span className="text-base font-bold text-slate-900">
                    {rule.score.toFixed(1)}
                  </span>
                  <span className="text-xs text-slate-500"> / 100</span>
                  <p className="text-[11px] font-medium text-slate-500">
                    +{rule.weightedScore.toFixed(1)} pts
                  </p>
                </div>
              </div>

              <progress
                value={Math.round(rule.score)}
                max={100}
                aria-label={`${meta.label} score`}
                aria-valuetext={`${rule.score.toFixed(1)} out of 100`}
                className="category-bar"
                style={{ '--progress-bar-fill': meta.color } as CSSProperties}
              />

              {rule.suggestions && rule.suggestions.length > 0 && (
                <p className="mt-2.5 text-xs leading-relaxed text-slate-600">
                  {rule.suggestions[0]}
                </p>
              )}
            </div>
          );
        })}
      </div>
    </section>
  );
}
