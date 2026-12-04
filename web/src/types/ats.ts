export type RoleProfile =
  | 'SoftwareEngineering'
  | 'DataScience'
  | 'ProductManagement';

export interface RuleResult {
  ruleName: string;
  category: string;
  score: number;
  weight: number;
  weightedScore: number;
  matched?: string[];
  missing?: string[];
  warnings?: string[];
  suggestions?: string[];
  metadata?: Record<string, unknown>;
  durationMs: number;
  error?: string;
}

export interface ChecklistItem {
  id: string;
  category: string;
  priority: 'high' | 'medium' | 'low';
  title: string;
  description: string;
  completed: boolean;
}

export interface ATSReport {
  overallScore: number;
  grade: string;
  role: RoleProfile;
  weights: Record<string, number>;
  categoryScores: Record<string, number>;
  ruleResults: RuleResult[];
  matchedKeywords: string[];
  missingKeywords: string[];
  matchedSkills: string[];
  missingSkills: string[];
  weakBulletWarnings: string[];
  formatWarnings: string[];
  checklist: ChecklistItem[];
  markdownReport: string;
  analyzedAt: string;
  processingTimeMs: number;
}

export interface AnalyzeRequest {
  resumeText: string;
  jobDescription: string;
  role: RoleProfile;
}

export interface APIErrorPayload {
  error?: {
    code: string;
    message: string;
    details?: string;
  };
}
