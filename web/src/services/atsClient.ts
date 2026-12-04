import type { AnalyzeRequest, APIErrorPayload, ATSReport } from '../types/ats';

export class ATSClientError extends Error {
  readonly code: string;
  readonly details?: string;
  readonly status: number;

  constructor(code: string, message: string, status: number, details?: string) {
    super(message);
    this.name = 'ATSClientError';
    this.code = code;
    this.status = status;
    this.details = details;
  }
}

/**
 * Facade pattern over the Go serverless /api/analyze endpoint.
 * Encapsulates request serialization, abort handling, and structured API error translation.
 */
export class ATSClient {
  private readonly endpoint: string;

  constructor(endpoint = '/api/analyze') {
    this.endpoint = endpoint;
  }

  async analyze(payload: AnalyzeRequest, signal?: AbortSignal): Promise<ATSReport> {
    const response = await fetch(this.endpoint, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(payload),
      signal,
    });

    if (!response.ok) {
      let parsed: APIErrorPayload | null = null;
      try {
        parsed = (await response.json()) as APIErrorPayload;
      } catch {
        // Fallback if proxy or server returned non-JSON error body
      }
      const code = parsed?.error?.code ?? 'HTTP_ERROR';
      const message = parsed?.error?.message ?? `Analysis failed with status ${response.status}`;
      const details = parsed?.error?.details;
      throw new ATSClientError(code, message, response.status, details);
    }

    return (await response.json()) as ATSReport;
  }

  async health(signal?: AbortSignal): Promise<{ status: string; rules: string[] }> {
    const response = await fetch(this.endpoint, { method: 'GET', signal });
    if (!response.ok) {
      throw new ATSClientError('HEALTH_CHECK_FAILED', 'Backend health check failed.', response.status);
    }
    return (await response.json()) as { status: string; rules: string[] };
  }
}

export const atsClient = new ATSClient();
