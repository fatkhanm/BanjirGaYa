"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useLanguage } from "@/lib/language-context";
import { useRequests } from "@/lib/request-context";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { JabodetabekMapBg } from "@/components/jabodetabek-map-bg";
import { RequestCartModal } from "@/components/request-cart-modal";
import { ArrowRight, Search, Home, Shield, MapPin, Building2, CheckCircle2, Plus, ShoppingCart } from "lucide-react";

export function HeroSection() {
  const { t, language } = useLanguage();
  const { requests, freeRemaining, addRequest } = useRequests();
  const router = useRouter();
  const [address, setAddress] = useState("");
  const [showCart, setShowCart] = useState(false);

  const handleAnalyze = () => {
    if (!address.trim()) return;
    const trimmed = address.trim();
    setAddress("");

    if (requests.length < freeRemaining) {
      // This address is within the free quota — go directly to the result page.
      router.push(`/result?address=${encodeURIComponent(trimmed)}`);
    } else {
      // Adding this address would exceed the free quota — add to cart.
      addRequest(trimmed);
      setShowCart(true);
    }
  };

  const handleAddToList = () => {
    if (!address.trim()) return;
    addRequest(address.trim());
    setAddress("");
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter") {
      handleAnalyze();
    }
  };

  const features = language === "en" ? [
    "Historical flood data analysis",
    "Real-time risk assessment",
    "Neighborhood comparison",
  ] : [
    "Analisis data banjir historis",
    "Penilaian risiko real-time",
    "Perbandingan lingkungan",
  ];

  return (
    <section className="relative min-h-screen flex items-center pt-16 overflow-hidden">
      {/* JABODETABEK Map Background */}
      <JabodetabekMapBg />

      {/* Overlay gradient for readability */}
      <div className="absolute inset-0 bg-gradient-to-r from-background/95 via-background/80 to-background/40 lg:to-transparent" />
      <div className="absolute inset-0 bg-gradient-to-t from-background via-transparent to-background/50" />

      <div className="relative z-10 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-12 lg:py-20 w-full">
        <div className="grid lg:grid-cols-2 gap-12 lg:gap-16 items-center">
          {/* Left Content */}
          <div className="space-y-8">
            {/* Badge */}
            <div className="inline-flex items-center gap-2 px-4 py-2 rounded-full bg-card/90 backdrop-blur-sm border border-border shadow-sm">
              <Shield className="w-4 h-4 text-primary" />
              <span className="text-sm text-muted-foreground">
                {language === "en" ? "JABODETABEK Flood Risk Analysis" : "Analisis Risiko Banjir JABODETABEK"}
              </span>
            </div>

            {/* Main Title */}
            <h1 className="text-4xl sm:text-5xl lg:text-6xl font-bold text-foreground leading-tight text-balance">
              {t.heroTitle}
            </h1>

            {/* Subtitle */}
            <p className="text-lg sm:text-xl text-muted-foreground max-w-lg leading-relaxed">
              {t.heroSubtitle}
            </p>

            {/* Feature checklist */}
            <ul className="space-y-3">
              {features.map((feature, index) => (
                <li key={index} className="flex items-center gap-3">
                  <CheckCircle2 className="w-5 h-5 text-primary flex-shrink-0" />
                  <span className="text-foreground/80">{feature}</span>
                </li>
              ))}
            </ul>

            {/* Search Input */}
            <div className="space-y-3 max-w-xl">
              <div className="flex flex-col sm:flex-row gap-3">
                <div className="relative flex-1">
                  <Search className="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-muted-foreground" />
                  <Input
                    type="text"
                    placeholder={t.inputPlaceholder}
                    value={address}
                    onChange={(e) => setAddress(e.target.value)}
                    onKeyDown={handleKeyDown}
                    className="pl-12 h-14 text-base bg-card/90 backdrop-blur-sm border-border rounded-xl shadow-sm"
                  />
                </div>
                <div className="flex gap-2">
                  <Button
                    type="button"
                    onClick={handleAnalyze}
                    disabled={!address.trim()}
                    size="lg"
                    className="h-14 px-6 rounded-xl gap-2 text-base shadow-md hover:shadow-lg transition-shadow flex-1 sm:flex-none disabled:opacity-50 disabled:cursor-not-allowed disabled:shadow-none"
                  >
                    {t.analyzeButton}
                    <ArrowRight className="w-5 h-5" />
                  </Button>
                </div>
              </div>
              
              {/* Add to list button and cart indicator */}
              <div className="flex items-center justify-between">
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={handleAddToList}
                  disabled={!address.trim()}
                  className="gap-2 text-muted-foreground hover:text-foreground"
                >
                  <Plus className="w-4 h-4" />
                  {t.addToList}
                </Button>
                
                {requests.length > 0 && (
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setShowCart(true)}
                    className="gap-2"
                  >
                    <ShoppingCart className="w-4 h-4" />
                    {requests.length} {language === "en" ? "address" : "alamat"}{requests.length > 1 ? (language === "en" ? "es" : "") : ""}
                  </Button>
                )}
              </div>

              {/* Free checks remaining note */}
              {freeRemaining > 0 && (
                <p className="text-sm text-primary font-medium">
                  {freeRemaining === 1
                    ? t.firstCheckFree
                    : language === "en"
                    ? `${freeRemaining} free checks remaining!`
                    : `${freeRemaining} cek gratis tersisa!`}
                </p>
              )}
            </div>
          </div>

          {/* Right Visual - Property Cards (Desktop only) */}
          <div className="hidden lg:block relative">
            <div className="relative w-full aspect-square max-w-lg mx-auto">
              {/* Floating Property Cards */}
              <div className="absolute top-0 left-0 w-56 bg-card/95 backdrop-blur-sm rounded-2xl border border-border p-4 shadow-xl animate-float">
                <div className="flex items-center gap-3 mb-3">
                  <div className="w-10 h-10 rounded-xl bg-risk-low/20 flex items-center justify-center">
                    <Home className="w-5 h-5 text-risk-low" />
                  </div>
                  <div>
                    <p className="font-semibold text-foreground text-sm">Menteng</p>
                    <p className="text-xs text-muted-foreground">Jakarta Pusat</p>
                  </div>
                </div>
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <span className="w-2 h-2 rounded-full bg-risk-low" />
                    <span className="text-xs font-medium text-risk-low">
                      {language === "en" ? "Low Risk" : "Risiko Rendah"}
                    </span>
                  </div>
                  <span className="text-xs text-muted-foreground">Score: 25</span>
                </div>
              </div>

              <div className="absolute top-32 right-0 w-60 bg-card/95 backdrop-blur-sm rounded-2xl border border-border p-4 shadow-xl animate-float-delayed">
                <div className="flex items-center gap-3 mb-3">
                  <div className="w-10 h-10 rounded-xl bg-risk-high/20 flex items-center justify-center">
                    <Building2 className="w-5 h-5 text-risk-high" />
                  </div>
                  <div>
                    <p className="font-semibold text-foreground text-sm">Kampung Melayu</p>
                    <p className="text-xs text-muted-foreground">Jakarta Timur</p>
                  </div>
                </div>
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <span className="w-2 h-2 rounded-full bg-risk-high" />
                    <span className="text-xs font-medium text-risk-high">
                      {language === "en" ? "High Risk" : "Risiko Tinggi"}
                    </span>
                  </div>
                  <span className="text-xs text-muted-foreground">Score: 85</span>
                </div>
              </div>

              <div className="absolute bottom-16 left-8 w-52 bg-card/95 backdrop-blur-sm rounded-2xl border border-border p-4 shadow-xl animate-float-slow">
                <div className="flex items-center gap-3 mb-3">
                  <div className="w-10 h-10 rounded-xl bg-risk-medium/20 flex items-center justify-center">
                    <MapPin className="w-5 h-5 text-risk-medium" />
                  </div>
                  <div>
                    <p className="font-semibold text-foreground text-sm">Kelapa Gading</p>
                    <p className="text-xs text-muted-foreground">Jakarta Utara</p>
                  </div>
                </div>
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <span className="w-2 h-2 rounded-full bg-risk-medium" />
                    <span className="text-xs font-medium text-risk-medium">
                      {language === "en" ? "Medium Risk" : "Risiko Sedang"}
                    </span>
                  </div>
                  <span className="text-xs text-muted-foreground">Score: 55</span>
                </div>
              </div>

              {/* Location indicator */}
              <div className="absolute bottom-0 right-8 flex items-center gap-2 text-sm text-muted-foreground bg-card/80 backdrop-blur-sm px-3 py-2 rounded-lg border border-border">
                <MapPin className="w-4 h-4 text-primary" />
                <span>{language === "en" ? "Viewing: JABODETABEK Region" : "Melihat: Wilayah JABODETABEK"}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Request Cart Modal */}
      <RequestCartModal open={showCart} onOpenChange={setShowCart} />

      <style jsx>{`
        @keyframes float {
          0%, 100% { transform: translateY(0px); }
          50% { transform: translateY(-12px); }
        }
        @keyframes float-delayed {
          0%, 100% { transform: translateY(0px); }
          50% { transform: translateY(-18px); }
        }
        @keyframes float-slow {
          0%, 100% { transform: translateY(0px); }
          50% { transform: translateY(-10px); }
        }
        .animate-float {
          animation: float 4s ease-in-out infinite;
        }
        .animate-float-delayed {
          animation: float-delayed 5s ease-in-out infinite;
          animation-delay: 0.5s;
        }
        .animate-float-slow {
          animation: float-slow 6s ease-in-out infinite;
          animation-delay: 1s;
        }
      `}</style>
    </section>
  );
}
