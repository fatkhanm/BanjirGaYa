"use client";

import { useLanguage } from "@/lib/language-context";
import { MapPin, Database, Shield, Home, CheckCircle2 } from "lucide-react";

export function StepsSection() {
  const { t, language } = useLanguage();

  const steps = [
    {
      icon: MapPin,
      number: "1",
      title: t.step1Title,
      description: t.step1Desc,
    },
    {
      icon: Database,
      number: "2",
      title: t.step2Title,
      description: t.step2Desc,
    },
    {
      icon: Shield,
      number: "3",
      title: t.step3Title,
      description: t.step3Desc,
    },
  ];

  const benefits = language === "en" ? [
    "Instant flood risk assessment",
    "Historical flood data analysis",
    "Elevation and terrain mapping",
    "Nearby water body detection",
    "Property value impact insights",
    "Neighborhood comparison",
  ] : [
    "Penilaian risiko banjir instan",
    "Analisis data banjir historis",
    "Pemetaan elevasi dan medan",
    "Deteksi badan air terdekat",
    "Wawasan dampak nilai properti",
    "Perbandingan lingkungan",
  ];

  return (
    <section id="how-it-works" className="py-24 px-4 sm:px-6 lg:px-8 bg-secondary/30">
      <div className="max-w-6xl mx-auto">
        {/* Section Header */}
        <div className="text-center mb-16">
          <span className="inline-block px-4 py-1.5 rounded-full bg-primary/10 text-primary text-sm font-medium mb-4">
            {language === "en" ? "Simple Process" : "Proses Sederhana"}
          </span>
          <h2 className="text-3xl sm:text-4xl font-bold text-foreground mb-4 text-balance">
            {t.howItWorks}
          </h2>
          <p className="text-muted-foreground text-lg max-w-2xl mx-auto">
            {language === "en" 
              ? "Three simple steps to protect your property investment"
              : "Tiga langkah sederhana untuk melindungi investasi properti Anda"}
          </p>
        </div>

        {/* Steps Grid */}
        <div className="grid md:grid-cols-3 gap-6 mb-20">
          {steps.map((step, index) => (
            <div
              key={step.number}
              className="relative bg-card rounded-2xl p-8 border border-border hover:border-primary/30 hover:shadow-lg transition-all duration-300 group"
            >
              {/* Connector Line */}
              {index < steps.length - 1 && (
                <div className="hidden md:block absolute top-1/2 -right-3 w-6 h-0.5 bg-border" />
              )}

              {/* Step Number */}
              <span className="absolute top-6 right-6 text-5xl font-bold text-muted/30 group-hover:text-primary/20 transition-colors">
                {step.number}
              </span>

              {/* Icon */}
              <div className="w-14 h-14 rounded-2xl bg-primary/10 flex items-center justify-center mb-6 group-hover:bg-primary/20 transition-colors">
                <step.icon className="w-7 h-7 text-primary" />
              </div>

              {/* Content */}
              <h3 className="text-xl font-semibold text-foreground mb-3">
                {step.title}
              </h3>
              <p className="text-muted-foreground leading-relaxed">
                {step.description}
              </p>
            </div>
          ))}
        </div>

        {/* Benefits Section */}
        <div className="bg-card rounded-3xl border border-border p-8 sm:p-12">
          <div className="grid lg:grid-cols-2 gap-12 items-center">
            <div>
              <div className="inline-flex items-center gap-2 px-3 py-1.5 rounded-full bg-accent/20 mb-6">
                <Home className="w-4 h-4 text-accent-foreground" />
                <span className="text-sm font-medium text-accent-foreground">
                  {language === "en" ? "For Home Seekers" : "Untuk Pencari Rumah"}
                </span>
              </div>
              <h3 className="text-2xl sm:text-3xl font-bold text-foreground mb-4 text-balance">
                {language === "en" 
                  ? "Everything You Need to Make an Informed Decision"
                  : "Semua yang Anda Butuhkan untuk Keputusan yang Tepat"}
              </h3>
              <p className="text-muted-foreground leading-relaxed">
                {language === "en"
                  ? "Our comprehensive flood risk analysis helps you understand the true risk of any property in Indonesia before making your investment."
                  : "Analisis risiko banjir komprehensif kami membantu Anda memahami risiko sebenarnya dari properti manapun di Indonesia sebelum berinvestasi."}
              </p>
            </div>
            <div className="grid sm:grid-cols-2 gap-4">
              {benefits.map((benefit, index) => (
                <div key={index} className="flex items-start gap-3">
                  <CheckCircle2 className="w-5 h-5 text-primary mt-0.5 shrink-0" />
                  <span className="text-foreground text-sm">{benefit}</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
