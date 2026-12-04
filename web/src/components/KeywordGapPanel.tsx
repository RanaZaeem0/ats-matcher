import { CheckCircle2, XCircle, AlertTriangle, ShieldAlert } from 'lucide-react';
import { useAnalysisStore } from '../store/useAnalysisStore';

export function KeywordGapPanel() {
  const { report } = useAnalysisStore();

  if (!report) {
    return null;
  }

  return (
    <section
      aria-label="Keyword and Skill Gap Analysis"
      className="grid grid-cols-1 gap-5 lg:grid-cols-2"
    >
      {/* Hard Skills Panel */}
      <div className="rounded-xl border border-slate-200 bg-white p-5">
        <h2 className="text-sm font-semibold text-slate-900">Hard Skills Coverage</h2>
        <p className="mt-0.5 text-xs text-slate-500">
          Technical &amp; domain tools extracted from the Job Description vs. Resume.
        </p>

        <div className="mt-4 space-y-4">
          <div>
            <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wide text-emerald-700 uppercase">
              <CheckCircle2 className="h-3.5 w-3.5" aria-hidden="true" />
              Matched Skills ({report.matchedSkills.length})
            </h3>
            {report.matchedSkills.length > 0 ? (
              <div className="flex flex-wrap gap-1.5">
                {report.matchedSkills.map((skill) => (
                  <span
                    key={skill}
                    className="rounded-md border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-xs font-medium text-emerald-800"
                  >
                    {skill}
                  </span>
                ))}
              </div>
            ) : (
              <p className="text-xs text-slate-500">No matching catalogued hard skills found.</p>
            )}
          </div>

          <div className="border-t border-slate-100 pt-3">
            <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wide text-red-700 uppercase">
              <XCircle className="h-3.5 w-3.5" aria-hidden="true" />
              Missing Skills ({report.missingSkills.length})
            </h3>
            {report.missingSkills.length > 0 ? (
              <div className="flex flex-wrap gap-1.5">
                {report.missingSkills.map((skill) => (
                  <span
                    key={skill}
                    className="rounded-md border border-red-200 bg-red-50 px-2.5 py-1 text-xs font-medium text-red-800"
                  >
                    {skill}
                  </span>
                ))}
              </div>
            ) : (
              <p className="text-xs font-medium text-emerald-700">
                All detected hard skills from the JD are covered.
              </p>
            )}
          </div>
        </div>
      </div>

      {/* Keywords Panel */}
      <div className="rounded-xl border border-slate-200 bg-white p-5">
        <h2 className="text-sm font-semibold text-slate-900">Keyword Density &amp; Alignment</h2>
        <p className="mt-0.5 text-xs text-slate-500">
          Exact and fuzzy-matched terms (~Levenshtein / plural stems) from the target JD.
        </p>

        <div className="mt-4 space-y-4">
          <div>
            <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wide text-blue-700 uppercase">
              <CheckCircle2 className="h-3.5 w-3.5" aria-hidden="true" />
              Matched Keywords ({report.matchedKeywords.length})
            </h3>
            {report.matchedKeywords.length > 0 ? (
              <div className="flex flex-wrap gap-1.5">
                {report.matchedKeywords.map((kw) => (
                  <span
                    key={kw}
                    className="rounded-md border border-blue-200 bg-blue-50 px-2.5 py-1 text-xs font-medium text-blue-800"
                  >
                    {kw}
                  </span>
                ))}
              </div>
            ) : (
              <p className="text-xs text-slate-500">No keywords matched.</p>
            )}
          </div>

          <div className="border-t border-slate-100 pt-3">
            <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wide text-amber-700 uppercase">
              <XCircle className="h-3.5 w-3.5" aria-hidden="true" />
              Missing Keywords ({report.missingKeywords.length})
            </h3>
            {report.missingKeywords.length > 0 ? (
              <div className="flex flex-wrap gap-1.5">
                {report.missingKeywords.map((kw) => (
                  <span
                    key={kw}
                    className="rounded-md border border-amber-200 bg-amber-50 px-2.5 py-1 text-xs font-medium text-amber-800"
                  >
                    {kw}
                  </span>
                ))}
              </div>
            ) : (
              <p className="text-xs font-medium text-emerald-700">Strong keyword alignment achieved.</p>
            )}
          </div>
        </div>
      </div>

      {/* Weak Bullet & Formatting Warnings */}
      {(report.weakBulletWarnings.length > 0 || report.formatWarnings.length > 0) && (
        <div className="rounded-xl border border-slate-200 bg-white p-5 lg:col-span-2">
          <h2 className="text-sm font-semibold text-slate-900">
            Bullet Impact &amp; Formatting Diagnostics
          </h2>
          <div className="mt-3 grid grid-cols-1 gap-4 md:grid-cols-2">
            {report.weakBulletWarnings.length > 0 && (
              <div className="rounded-lg border border-amber-200 bg-amber-50/70 p-4">
                <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wide text-amber-800 uppercase">
                  <AlertTriangle className="h-3.5 w-3.5" aria-hidden="true" />
                  Weak Bullet Warnings ({report.weakBulletWarnings.length})
                </h3>
                <ul className="space-y-1.5 text-xs text-amber-900">
                  {report.weakBulletWarnings.map((warn, idx) => (
                    <li key={idx} className="leading-relaxed">
                      • {warn}
                    </li>
                  ))}
                </ul>
              </div>
            )}

            {report.formatWarnings.length > 0 && (
              <div className="rounded-lg border border-slate-200 bg-slate-50 p-4">
                <h3 className="mb-2 flex items-center gap-1.5 text-xs font-semibold tracking-wide text-slate-700 uppercase">
                  <ShieldAlert className="h-3.5 w-3.5" aria-hidden="true" />
                  ATS Formatting Warnings ({report.formatWarnings.length})
                </h3>
                <ul className="space-y-1.5 text-xs text-slate-700">
                  {report.formatWarnings.map((warn, idx) => (
                    <li key={idx} className="leading-relaxed">
                      • {warn}
                    </li>
                  ))}
                </ul>
              </div>
            )}
          </div>
        </div>
      )}
    </section>
  );
}
