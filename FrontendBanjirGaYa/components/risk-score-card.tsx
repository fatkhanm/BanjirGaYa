"use client";

import { useLanguage } from "@/lib/language-context";
import { Button } from "@/components/ui/button";
import { MapPin, Download, Info } from "lucide-react";
import type { FactorResult, RiskLevel } from "@/lib/api";

const FACTOR_LABELS: Record<string, { en: string; id: string }> = {
  elevation: { en: "Elevation", id: "Elevasi" },
  historical_flood: { en: "Historical Flood", id: "Banjir Historis" },
  river_distance: { en: "River Distance", id: "Jarak Sungai" },
  inarisk: { en: "InaRISK Baseline", id: "Baseline InaRISK" },
  rainfall: { en: "Recent Rainfall", id: "Curah Hujan" },
  news_events: { en: "News Events", id: "Kejadian Berita" },
};

// Short risk reason per factor (shown in description when factor score is high).
const FACTOR_RISK_REASONS: Record<string, { en: string; id: string }> = {
  elevation: {
    en: "low elevation makes it more susceptible to waterlogging",
    id: "elevasi rendah membuatnya rentan terhadap genangan",
  },
  historical_flood: {
    en: "the area has a documented history of flooding",
    id: "area ini memiliki riwayat banjir yang tercatat",
  },
  river_distance: {
    en: "proximity to rivers or waterways increases flood exposure",
    id: "kedekatan dengan sungai atau saluran air meningkatkan risiko banjir",
  },
  inarisk: {
    en: "classified as high risk by the national InaRISK database (BNPB)",
    id: "diklasifikasikan sebagai risiko tinggi oleh database InaRISK nasional (BNPB)",
  },
  rainfall: {
    en: "the area has experienced heavy rainfall recently",
    id: "area ini baru-baru ini mengalami curah hujan tinggi",
  },
  news_events: {
    en: "recent flood events have been reported in local news",
    id: "kejadian banjir baru-baru ini dilaporkan dalam berita lokal",
  },
};

// Short safe note per factor (shown when factor score is low).
const FACTOR_SAFE_REASONS: Record<string, { en: string; id: string }> = {
  elevation: {
    en: "the area sits at a safe elevation",
    id: "area ini berada pada ketinggian yang aman",
  },
  river_distance: {
    en: "it is well away from nearby waterways",
    id: "lokasinya jauh dari saluran air terdekat",
  },
  historical_flood: {
    en: "no significant flood history on record",
    id: "tidak ada riwayat banjir signifikan yang tercatat",
  },
};

function buildDescription(
  score: number,
  level: RiskLevel | undefined,
  factors: FactorResult[] | undefined,
  language: "en" | "id"
): string {
  const s = Math.round(score);
  const lv = level ?? (s >= 70 ? "HIGH" : s >= 40 ? "MEDIUM" : "LOW");

  const available = (factors ?? []).filter((f) => f.available);
  const highFactors = available
    .filter((f) => f.score >= 60)
    .sort((a, b) => b.score - a.score)
    .slice(0, 2);
  const lowFactors = available
    .filter((f) => f.score < 40)
    .sort((a, b) => a.score - b.score)
    .slice(0, 2);

  if (language === "en") {
    const levelWord = lv === "HIGH" ? "HIGH" : lv === "MEDIUM" ? "MODERATE" : "LOW";
    let text = `This location has a **${levelWord}** flood risk score of **${s}/100**.`;

    if (highFactors.length > 0) {
      const reasons = highFactors
        .map((f) => FACTOR_RISK_REASONS[f.name]?.en ?? f.name)
        .join(", and ");
      text += ` Key risk drivers: ${reasons}.`;
    } else if (lowFactors.length > 0 && lv === "LOW") {
      const reasons = lowFactors
        .map((f) => FACTOR_SAFE_REASONS[f.name]?.en ?? f.name)
        .filter(Boolean)
        .join(", and ");
      if (reasons) text += ` Positive factors include that ${reasons}.`;
    }

    if (lv === "HIGH") {
      text +=
        " We strongly recommend verifying flood insurance coverage and checking local flood mitigation measures before purchasing or renting this property.";
    } else if (lv === "MEDIUM") {
      text +=
        " Consider researching local drainage infrastructure and obtaining flood insurance as a precaution before making a property decision.";
    } else {
      text +=
        " This area shows relatively favorable flood risk characteristics — still worth reviewing local drainage and insurance options as due diligence.";
    }

    return text;
  } else {
    // Indonesian
    const levelWord = lv === "HIGH" ? "TINGGI" : lv === "MEDIUM" ? "SEDANG" : "RENDAH";
    let text = `Lokasi ini memiliki skor risiko banjir **${levelWord}** sebesar **${s}/100**.`;

    if (highFactors.length > 0) {
      const reasons = highFactors
        .map((f) => FACTOR_RISK_REASONS[f.name]?.id ?? f.name)
        .join(", dan ");
      text += ` Faktor risiko utama: ${reasons}.`;
    } else if (lowFactors.length > 0 && lv === "LOW") {
      const reasons = lowFactors
        .map((f) => FACTOR_SAFE_REASONS[f.name]?.id ?? f.name)
        .filter(Boolean)
        .join(", dan ");
      if (reasons) text += ` Faktor positif: ${reasons}.`;
    }

    if (lv === "HIGH") {
      text +=
        " Sangat disarankan untuk memverifikasi cakupan asuransi banjir dan memeriksa langkah mitigasi banjir setempat sebelum membeli atau menyewa properti ini.";
    } else if (lv === "MEDIUM") {
      text +=
        " Pertimbangkan untuk meneliti infrastruktur drainase lokal dan mendapatkan asuransi banjir sebagai langkah pencegahan sebelum mengambil keputusan properti.";
    } else {
      text +=
        " Area ini menunjukkan karakteristik risiko banjir yang relatif baik — tetap disarankan untuk meninjau drainase lokal dan opsi asuransi sebagai uji tuntas.";
    }

    return text;
  }
}

/** Render description with **bold** markers converted to <strong>. */
function DescriptionText({ text }: { text: string }) {
  const parts = text.split(/\*\*(.+?)\*\*/g);
  return (
    <p className="text-sm text-muted-foreground leading-relaxed">
      {parts.map((part, i) =>
        i % 2 === 1 ? (
          <strong key={i} className="text-foreground font-semibold">
            {part}
          </strong>
        ) : (
          part
        )
      )}
    </p>
  );
}

interface RiskScoreCardProps {
  score: number;
  address?: string;
  level?: RiskLevel;
  factors?: FactorResult[];
}

export function RiskScoreCard({ score, address, level, factors }: RiskScoreCardProps) {
  const { t, language } = useLanguage();

  const getRiskStyle = (riskLevel?: RiskLevel, s?: number) => {
    const resolved = riskLevel ?? (s !== undefined ? (s >= 70 ? "HIGH" : s >= 40 ? "MEDIUM" : "LOW") : "LOW");
    switch (resolved) {
      case "HIGH":
        return { label: t.high, color: "bg-risk-high", textColor: "text-risk-high" };
      case "MEDIUM":
        return { label: t.medium, color: "bg-risk-medium", textColor: "text-risk-medium" };
      default:
        return { label: t.low, color: "bg-risk-low", textColor: "text-risk-low" };
    }
  };

  const risk = getRiskStyle(level, score);

  const handleDownloadReport = () => {
    alert(language === "en" ? "Report download would start here!" : "Unduhan laporan akan dimulai di sini!");
  };

  const displayScore = Math.round(score);
  const description = buildDescription(score, level, factors, language);

  return (
    <div className="bg-card rounded-2xl border border-border p-6 sm:p-8">
      {/* Address Display */}
      {address && (
        <div className="flex items-start gap-3 mb-6 pb-6 border-b border-border">
          <div className="w-10 h-10 rounded-xl bg-primary/10 flex items-center justify-center flex-shrink-0">
            <MapPin className="w-5 h-5 text-primary" />
          </div>
          <div className="flex-1 min-w-0">
            <p className="text-sm text-muted-foreground">
              {language === "en" ? "Location" : "Lokasi"}
            </p>
            <p className="font-medium text-foreground truncate">{address}</p>
          </div>
        </div>
      )}

      {/* Score Display */}
      <div className="text-center mb-8">
        <p className="text-sm text-muted-foreground mb-2">{t.riskScore}</p>
        <div className="relative inline-flex items-center justify-center">
          <div className={`w-32 h-32 rounded-full ${risk.color}/10 flex items-center justify-center`}>
            <div className={`w-24 h-24 rounded-full ${risk.color}/20 flex items-center justify-center`}>
              <span className={`text-4xl font-bold ${risk.textColor}`}>{displayScore}</span>
            </div>
          </div>
          <span className="absolute -right-2 top-1/2 -translate-y-1/2 text-lg text-muted-foreground">/100</span>
        </div>
      </div>

      {/* Risk Level Badge */}
      <div className="flex justify-center mb-6">
        <div className={`inline-flex items-center gap-2 px-4 py-2 rounded-full ${risk.color}/10`}>
          <span className={`w-2 h-2 rounded-full ${risk.color}`} />
          <span className={`font-semibold ${risk.textColor}`}>
            {t.riskLevel}: {risk.label}
          </span>
        </div>
      </div>

      {/* AI-generated Description */}
      <div className={`rounded-xl p-4 mb-6 ${risk.color}/5 border ${risk.color}/20`}>
        <div className="flex items-start gap-2">
          <Info className={`w-4 h-4 mt-0.5 shrink-0 ${risk.textColor}`} />
          <DescriptionText text={description} />
        </div>
      </div>

      <div className="border-t border-border my-6" />

      {/* Factor Breakdown */}
      {factors && factors.length > 0 ? (
        <div className="mb-8">
          <h3 className="font-semibold text-foreground mb-4">
            {language === "en" ? "Score Breakdown" : "Rincian Skor"}
          </h3>
          <ul className="space-y-3">
            {factors.map((factor) => {
              const label = FACTOR_LABELS[factor.name];
              const factorLabel = label
                ? language === "en"
                  ? label.en
                  : label.id
                : factor.name;
              const pct = Math.round(factor.score);
              const barColor = pct >= 70 ? "bg-risk-high" : pct >= 40 ? "bg-risk-medium" : "bg-risk-low";

              return (
                <li key={factor.name} className={`space-y-1 ${!factor.available ? "opacity-50" : ""}`}>
                  <div className="flex items-center justify-between text-sm">
                    <span className="text-foreground font-medium">{factorLabel}</span>
                    <div className="flex items-center gap-2">
                      <span className="text-muted-foreground text-xs">
                        {Math.round(factor.weight * 100)}%{" "}
                        {language === "en" ? "weight" : "bobot"}
                      </span>
                      <span className="text-foreground font-semibold w-8 text-right">{pct}</span>
                    </div>
                  </div>
                  <div className="h-1.5 w-full bg-secondary rounded-full overflow-hidden">
                    <div
                      className={`h-full rounded-full ${barColor}`}
                      style={{ width: `${pct}%` }}
                    />
                  </div>
                  {!factor.available && (
                    <p className="text-xs text-muted-foreground">
                      {language === "en" ? "Data unavailable" : "Data tidak tersedia"}
                    </p>
                  )}
                </li>
              );
            })}
          </ul>
        </div>
      ) : (
        <div className="mb-8">
          <h3 className="font-semibold text-foreground mb-4">{t.whyThisScore}</h3>
          <p className="text-sm text-muted-foreground">
            {language === "en"
              ? "Factor details unavailable."
              : "Rincian faktor tidak tersedia."}
          </p>
        </div>
      )}

      {/* Action Button */}
      <Button onClick={handleDownloadReport} className="w-full h-12 gap-2">
        <Download className="w-5 h-5" />
        {language === "en" ? "Download Full Report" : "Unduh Laporan Lengkap"}
      </Button>
    </div>
  );
}
