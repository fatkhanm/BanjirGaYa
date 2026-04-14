"use client";

import { MapPin, ExternalLink } from "lucide-react";

interface MapPlaceholderProps {
  address?: string;
  lat?: number;
  lng?: number;
}

export function MapPlaceholder({ address, lat, lng }: MapPlaceholderProps) {
  const hasCoords = lat !== undefined && lng !== undefined;
  const mapsUrl = hasCoords
    ? `https://www.google.com/maps?q=${lat},${lng}`
    : undefined;

  return (
    <div className="relative w-full h-full min-h-[400px] bg-secondary rounded-2xl overflow-hidden">
      {/* Grid Pattern */}
      <div
        className="absolute inset-0 opacity-30"
        style={{
          backgroundImage: `
            linear-gradient(to right, var(--border) 1px, transparent 1px),
            linear-gradient(to bottom, var(--border) 1px, transparent 1px)
          `,
          backgroundSize: "40px 40px",
        }}
      />

      {/* Center Marker */}
      <div className="absolute inset-0 flex items-center justify-center">
        <div className="relative">
          {/* Pulse Ring */}
          <div className="absolute inset-0 w-16 h-16 -translate-x-1/2 -translate-y-1/2 left-1/2 top-1/2">
            <div className="absolute inset-0 bg-risk-high/20 rounded-full animate-ping" />
          </div>

          {/* Pin */}
          <div className="relative w-12 h-12 bg-risk-high rounded-full flex items-center justify-center shadow-lg">
            <MapPin className="w-6 h-6 text-white" />
          </div>

          {/* Pin Shadow */}
          <div className="absolute -bottom-2 left-1/2 -translate-x-1/2 w-6 h-2 bg-foreground/10 rounded-full blur-sm" />
        </div>
      </div>

      {/* Coordinates badge */}
      {hasCoords && (
        <div className="absolute top-4 right-4">
          <span className="px-3 py-1.5 bg-card/90 backdrop-blur-sm rounded-lg text-xs text-muted-foreground border border-border font-mono">
            {lat!.toFixed(5)}, {lng!.toFixed(5)}
          </span>
        </div>
      )}

      {/* Address Label */}
      {address && (
        <div className="absolute bottom-4 left-4 right-4">
          <div className="bg-card/90 backdrop-blur-sm rounded-xl p-4 border border-border">
            <p className="text-sm text-muted-foreground">Location</p>
            <p className="text-foreground font-medium truncate">{address}</p>
            {mapsUrl && (
              <a
                href={mapsUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-1 text-xs text-primary mt-1 hover:underline"
              >
                <ExternalLink className="w-3 h-3" />
                Open in Google Maps
              </a>
            )}
          </div>
        </div>
      )}

      {/* Map Label */}
      <div className="absolute top-4 left-4">
        <span className="px-3 py-1.5 bg-card/90 backdrop-blur-sm rounded-lg text-xs text-muted-foreground border border-border">
          Map View
        </span>
      </div>
    </div>
  );
}
