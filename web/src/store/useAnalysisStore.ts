import { useSyncExternalStore } from 'react';
import { atsClient, ATSClientError } from '../services/atsClient';
import {
  DocumentExtractionError,
  extractTextFromFile,
} from '../services/documentExtractor';
import { SAMPLE_JDS, SAMPLE_RESUMES } from '../data/samples';
import type { ATSReport, EnhanceResponse, RoleProfile } from '../types/ats';

export interface UploadedFileMeta {
  name: string;
  words: number;
  pages?: number;
}

export interface AnalysisState {
  resumeText: string;
  jobDescription: string;
  role: RoleProfile;
  report: ATSReport | null;
  completedChecklistIds: Record<string, boolean>;
  isLoading: boolean;
  isEnhancing: boolean;
  enhanceResult: EnhanceResponse | null;
  extractingTarget: 'resume' | 'jd' | null;
  uploadedFiles: {
    resume?: UploadedFileMeta;
    jd?: UploadedFileMeta;
  };
  error: { code: string; message: string; details?: string } | null;
  lastUpdatedAt: number | null;
}

type Listener = () => void;

const MAX_PAYLOAD_BYTES = 50 * 1024;
const DEFAULT_ROLE: RoleProfile = 'SoftwareEngineering';

function countWords(text: string): number {
  const trimmed = text.trim();
  if (!trimmed) return 0;
  return trimmed.split(/\s+/).length;
}

function isDefaultSampleJD(text: string): boolean {
  const trimmed = text.trim();
  if (!trimmed) return true;
  return Object.values(SAMPLE_JDS).some((sample) => sample.trim() === trimmed);
}

/**
 * Observer / Pub-Sub store coordinating reactive updates across SplitEditor,
 * ScoreDashboard, KeywordGapPanel, and ChecklistExport without prop drilling.
 */
class AnalysisStore {
  private state: AnalysisState = {
    resumeText: '',
    jobDescription: SAMPLE_JDS[DEFAULT_ROLE],
    role: DEFAULT_ROLE,
    report: null,
    completedChecklistIds: {},
    isLoading: false,
    isEnhancing: false,
    enhanceResult: null,
    extractingTarget: null,
    uploadedFiles: {},
    error: null,
    lastUpdatedAt: null,
  };

  private listeners = new Set<Listener>();
  private activeController: AbortController | null = null;
  private enhanceController: AbortController | null = null;

  subscribe = (listener: Listener): (() => void) => {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  };

  getSnapshot = (): AnalysisState => this.state;

  private setState(partial: Partial<AnalysisState>): void {
    this.state = { ...this.state, ...partial };
    for (const listener of this.listeners) {
      listener();
    }
  }

  setResumeText = (resumeText: string): void => {
    this.setState({
      resumeText,
      uploadedFiles: { ...this.state.uploadedFiles, resume: undefined },
      enhanceResult: null,
      error: null,
    });
  };

  setJobDescription = (jobDescription: string): void => {
    this.setState({
      jobDescription,
      uploadedFiles: { ...this.state.uploadedFiles, jd: undefined },
      enhanceResult: null,
      error: null,
    });
  };

  loadSampleResume = (role?: RoleProfile): void => {
    const targetRole = role ?? this.state.role;
    this.setState({
      resumeText: SAMPLE_RESUMES[targetRole],
      uploadedFiles: { ...this.state.uploadedFiles, resume: undefined },
      error: null,
    });
  };

  loadSampleJD = (role?: RoleProfile): void => {
    const targetRole = role ?? this.state.role;
    this.setState({
      jobDescription: SAMPLE_JDS[targetRole],
      uploadedFiles: { ...this.state.uploadedFiles, jd: undefined },
      error: null,
    });
  };

  uploadDocument = async (target: 'resume' | 'jd', file: File): Promise<void> => {
    this.setState({ extractingTarget: target, error: null });

    try {
      const extracted = await extractTextFromFile(file);
      const fileMeta: UploadedFileMeta = {
        name: extracted.fileName,
        words: extracted.wordCount,
        pages: extracted.pageCount,
      };

      const nextResume = target === 'resume' ? extracted.text : this.state.resumeText;
      const nextJD = target === 'jd' ? extracted.text : this.state.jobDescription;

      this.setState({
        resumeText: nextResume,
        jobDescription: nextJD,
        extractingTarget: null,
        uploadedFiles: {
          ...this.state.uploadedFiles,
          [target]: fileMeta,
        },
        error: null,
      });

      const payloadSize = new Blob([
        JSON.stringify({
          resumeText: nextResume,
          jobDescription: nextJD,
          role: this.state.role,
        }),
      ]).size;

      // Automatically evaluate and return the ATS report as soon as both panes are populated.
      if (
        countWords(nextResume) >= 5 &&
        countWords(nextJD) >= 5 &&
        payloadSize <= MAX_PAYLOAD_BYTES
      ) {
        await this.runAnalysis();
      }
    } catch (err) {
      if (err instanceof DocumentExtractionError) {
        this.setState({
          extractingTarget: null,
          error: {
            code: err.code,
            message: err.message,
          },
        });
        return;
      }
      this.setState({
        extractingTarget: null,
        error: {
          code: 'EXTRACTION_FAILED',
          message: `Failed to extract text from "${file.name}".`,
          details: err instanceof Error ? err.message : String(err),
        },
      });
    }
  };

  setRole = async (role: RoleProfile, reanalyzeIfReady = true): Promise<void> => {
    const hadReport = this.state.report !== null;
    // Automatically swap the Target Job Description to the selected role's default text
    // unless the user uploaded or wrote a custom job description.
    const shouldReplaceJD =
      !this.state.uploadedFiles.jd && isDefaultSampleJD(this.state.jobDescription);
    const nextJD = shouldReplaceJD ? SAMPLE_JDS[role] : this.state.jobDescription;

    this.setState({
      role,
      jobDescription: nextJD,
      error: null,
    });

    if (
      reanalyzeIfReady &&
      hadReport &&
      this.state.resumeText.trim().length > 0 &&
      nextJD.trim().length > 0
    ) {
      await this.runAnalysis(role);
    }
  };

  toggleChecklistItem = (id: string): void => {
    const next = {
      ...this.state.completedChecklistIds,
      [id]: !this.state.completedChecklistIds[id],
    };
    this.setState({ completedChecklistIds: next });
  };

  clearAll = (): void => {
    this.activeController?.abort();
    this.enhanceController?.abort();
    this.setState({
      resumeText: '',
      jobDescription: SAMPLE_JDS[this.state.role],
      report: null,
      completedChecklistIds: {},
      error: null,
      isLoading: false,
      isEnhancing: false,
      enhanceResult: null,
      extractingTarget: null,
      uploadedFiles: {},
      lastUpdatedAt: null,
    });
  };

  runAnalysis = async (overrideRole?: RoleProfile): Promise<void> => {
    this.activeController?.abort();
    const controller = new AbortController();
    this.activeController = controller;

    const targetRole = overrideRole ?? this.state.role;
    this.setState({ isLoading: true, error: null });

    try {
      const report = await atsClient.analyze(
        {
          resumeText: this.state.resumeText,
          jobDescription: this.state.jobDescription,
          role: targetRole,
        },
        controller.signal,
      );

      const initialChecked: Record<string, boolean> = {};
      for (const item of report.checklist) {
        if (item.completed) {
          initialChecked[item.id] = true;
        }
      }

      this.setState({
        report,
        completedChecklistIds: initialChecked,
        isLoading: false,
        error: null,
        lastUpdatedAt: Date.now(),
      });
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return;
      }
      if (err instanceof ATSClientError) {
        this.setState({
          isLoading: false,
          error: {
            code: err.code,
            message: err.message,
            details: err.details,
          },
        });
        return;
      }
      this.setState({
        isLoading: false,
        error: {
          code: 'NETWORK_ERROR',
          message: 'Unable to reach the Go ATS analysis server.',
          details: err instanceof Error ? err.message : String(err),
        },
      });
    }
  };

  enhanceResume = async (): Promise<void> => {
    this.enhanceController?.abort();
    const controller = new AbortController();
    this.enhanceController = controller;

    this.setState({ isEnhancing: true, error: null });

    try {
      const result = await atsClient.enhance(
        {
          resumeText: this.state.resumeText,
          jobDescription: this.state.jobDescription,
          role: this.state.role,
        },
        controller.signal,
      );
      this.setState({ isEnhancing: false, enhanceResult: result, error: null });
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') {
        return;
      }
      if (err instanceof ATSClientError) {
        this.setState({
          isEnhancing: false,
          error: { code: err.code, message: err.message, details: err.details },
        });
        return;
      }
      this.setState({
        isEnhancing: false,
        error: {
          code: 'NETWORK_ERROR',
          message: 'Unable to reach the Go ATS rewrite server.',
          details: err instanceof Error ? err.message : String(err),
        },
      });
    }
  };

  /** Replace the working resume with the adopted rewrite and re-score it. */
  adoptRewrite = async (): Promise<void> => {
    const result = this.state.enhanceResult;
    if (!result || !result.improved) {
      return;
    }
    this.setState({
      resumeText: result.rewrittenResume,
      enhanceResult: null,
      uploadedFiles: { ...this.state.uploadedFiles, resume: undefined },
      error: null,
    });
    await this.runAnalysis();
  };

  dismissEnhance = (): void => {
    this.enhanceController?.abort();
    this.setState({ enhanceResult: null, isEnhancing: false });
  };
}

export const analysisStore = new AnalysisStore();

export function useAnalysisStore(): AnalysisState {
  return useSyncExternalStore(analysisStore.subscribe, analysisStore.getSnapshot);
}
