"use client";

import { Header } from "@/components/header";
import { Footer } from "@/components/footer";
import { useLanguage } from "@/lib/language-context";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Check, Zap, Crown, Gift } from "lucide-react";
import Link from "next/link";

export default function PricingPage() {
  const { t, language } = useLanguage();

  const plans = [
    {
      name: t.singleCheck,
      description: t.singleCheckDesc,
      price: 25000,
      originalPrice: null,
      analyses: 1,
      icon: Zap,
      popular: false,
      features: language === "en" ? [
        "Complete flood risk analysis",
        "Detailed PDF report",
        "Historical flood data (5 years)",
        "Elevation mapping",
      ] : [
        "Analisis risiko banjir lengkap",
        "Laporan PDF detail",
        "Data banjir historis (5 tahun)",
        "Pemetaan elevasi",
      ],
    },
    {
      name: t.bundlePack,
      description: t.bundlePackDesc,
      price: 100000,
      originalPrice: 125000,
      analyses: 5,
      icon: Crown,
      popular: true,
      badge: t.mostPopular,
      features: language === "en" ? [
        "5 flood risk analyses",
        "Detailed PDF reports",
        "Historical flood data (10 years)",
        "Elevation mapping",
        "Neighborhood comparison",
        "Priority support",
      ] : [
        "5 analisis risiko banjir",
        "Laporan PDF detail",
        "Data banjir historis (10 tahun)",
        "Pemetaan elevasi",
        "Perbandingan lingkungan",
        "Dukungan prioritas",
      ],
    },
    {
      name: t.premiumPack,
      description: t.premiumPackDesc,
      price: 350000,
      originalPrice: 500000,
      analyses: 20,
      icon: Crown,
      popular: false,
      badge: t.bestValue,
      features: language === "en" ? [
        "20 flood risk analyses",
        "Detailed PDF reports",
        "Historical flood data (15 years)",
        "Elevation mapping",
        "Neighborhood comparison",
        "Property value insights",
        "API access",
        "Dedicated support",
      ] : [
        "20 analisis risiko banjir",
        "Laporan PDF detail",
        "Data banjir historis (15 tahun)",
        "Pemetaan elevasi",
        "Perbandingan lingkungan",
        "Wawasan nilai properti",
        "Akses API",
        "Dukungan khusus",
      ],
    },
  ];

  const formatPrice = (price: number) => {
    return new Intl.NumberFormat("id-ID").format(price);
  };

  return (
    <div className="min-h-screen bg-background">
      <Header />
      <main className="pt-24 pb-16 px-4 sm:px-6 lg:px-8">
        <div className="max-w-6xl mx-auto">
          {/* Header */}
          <div className="text-center mb-16">
            <h1 className="text-4xl sm:text-5xl font-bold text-foreground mb-4 text-balance">
              {t.pricingTitle}
            </h1>
            <p className="text-lg text-muted-foreground max-w-2xl mx-auto">
              {t.pricingSubtitle}
            </p>
            
            {/* Free check badge */}
            <div className="inline-flex items-center gap-2 mt-6 px-4 py-2 rounded-full bg-primary/10 text-primary">
              <Gift className="w-5 h-5" />
              <span className="font-medium">{t.firstCheckFree}</span>
            </div>
          </div>

          {/* Pricing Cards */}
          <div className="grid md:grid-cols-3 gap-6 lg:gap-8">
            {plans.map((plan, index) => (
              <Card
                key={index}
                className={`relative flex flex-col ${
                  plan.popular
                    ? "border-primary shadow-lg scale-105 z-10"
                    : "border-border"
                }`}
              >
                {plan.badge && (
                  <div className="absolute -top-3 left-1/2 -translate-x-1/2">
                    <span className={`px-3 py-1 rounded-full text-xs font-semibold ${
                      plan.popular 
                        ? "bg-primary text-primary-foreground" 
                        : "bg-accent text-accent-foreground"
                    }`}>
                      {plan.badge}
                    </span>
                  </div>
                )}
                
                <CardHeader className="text-center pb-2">
                  <div className={`w-12 h-12 rounded-xl mx-auto mb-4 flex items-center justify-center ${
                    plan.popular ? "bg-primary text-primary-foreground" : "bg-secondary text-foreground"
                  }`}>
                    <plan.icon className="w-6 h-6" />
                  </div>
                  <CardTitle className="text-xl">{plan.name}</CardTitle>
                  <CardDescription>{plan.description}</CardDescription>
                </CardHeader>
                
                <CardContent className="flex-1">
                  <div className="text-center mb-6">
                    {plan.originalPrice && (
                      <p className="text-sm text-muted-foreground line-through">
                        Rp{formatPrice(plan.originalPrice)}
                      </p>
                    )}
                    <p className="text-4xl font-bold text-foreground">
                      Rp{formatPrice(plan.price)}
                    </p>
                    <p className="text-sm text-muted-foreground mt-1">
                      {plan.analyses > 1 
                        ? `${plan.analyses} ${language === "en" ? "analyses" : "analisis"}` 
                        : t.perAnalysis}
                    </p>
                    {plan.analyses > 1 && (
                      <p className="text-xs text-primary mt-1">
                        Rp{formatPrice(Math.round(plan.price / plan.analyses))} {t.perAnalysis}
                      </p>
                    )}
                  </div>
                  
                  <div className="space-y-3">
                    <p className="text-sm font-medium text-foreground">{t.includes}:</p>
                    <ul className="space-y-2">
                      {plan.features.map((feature, featureIndex) => (
                        <li key={featureIndex} className="flex items-start gap-2 text-sm text-muted-foreground">
                          <Check className="w-4 h-4 text-primary flex-shrink-0 mt-0.5" />
                          <span>{feature}</span>
                        </li>
                      ))}
                    </ul>
                  </div>
                </CardContent>
                
                <CardFooter>
                  <Button 
                    asChild
                    className="w-full h-12" 
                    variant={plan.popular ? "default" : "outline"}
                  >
                    <Link href="/">
                      {t.getStarted}
                    </Link>
                  </Button>
                </CardFooter>
              </Card>
            ))}
          </div>

          {/* FAQ or additional info */}
          <div className="mt-16 text-center">
            <p className="text-muted-foreground">
              {language === "en" 
                ? "Need custom pricing for enterprise? " 
                : "Butuh harga khusus untuk perusahaan? "}
              <a href="mailto:contact@banjirgaya.id" className="text-primary hover:underline">
                {language === "en" ? "Contact us" : "Hubungi kami"}
              </a>
            </p>
          </div>
        </div>
      </main>
      <Footer />
    </div>
  );
}
