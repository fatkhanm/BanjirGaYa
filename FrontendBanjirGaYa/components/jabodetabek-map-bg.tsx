"use client";

import { useEffect, useRef, useState } from "react";

interface Region {
  id: string;
  name: string;
  path: string;
  riskLevel: "low" | "medium" | "high";
}

// JABODETABEK regions with sea as dominant background
const regions: Region[] = [
  {
    id: "tangerang",
    name: "Tangerang",
    path: "M120,280 L180,250 L220,260 L230,300 L200,340 L140,350 L100,320 Z",
    riskLevel: "medium",
  },
  {
    id: "jakarta-barat",
    name: "Jakarta Barat",
    path: "M230,260 L280,240 L300,260 L290,300 L250,310 L230,300 Z",
    riskLevel: "high",
  },
  {
    id: "jakarta-utara",
    name: "Jakarta Utara",
    path: "M280,200 L350,180 L400,200 L390,240 L320,260 L280,240 Z",
    riskLevel: "high",
  },
  {
    id: "jakarta-pusat",
    name: "Jakarta Pusat",
    path: "M300,260 L340,250 L370,270 L360,310 L320,320 L290,300 Z",
    riskLevel: "medium",
  },
  {
    id: "jakarta-selatan",
    name: "Jakarta Selatan",
    path: "M290,310 L360,310 L400,350 L380,400 L300,410 L260,370 Z",
    riskLevel: "medium",
  },
  {
    id: "jakarta-timur",
    name: "Jakarta Timur",
    path: "M370,270 L430,240 L480,270 L470,330 L420,360 L360,310 Z",
    riskLevel: "high",
  },
  {
    id: "bekasi",
    name: "Bekasi",
    path: "M480,270 L560,250 L620,290 L600,370 L520,400 L470,360 Z",
    riskLevel: "high",
  },
  {
    id: "depok",
    name: "Depok",
    path: "M300,410 L380,400 L440,430 L420,490 L340,510 L280,470 Z",
    riskLevel: "low",
  },
  {
    id: "bogor",
    name: "Bogor",
    path: "M280,470 L340,510 L420,520 L480,560 L440,620 L320,640 L220,590 L200,520 Z",
    riskLevel: "low",
  },
];

export function JabodetabekMapBg() {
  const containerRef = useRef<HTMLDivElement>(null);
  const [scrollY, setScrollY] = useState(0);
  const [isVisible, setIsVisible] = useState(false);

  useEffect(() => {
    setIsVisible(true);
    
    const handleScroll = () => {
      setScrollY(window.scrollY);
    };

    window.addEventListener("scroll", handleScroll, { passive: true });
    return () => window.removeEventListener("scroll", handleScroll);
  }, []);

  const getRiskColor = (level: "low" | "medium" | "high") => {
    switch (level) {
      case "high":
        return "rgba(180, 90, 70, 0.6)";
      case "medium":
        return "rgba(180, 150, 80, 0.5)";
      case "low":
        return "rgba(90, 140, 100, 0.5)";
    }
  };

  // Calculate parallax offset
  const parallaxOffset = scrollY * 0.3;

  return (
    <div
      ref={containerRef}
      className="absolute inset-0 overflow-hidden pointer-events-none"
      aria-hidden="true"
    >
      <svg
        viewBox="0 0 800 800"
        className="absolute w-[150%] h-[150%] -top-[25%] -left-[25%] lg:w-[120%] lg:h-[120%] lg:-top-[10%] lg:-left-[10%]"
        style={{
          transform: `translateY(${parallaxOffset}px)`,
          transition: "transform 0.1s linear",
        }}
        preserveAspectRatio="xMidYMid slice"
      >
        {/* Large ocean background - dominant */}
        <defs>
          <linearGradient id="oceanGradient" x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor="oklch(0.75 0.08 220)" />
            <stop offset="50%" stopColor="oklch(0.70 0.10 215)" />
            <stop offset="100%" stopColor="oklch(0.65 0.08 225)" />
          </linearGradient>
          <linearGradient id="landGradient" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stopColor="oklch(0.55 0.08 145)" />
            <stop offset="100%" stopColor="oklch(0.45 0.10 135)" />
          </linearGradient>
          <filter id="glow">
            <feGaussianBlur stdDeviation="3" result="coloredBlur" />
            <feMerge>
              <feMergeNode in="coloredBlur" />
              <feMergeNode in="SourceGraphic" />
            </feMerge>
          </filter>
          <pattern id="wavePattern" patternUnits="userSpaceOnUse" width="100" height="20">
            <path
              d="M0,10 Q25,0 50,10 T100,10"
              fill="none"
              stroke="rgba(255,255,255,0.1)"
              strokeWidth="1"
            />
          </pattern>
        </defs>

        {/* Full ocean background */}
        <rect x="0" y="0" width="800" height="800" fill="url(#oceanGradient)" />

        {/* Wave pattern overlay */}
        <rect x="0" y="0" width="800" height="800" fill="url(#wavePattern)" opacity="0.5" />

        {/* Animated wave lines */}
        <g className="waves" opacity="0.3">
          {[0, 1, 2, 3, 4].map((i) => (
            <path
              key={i}
              d={`M-50,${100 + i * 30} Q150,${80 + i * 30} 350,${100 + i * 30} T750,${100 + i * 30} T1150,${100 + i * 30}`}
              fill="none"
              stroke="rgba(255,255,255,0.15)"
              strokeWidth="2"
              style={{
                transform: `translateX(${Math.sin((scrollY * 0.01) + i) * 20}px)`,
                transition: "transform 0.3s ease-out",
              }}
            />
          ))}
        </g>

        {/* Java Sea label */}
        <text
          x="600"
          y="120"
          fill="rgba(255,255,255,0.3)"
          fontSize="24"
          fontWeight="300"
          fontStyle="italic"
        >
          Laut Jawa
        </text>

        {/* Small islands in the sea */}
        <ellipse cx="150" cy="150" rx="20" ry="12" fill="rgba(90, 140, 100, 0.4)" />
        <ellipse cx="680" cy="180" rx="25" ry="15" fill="rgba(90, 140, 100, 0.4)" />
        <ellipse cx="720" cy="350" rx="15" ry="10" fill="rgba(90, 140, 100, 0.4)" />

        {/* JABODETABEK Regions with animation */}
        <g filter="url(#glow)">
          {regions.map((region, index) => (
            <path
              key={region.id}
              d={region.path}
              fill={getRiskColor(region.riskLevel)}
              stroke="rgba(255,255,255,0.4)"
              strokeWidth="1.5"
              style={{
                opacity: isVisible ? 1 : 0,
                transform: isVisible ? "scale(1)" : "scale(0.9)",
                transformOrigin: "center",
                transition: `all 0.8s cubic-bezier(0.34, 1.56, 0.64, 1) ${index * 0.1}s`,
              }}
            />
          ))}
        </g>

        {/* Region labels - subtle */}
        {regions.map((region, index) => {
          // Calculate centroid for label placement
          const pathParts = region.path.match(/[ML]\s*(\d+),(\d+)/g) || [];
          let sumX = 0, sumY = 0;
          pathParts.forEach(part => {
            const match = part.match(/(\d+),(\d+)/);
            if (match) {
              sumX += parseInt(match[1]);
              sumY += parseInt(match[2]);
            }
          });
          const cx = sumX / pathParts.length;
          const cy = sumY / pathParts.length;

          return (
            <text
              key={`label-${region.id}`}
              x={cx}
              y={cy}
              fill="rgba(255,255,255,0.7)"
              fontSize="10"
              fontWeight="500"
              textAnchor="middle"
              dominantBaseline="middle"
              style={{
                opacity: isVisible ? 1 : 0,
                transition: `opacity 0.8s ease ${0.5 + index * 0.1}s`,
                textShadow: "0 1px 3px rgba(0,0,0,0.5)",
              }}
            >
              {region.name}
            </text>
          );
        })}

        {/* Coastline emphasis */}
        <path
          d="M80,200 Q200,180 280,200 L350,180 Q420,170 500,200 L600,180 Q700,200 780,180"
          fill="none"
          stroke="rgba(255,255,255,0.2)"
          strokeWidth="3"
          strokeDasharray="5,5"
        />
      </svg>
    </div>
  );
}
