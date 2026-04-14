export interface FactorResult {
  name: string;
  score: number;
  weight: number;
  contribution: number;
  description: string;
  available: boolean;
}

export type RiskLevel = "LOW" | "MEDIUM" | "HIGH";

export interface LocationInfo {
  lat: number;
  lng: number;
  display_name?: string;
  source: "coordinates" | "geocoded" | "property_url";
}

export interface AnalyzeResponse {
  score: number;
  level: RiskLevel;
  location: LocationInfo;
  factors: FactorResult[];
}

export interface AnalyzeRequest {
  address?: string;
  property_url?: string;
  lat?: number;
  lng?: number;
}

export interface UsageStatus {
  request_count: number;
  free_limit: number;
  free_remaining: number;
}

// Thrown when the backend returns 402 Payment Required.
export class PaymentRequiredError extends Error {
  constructor() {
    super("payment_required");
    this.name = "PaymentRequiredError";
  }
}

const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export async function analyzeFloodRisk(req: AnalyzeRequest): Promise<AnalyzeResponse> {
  const res = await fetch(`${API_BASE}/api/v1/flood/analyze`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(req),
  });

  if (res.status === 402) {
    throw new PaymentRequiredError();
  }

  if (!res.ok) {
    const text = await res.text().catch(() => "");
    let message = `Request failed: ${res.status}`;
    try {
      const body = JSON.parse(text) as { error?: string; message?: string; detail?: string };
      message = body.error ?? body.message ?? body.detail ?? message;
    } catch {
      if (text) message = text;
    }
    throw new Error(message);
  }

  return res.json() as Promise<AnalyzeResponse>;
}

export async function checkUsageStatus(): Promise<UsageStatus> {
  const res = await fetch(`${API_BASE}/api/v1/usage/status`);
  if (!res.ok) {
    return { request_count: 0, free_limit: 1, free_remaining: 1 };
  }
  return res.json() as Promise<UsageStatus>;
}
