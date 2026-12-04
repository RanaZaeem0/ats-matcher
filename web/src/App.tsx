import { Layers, GitBranch } from 'lucide-react';
import { SplitEditor } from './components/SplitEditor';
import { ScoreDashboard } from './components/ScoreDashboard';
import { KeywordGapPanel } from './components/KeywordGapPanel';
import { ChecklistExport } from './components/ChecklistExport';

export function App() {
  return (
    <div className="min-h-screen bg-gradient-to-b from-slate-950 via-slate-950 to-slate-900 text-slate-100">
      <header className="border-b border-slate-800/80 bg-slate-950/80 backdrop-blur">
        <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-4 py-4 sm:px-6 lg:px-8">
          <div className="flex items-center gap-3">
            <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-indigo-600/20 text-indigo-400 ring-1 ring-indigo-500/30">
              <Layers className="h-5 w-5" aria-hidden="true" />
            </div>
            <div>
              <h1 className="text-lg font-bold tracking-tight text-white sm:text-xl">
                Pluggable Resume &amp; JD ATS Matcher
              </h1>
              <p className="text-xs text-slate-400">
                Concurrent Go Analyzer Pipeline • Strategy Weights • Builder Report Engine
              </p>
            </div>
          </div>

          <div className="inline-flex items-center gap-2 rounded-full border border-slate-800 bg-slate-900 px-3 py-1 text-xs text-slate-300">
            <GitBranch className="h-3.5 w-3.5 text-emerald-400" aria-hidden="true" />
            <span>Go Fan-Out/Fan-In + React Observer Store</span>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-7xl space-y-6 px-4 py-6 sm:px-6 lg:px-8">
        <SplitEditor />
        <ScoreDashboard />
        <KeywordGapPanel />
        <ChecklistExport />
      </main>
    </div>
  );
}

export default App;
