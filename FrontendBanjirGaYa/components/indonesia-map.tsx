"use client";

import { useEffect, useRef, useState } from "react";
import { useLanguage } from "@/lib/language-context";

interface Region {
  id: string;
  name: string;
  nameId: string;
  path: string;
  cx: number;
  cy: number;
  riskLevel: "low" | "medium" | "high";
  floodHistory: number;
}

// JABODETABEK regions with detailed data
const jabodetabekRegions: Region[] = [
  {
    id: "tangerang",
    name: "Tangerang",
    nameId: "Tangerang",
    path: "M80,340 L140,300 L200,310 L210,360 L180,410 L110,420 L60,380 Z",
    cx: 135,
    cy: 360,
    riskLevel: "medium",
    floodHistory: 12,
  },
  {
    id: "tangerang-selatan",
    name: "South Tangerang",
    nameId: "Tangerang Selatan",
    path: "M110,420 L180,410 L220,440 L200,500 L140,510 L90,470 Z",
    cx: 155,
    cy: 460,
    riskLevel: "low",
    floodHistory: 5,
  },
  {
    id: "jakarta-barat",
    name: "West Jakarta",
    nameId: "Jakarta Barat",
    path: "M200,310 L260,280 L300,300 L290,350 L240,380 L200,360 Z",
    cx: 248,
    cy: 330,
    riskLevel: "high",
    floodHistory: 24,
  },
  {
    id: "jakarta-utara",
    name: "North Jakarta",
    nameId: "Jakarta Utara",
    path: "M260,220 L340,190 L420,210 L410,260 L340,290 L260,280 Z",
    cx: 340,
    cy: 245,
    riskLevel: "high",
    floodHistory: 35,
  },
  {
    id: "jakarta-pusat",
    name: "Central Jakarta",
    nameId: "Jakarta Pusat",
    path: "M300,300 L360,290 L400,320 L390,370 L340,390 L290,350 Z",
    cx: 345,
    cy: 340,
    riskLevel: "medium",
    floodHistory: 15,
  },
  {
    id: "jakarta-selatan",
    name: "South Jakarta",
    nameId: "Jakarta Selatan",
    path: "M220,440 L290,400 L380,420 L400,480 L340,530 L240,510 Z",
    cx: 310,
    cy: 465,
    riskLevel: "medium",
    floodHistory: 18,
  },
  {
    id: "jakarta-timur",
    name: "East Jakarta",
    nameId: "Jakarta Timur",
    path: "M400,320 L470,280 L540,310 L530,390 L460,420 L380,380 Z",
    cx: 460,
    cy: 350,
    riskLevel: "high",
    floodHistory: 28,
  },
  {
    id: "bekasi-kota",
    name: "Bekasi City",
    nameId: "Kota Bekasi",
    path: "M540,310 L620,280 L680,320 L660,400 L580,430 L530,390 Z",
    cx: 600,
    cy: 355,
    riskLevel: "high",
    floodHistory: 22,
  },
  {
    id: "bekasi-kab",
    name: "Bekasi Regency",
    nameId: "Kabupaten Bekasi",
    path: "M620,280 L720,250 L780,300 L760,400 L680,440 L620,400 Z",
    cx: 700,
    cy: 340,
    riskLevel: "medium",
    floodHistory: 14,
  },
  {
    id: "depok",
    name: "Depok",
    nameId: "Depok",
    path: "M340,530 L400,500 L480,530 L460,600 L380,620 L320,580 Z",
    cx: 400,
    cy: 560,
    riskLevel: "low",
    floodHistory: 8,
  },
  {
    id: "bogor-kota",
    name: "Bogor City",
    nameId: "Kota Bogor",
    path: "M320,620 L400,620 L440,680 L400,730 L340,720 L300,670 Z",
    cx: 370,
    cy: 675,
    riskLevel: "low",
    floodHistory: 6,
  },
  {
    id: "bogor-kab",
    name: "Bogor Regency",
    nameId: "Kabupaten Bogor",
    path: "M200,550 L320,580 L340,720 L300,780 L180,760 L120,680 L140,590 Z",
    cx: 230,
    cy: 670,
    riskLevel: "low",
    floodHistory: 4,
  },
];

export function IndonesiaMap() {
  const { language } = useLanguage();
  const containerRef = useRef<HTMLDivElement>(null);
  const [scrollProgress, setScrollProgress] = useState(0);
  const [hoveredRegion, setHoveredRegion] = useState<string | null>(null);
  const [visibleRegions, setVisibleRegions] = useState<Set<string>>(new Set());

  useEffect(() => {
    const handleScroll = () => {
      if (!containerRef.current) return;

      const rect = containerRef.current.getBoundingClientRect();
      const windowHeight = window.innerHeight;

      const visibleTop = Math.max(0, windowHeight - rect.top);
      const visibleBottom = Math.max(0, rect.bottom);
      const totalVisible = Math.min(visibleTop, visibleBottom, rect.height);

      const progress = Math.min(1, Math.max(0, totalVisible / rect.height));
      setScrollProgress(progress);

      const threshold = progress * jabodetabekRegions.length;
      const newVisible = new Set<string>();
      jabodetabekRegions.forEach((r, i) => {
        if (i < threshold) {
          newVisible.add(r.id);
        }
      });
      setVisibleRegions(newVisible);
    };

    window.addEventListener("scroll", handleScroll, { passive: true });
    handleScroll();
    return () => window.removeEventListener("scroll", handleScroll);
  }, []);

  const getRiskColor = (level: "low" | "medium" | "high", isHovered: boolean) => {
    const opacity = isHovered ? 0.95 : 0.75;
    switch (level) {
      case "high":
        return `rgba(180, 80, 60, ${opacity})`;
      case "medium":
        return `rgba(190, 160, 70, ${opacity})`;
      case "low":
        return `rgba(70, 130, 90, ${opacity})`;
    }
  };

  const labels = {
    en: {
      title: "JABODETABEK Flood Risk Map",
      subtitle: "Click on regions to explore flood risk levels across Greater Jakarta",
      high: "High Risk",
      medium: "Medium Risk",
      low: "Low Risk",
      floodEvents: "Flood events (5 years)",
      viewDetails: "View Details",
    },
    id: {
      title: "Peta Risiko Banjir JABODETABEK",
      subtitle: "Klik pada wilayah untuk melihat tingkat risiko banjir di Jabodetabek",
      high: "Risiko Tinggi",
      medium: "Risiko Sedang",
      low: "Risiko Rendah",
      floodEvents: "Kejadian banjir (5 tahun)",
      viewDetails: "Lihat Detail",
    },
  };

  const t = labels[language];
  const hoveredData = jabodetabekRegions.find((r) => r.id === hoveredRegion);

  return (
    <section ref={containerRef} className="py-20 px-4 sm:px-6 lg:px-8 overflow-hidden bg-muted/30">
      <div className="max-w-6xl mx-auto">
        {/* Section Header */}
        <div className="text-center mb-12">
          <h2 className="text-3xl sm:text-4xl font-semibold text-foreground mb-3 text-balance">
            {t.title}
          </h2>
          <p className="text-muted-foreground text-lg max-w-2xl mx-auto">{t.subtitle}</p>
        </div>

        {/* Map Container */}
        <div className="relative bg-card rounded-3xl border border-border p-4 sm:p-8 shadow-lg overflow-hidden">
          {/* Legend */}
          <div className="flex flex-wrap gap-4 sm:gap-6 mb-6 justify-center">
            <div className="flex items-center gap-2">
              <span className="w-4 h-4 rounded-full bg-risk-high" />
              <span className="text-sm text-muted-foreground">{t.high}</span>
            </div>
            <div className="flex items-center gap-2">
              <span className="w-4 h-4 rounded-full bg-risk-medium" />
              <span className="text-sm text-muted-foreground">{t.medium}</span>
            </div>
            <div className="flex items-center gap-2">
              <span className="w-4 h-4 rounded-full bg-risk-low" />
              <span className="text-sm text-muted-foreground">{t.low}</span>
            </div>
          </div>

          {/* SVG Map */}
          <div className="relative aspect-[4/3] sm:aspect-[16/9] w-full">
            <svg viewBox="0 0 900 800" className="w-full h-full" preserveAspectRatio="xMidYMid meet">
              {/* Ocean background - dominant */}
              <defs>
                <linearGradient id="seaGradient" x1="0%" y1="0%" x2="100%" y2="100%">
                  <stop offset="0%" stopColor="oklch(0.72 0.09 218)" />
                  <stop offset="50%" stopColor="oklch(0.68 0.11 215)" />
                  <stop offset="100%" stopColor="oklch(0.64 0.09 222)" />
                </linearGradient>
                <pattern id="waveLines" patternUnits="userSpaceOnUse" width="60" height="15">
                  <path
                    d="M0,7.5 Q15,2 30,7.5 T60,7.5"
                    fill="none"
                    stroke="rgba(255,255,255,0.12)"
                    strokeWidth="1"
                  />
                </pattern>
                <filter id="regionShadow">
                  <feDropShadow dx="0" dy="2" stdDeviation="3" floodOpacity="0.2" />
                </filter>
              </defs>

              {/* Full sea background */}
              <rect x="0" y="0" width="900" height="800" fill="url(#seaGradient)" rx="16" />

              {/* Wave pattern */}
              <rect x="0" y="0" width="900" height="800" fill="url(#waveLines)" />

              {/* Animated waves */}
              <g opacity="0.4">
                {[0, 1, 2, 3].map((i) => (
                  <path
                    key={i}
                    d={`M-50,${60 + i * 40} Q150,${40 + i * 40} 350,${60 + i * 40} T750,${60 + i * 40} T950,${60 + i * 40}`}
                    fill="none"
                    stroke="rgba(255,255,255,0.15)"
                    strokeWidth="2"
                    style={{
                      transform: `translateX(${Math.sin(scrollProgress * Math.PI * 2 + i) * 15}px)`,
                      transition: "transform 0.5s ease-out",
                    }}
                  />
                ))}
              </g>

              {/* Java Sea label */}
              <text
                x="700"
                y="100"
                fill="rgba(255,255,255,0.35)"
                fontSize="28"
                fontWeight="300"
                fontStyle="italic"
              >
                Laut Jawa
              </text>

              {/* Small islands */}
              <ellipse cx="120" cy="180" rx="25" ry="15" fill="rgba(90, 130, 90, 0.5)" />
              <ellipse cx="800" cy="150" rx="30" ry="18" fill="rgba(90, 130, 90, 0.5)" />
              <ellipse cx="850" cy="500" rx="20" ry="12" fill="rgba(90, 130, 90, 0.5)" />

              {/* JABODETABEK Regions */}
              <g filter="url(#regionShadow)">
                {jabodetabekRegions.map((region, index) => {
                  const isVisible = visibleRegions.has(region.id);
                  const isHovered = hoveredRegion === region.id;

                  return (
                    <g
                      key={region.id}
                      style={{
                        opacity: isVisible ? 1 : 0,
                        transform: isVisible ? "translateY(0) scale(1)" : "translateY(30px) scale(0.9)",
                        transition: `all 0.7s cubic-bezier(0.34, 1.56, 0.64, 1) ${index * 0.08}s`,
                        transformOrigin: `${region.cx}px ${region.cy}px`,
                      }}
                      onMouseEnter={() => setHoveredRegion(region.id)}
                      onMouseLeave={() => setHoveredRegion(null)}
                      className="cursor-pointer"
                    >
                      <path
                        d={region.path}
                        fill={getRiskColor(region.riskLevel, isHovered)}
                        stroke="rgba(255,255,255,0.6)"
                        strokeWidth={isHovered ? 3 : 1.5}
                        className="transition-all duration-200"
                        style={{
                          filter: isHovered ? "brightness(1.15)" : "none",
                        }}
                      />
                      {/* Region label */}
                      <text
                        x={region.cx}
                        y={region.cy}
                        textAnchor="middle"
                        dominantBaseline="middle"
                        className="pointer-events-none select-none"
                        style={{
                          fill: "rgba(255,255,255,0.95)",
                          fontSize: isHovered ? "13px" : "10px",
                          fontWeight: isHovered ? 600 : 500,
                          transition: "all 0.2s",
                          textShadow: "0 1px 3px rgba(0,0,0,0.4)",
                        }}
                      >
                        {language === "en" ? region.name.split(" ")[0] : region.nameId.split(" ")[0]}
                      </text>
                    </g>
                  );
                })}
              </g>

              {/* Coastline indicator */}
              <path
                d="M50,260 Q200,200 340,190 L420,210 Q550,200 720,250 L800,230"
                fill="none"
                stroke="rgba(255,255,255,0.25)"
                strokeWidth="2"
                strokeDasharray="8,4"
              />
            </svg>

            {/* Floating info card */}
            {hoveredData && (
              <div className="absolute top-4 right-4 bg-card/95 backdrop-blur-sm border border-border rounded-xl px-5 py-4 shadow-xl min-w-[200px]">
                <p className="font-semibold text-foreground text-lg">
                  {language === "en" ? hoveredData.name : hoveredData.nameId}
                </p>
                <div className="flex items-center gap-2 mt-2">
                  <span
                    className={`w-3 h-3 rounded-full ${
                      hoveredData.riskLevel === "high"
                        ? "bg-risk-high"
                        : hoveredData.riskLevel === "medium"
                        ? "bg-risk-medium"
                        : "bg-risk-low"
                    }`}
                  />
                  <span
                    className={`text-sm font-medium ${
                      hoveredData.riskLevel === "high"
                        ? "text-risk-high"
                        : hoveredData.riskLevel === "medium"
                        ? "text-risk-medium"
                        : "text-risk-low"
                    }`}
                  >
                    {hoveredData.riskLevel === "high"
                      ? t.high
                      : hoveredData.riskLevel === "medium"
                      ? t.medium
                      : t.low}
                  </span>
                </div>
                <p className="text-sm text-muted-foreground mt-2">
                  {t.floodEvents}: <span className="font-medium text-foreground">{hoveredData.floodHistory}</span>
                </p>
              </div>
            )}
          </div>
        </div>
      </div>
    </section>
  );
}
