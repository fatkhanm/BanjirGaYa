"use client";

import { createContext, useContext, useState, useEffect, type ReactNode } from "react";
import { checkUsageStatus } from "@/lib/api";

export interface AddressRequest {
  id: string;
  address: string;
  score?: number;
  status: "pending" | "analyzed";
}

interface RequestContextType {
  requests: AddressRequest[];
  /** How many more analyses this IP can do for free (from backend). */
  freeRemaining: number;
  isLoadingUsage: boolean;
  addRequest: (address: string) => void;
  removeRequest: (id: string) => void;
  clearRequests: () => void;
  /** Call after successful analyses to decrement freeRemaining. */
  markAnalysesComplete: (successCount: number) => void;
  /** Re-fetch usage status from backend. */
  refreshUsageStatus: () => Promise<void>;
  getTotalPrice: () => number;
  setRequestScore: (id: string, score: number) => void;
}

const RequestContext = createContext<RequestContextType | undefined>(undefined);

const PRICE_PER_REQUEST = 25000; // Rp25.000
const FREE_REMAINING_KEY = "banjirGaYa_freeRemaining";

export function RequestProvider({ children }: { children: ReactNode }) {
  const [requests, setRequests] = useState<AddressRequest[]>([]);
  // Start optimistic (assume 1 free) so the UI doesn't flash "no free checks" before the backend responds.
  const [freeRemaining, setFreeRemaining] = useState(1);
  const [isLoadingUsage, setIsLoadingUsage] = useState(true);

  const refreshUsageStatus = async () => {
    setIsLoadingUsage(true);
    try {
      const status = await checkUsageStatus();
      setFreeRemaining(status.free_remaining);
      localStorage.setItem(FREE_REMAINING_KEY, String(status.free_remaining));
    } catch {
      // Keep current value.
    } finally {
      setIsLoadingUsage(false);
    }
  };

  useEffect(() => {
    // Apply cached value immediately for fast first render, then fetch from backend.
    const cached = localStorage.getItem(FREE_REMAINING_KEY);
    if (cached !== null) {
      setFreeRemaining(parseInt(cached, 10));
    }
    refreshUsageStatus();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const addRequest = (address: string) => {
    setRequests((prev) => [
      ...prev,
      { id: crypto.randomUUID(), address, status: "pending" },
    ]);
  };

  const removeRequest = (id: string) => {
    setRequests((prev) => prev.filter((r) => r.id !== id));
  };

  const clearRequests = () => setRequests([]);

  const markAnalysesComplete = (successCount: number) => {
    setFreeRemaining((prev) => {
      const next = Math.max(0, prev - successCount);
      localStorage.setItem(FREE_REMAINING_KEY, String(next));
      return next;
    });
  };

  const setRequestScore = (id: string, score: number) => {
    setRequests((prev) =>
      prev.map((r) => (r.id === id ? { ...r, score, status: "analyzed" } : r))
    );
  };

  /**
   * Price for the current cart:
   *   - First freeRemaining items are free.
   *   - Everything beyond that costs PRICE_PER_REQUEST each.
   */
  const getTotalPrice = () => {
    const paidCount = Math.max(0, requests.length - freeRemaining);
    return paidCount * PRICE_PER_REQUEST;
  };

  return (
    <RequestContext.Provider
      value={{
        requests,
        freeRemaining,
        isLoadingUsage,
        addRequest,
        removeRequest,
        clearRequests,
        markAnalysesComplete,
        refreshUsageStatus,
        getTotalPrice,
        setRequestScore,
      }}
    >
      {children}
    </RequestContext.Provider>
  );
}

export function useRequests() {
  const context = useContext(RequestContext);
  if (!context) {
    throw new Error("useRequests must be used within a RequestProvider");
  }
  return context;
}

export const PRICE_PER_ANALYSIS = PRICE_PER_REQUEST;
