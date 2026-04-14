"use client";

import { useState, useEffect, Suspense } from "react";
import { useSearchParams, useRouter } from "next/navigation";
import Link from "next/link";
import { Header } from "@/components/header";
import { MapPlaceholder } from "@/components/map-placeholder";
import { RiskScoreCard } from "@/components/risk-score-card";
import { PaywallModal } from "@/components/paywall-modal";
import { Footer } from "@/components/footer";
import { Spinner } from "@/components/ui/spinner";
import { Button } from "@/components/ui/button";
import { useLanguage } from "@/lib/language-context";
import { useRequests } from "@/lib/request-context";
import { analyzeFloodRisk, PaymentRequiredError, type AnalyzeResponse } from "@/lib/api";
import { ChevronLeft, ChevronRight, Plus, AlertCircle } from "lucide-react";

interface AnalysisResult {
  address: string;
  data: AnalyzeResponse | null;
  error: string | null;
  paymentRequired?: boolean;
}

function ResultContent() {
  const searchParams = useSearchParams();
  const router = useRouter();
  const { language } = useLanguage();
  const { markAnalysesComplete, refreshUsageStatus } = useRequests();

  const singleAddress = searchParams.get("address");
  const multipleAddresses = searchParams.get("addresses");

  const addresses = multipleAddresses
    ? multipleAddresses.split("|").filter(Boolean)
    : singleAddress
    ? [singleAddress]
    : [];

  const [results, setResults] = useState<AnalysisResult[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [currentIndex, setCurrentIndex] = useState(0);
  const [showPaywall, setShowPaywall] = useState(false);
  const [showError, setShowError] = useState(false);

  useEffect(() => {
    if (addresses.length === 0) {
      setIsLoading(false);
      return;
    }

    Promise.all(
      addresses.map(async (address): Promise<AnalysisResult> => {
        try {
          const data = await analyzeFloodRisk({ address });
          return { address, data, error: null };
        } catch (err) {
          if (err instanceof PaymentRequiredError) {
            return { address, data: null, error: null, paymentRequired: true };
          }
          return {
            address,
            data: null,
            error: err instanceof Error ? err.message : "Analysis failed",
          };
        }
      })
    ).then((resolved) => {
      setResults(resolved);
      setIsLoading(false);

      const successCount = resolved.filter((r) => r.data !== null).length;
      const hasPaymentRequired = resolved.some((r) => r.paymentRequired);
      const hasErrors = resolved.some((r) => r.error);

      if (successCount > 0) {
        // Decrement local freeRemaining by the number of analyses that consumed a free slot.
        markAnalysesComplete(successCount);
        // Re-sync with the backend so freeRemaining is accurate after this batch.
        refreshUsageStatus();
      }
      if (hasPaymentRequired) {
        setShowPaywall(true);
      }
      if (hasErrors) {
        setShowError(true);
      }
    });
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Re-show error popup when navigating between multiple results.
  useEffect(() => {
    if (results.length > 0) {
      setShowError(!!results[currentIndex]?.error);
    }
  }, [currentIndex]); // eslint-disable-line react-hooks/exhaustive-deps

  const handlePrevious = () => setCurrentIndex((prev) => Math.max(0, prev - 1));
  const handleNext = () =>
    setCurrentIndex((prev) => Math.min(results.length - 1, prev + 1));

  if (isLoading) {
    return (
      <div className="min-h-screen bg-background flex items-center justify-center">
        <div className="text-center">
          <Spinner className="w-12 h-12 mx-auto mb-4" />
          <p className="text-lg text-muted-foreground">
            {language === "en"
              ? "Analyzing flood risk..."
              : "Menganalisis risiko banjir..."}
          </p>
          <p className="text-sm text-muted-foreground mt-2">
            {language === "en"
              ? `Processing ${addresses.length} location${addresses.length > 1 ? "s" : ""}`
              : `Memproses ${addresses.length} lokasi`}
          </p>
        </div>
      </div>
    );
  }

  if (results.length === 0) {
    return (
      <div className="min-h-screen bg-background flex items-center justify-center">
        <div className="text-center">
          <p className="text-lg text-muted-foreground mb-4">
            {language === "en"
              ? "No addresses to analyze"
              : "Tidak ada alamat untuk dianalisis"}
          </p>
          <Button asChild>
            <Link href="/">
              {language === "en" ? "Go Back Home" : "Kembali ke Beranda"}
            </Link>
          </Button>
        </div>
      </div>
    );
  }

  const currentResult = results[currentIndex];

  return (
    <div className="min-h-screen bg-background">
      <PaywallModal
        open={showPaywall}
        onOpenChange={setShowPaywall}
        onPayClick={() => router.push("/pricing")}
        onBackClick={() => router.push("/")}
      />

      {showError && currentResult?.error && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
          <div
            className="absolute inset-0 bg-black/60"
            onClick={() => setShowError(false)}
          />
          <div className="relative bg-background border border-border rounded-2xl shadow-2xl w-full max-w-md p-6">
            <div className="flex items-start gap-4 mb-4">
              <div className="w-10 h-10 rounded-full bg-destructive/10 flex items-center justify-center flex-shrink-0">
                <AlertCircle className="w-5 h-5 text-destructive" />
              </div>
              <div>
                <h2 className="text-base font-semibold text-foreground">
                  {language === "en" ? "Analysis Failed" : "Analisis Gagal"}
                </h2>
                <p className="text-sm text-muted-foreground mt-1">
                  {currentResult.error}
                </p>
              </div>
            </div>
            <div className="flex gap-2 justify-end">
              <Button variant="outline" asChild>
                <Link href="/">
                  {language === "en" ? "Go Back" : "Kembali"}
                </Link>
              </Button>
              <Button onClick={() => setShowError(false)}>
                {language === "en" ? "Dismiss" : "Tutup"}
              </Button>
            </div>
          </div>
        </div>
      )}
      <Header />
      <main className="pt-20 pb-12 px-4 sm:px-6 lg:px-8">
        <div className="max-w-7xl mx-auto">
          {/* Navigation for multiple results */}
          {results.length > 1 && (
            <div className="flex items-center justify-between mb-6 bg-card rounded-xl border border-border p-4">
              <Button
                variant="outline"
                size="sm"
                onClick={handlePrevious}
                disabled={currentIndex === 0}
                className="gap-2"
              >
                <ChevronLeft className="w-4 h-4" />
                {language === "en" ? "Previous" : "Sebelumnya"}
              </Button>

              <div className="flex items-center gap-2">
                {results.map((_, index) => (
                  <button
                    key={index}
                    onClick={() => setCurrentIndex(index)}
                    className={`w-2.5 h-2.5 rounded-full transition-colors ${
                      index === currentIndex
                        ? "bg-primary"
                        : "bg-muted-foreground/30 hover:bg-muted-foreground/50"
                    }`}
                  />
                ))}
                <span className="ml-3 text-sm text-muted-foreground">
                  {currentIndex + 1} / {results.length}
                </span>
              </div>

              <Button
                variant="outline"
                size="sm"
                onClick={handleNext}
                disabled={currentIndex === results.length - 1}
                className="gap-2"
              >
                {language === "en" ? "Next" : "Selanjutnya"}
                <ChevronRight className="w-4 h-4" />
              </Button>
            </div>
          )}

          {/* Error state for current result */}
          {currentResult.paymentRequired && (
            <div className="mb-6 p-4 rounded-xl bg-amber-500/10 border border-amber-500/20 text-amber-700 dark:text-amber-400 text-sm flex items-center justify-between">
              <span>
                {language === "en"
                  ? "Free analysis limit reached. Purchase a plan to continue."
                  : "Batas analisis gratis tercapai. Beli paket untuk melanjutkan."}
              </span>
              <Button size="sm" variant="outline" onClick={() => setShowPaywall(true)} className="ml-4 shrink-0">
                {language === "en" ? "View Plans" : "Lihat Paket"}
              </Button>
            </div>
          )}

          {/* Split Layout */}
          <div className="grid lg:grid-cols-2 gap-6 lg:gap-8">
            {/* Left: Map */}
            <div className="order-2 lg:order-1">
              <MapPlaceholder
                address={
                  currentResult.data?.location.display_name ??
                  currentResult.address
                }
                lat={currentResult.data?.location.lat}
                lng={currentResult.data?.location.lng}
              />
            </div>

            {/* Right: Risk Score Card */}
            <div className="order-1 lg:order-2">
              <RiskScoreCard
                score={currentResult.data?.score ?? 0}
                level={currentResult.data?.level}
                factors={currentResult.data?.factors}
                address={currentResult.address}
              />
            </div>
          </div>

          {/* Action Buttons */}
          <div className="flex flex-col sm:flex-row gap-4 mt-8 justify-center">
            <Button asChild variant="outline" size="lg" className="gap-2">
              <Link href="/">
                <Plus className="w-5 h-5" />
                {language === "en"
                  ? "Check Another Location"
                  : "Cek Lokasi Lain"}
              </Link>
            </Button>
          </div>
        </div>
      </main>
      <Footer />
    </div>
  );
}

export default function ResultPage() {
  return (
    <Suspense
      fallback={
        <div className="min-h-screen bg-background flex items-center justify-center">
          <Spinner className="w-12 h-12" />
        </div>
      }
    >
      <ResultContent />
    </Suspense>
  );
}
