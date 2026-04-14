"use client";

import { createContext, useContext, useState, type ReactNode } from "react";

type Language = "en" | "id";

interface Translations {
  // Navigation
  home: string;
  about: string;
  pricing: string;
  
  // Hero
  heroTitle: string;
  heroSubtitle: string;
  inputPlaceholder: string;
  analyzeButton: string;
  addToList: string;
  
  // How it works
  howItWorks: string;
  step1Title: string;
  step1Desc: string;
  step2Title: string;
  step2Desc: string;
  step3Title: string;
  step3Desc: string;
  
  // Results
  riskScore: string;
  riskLevel: string;
  high: string;
  medium: string;
  low: string;
  whyThisScore: string;
  nearRiver: string;
  lowElevation: string;
  floodHistory: string;
  viewDetailedReport: string;
  checkAnotherLocation: string;
  
  // Paywall / Cart
  paywallTitle: string;
  paywallText: string;
  paywallLimitTitle: string;
  paywallLimitText: string;
  payAndContinue: string;
  back: string;
  yourRequests: string;
  addMoreAddresses: string;
  proceedToPayment: string;
  freeCheck: string;
  total: string;
  remove: string;
  emptyCart: string;
  firstCheckFree: string;
  
  // Pricing page
  pricingTitle: string;
  pricingSubtitle: string;
  perAnalysis: string;
  singleCheck: string;
  singleCheckDesc: string;
  bundlePack: string;
  bundlePackDesc: string;
  premiumPack: string;
  premiumPackDesc: string;
  mostPopular: string;
  bestValue: string;
  includes: string;
  getStarted: string;
  
  // Footer
  footerText: string;
}

const translations: Record<Language, Translations> = {
  en: {
    home: "Home",
    about: "About",
    pricing: "Pricing",
    heroTitle: "Find Your Dream Home Without the Flood Nightmare",
    heroSubtitle: "Make smarter property decisions with Indonesia's most comprehensive flood risk analysis. Know before you buy or rent.",
    inputPlaceholder: "Paste property link or enter address",
    analyzeButton: "Analyze Flood Risk",
    addToList: "Add to List",
    howItWorks: "How It Works",
    step1Title: "Enter Address",
    step1Desc: "Paste a property link or type the address you want to check",
    step2Title: "We Analyze Data",
    step2Desc: "Our system processes flood data, elevation, and historical records",
    step3Title: "Get Risk Score",
    step3Desc: "Receive a comprehensive flood risk assessment instantly",
    riskScore: "Risk Score",
    riskLevel: "Risk Level",
    high: "HIGH",
    medium: "MEDIUM",
    low: "LOW",
    whyThisScore: "Why this score?",
    nearRiver: "Near river or water body",
    lowElevation: "Low elevation area",
    floodHistory: "Previous flood incidents recorded",
    viewDetailedReport: "View Detailed Report",
    checkAnotherLocation: "Check Another Location",
    paywallTitle: "Review Your Requests",
    paywallText: "Add multiple addresses and pay once for all analyses",
    paywallLimitTitle: "Free Limit Reached",
    paywallLimitText: "You've used your free analysis. Purchase a plan to continue checking flood risk.",
    payAndContinue: "Pay & Analyze All",
    back: "Back",
    yourRequests: "Your Requests",
    addMoreAddresses: "Add More Addresses",
    proceedToPayment: "Proceed to Payment",
    freeCheck: "FREE",
    total: "Total",
    remove: "Remove",
    emptyCart: "No addresses added yet",
    firstCheckFree: "First check is free!",
    pricingTitle: "Simple, Transparent Pricing",
    pricingSubtitle: "Choose the plan that works for you. First analysis is always free.",
    perAnalysis: "per analysis",
    singleCheck: "Single Check",
    singleCheckDesc: "Perfect for checking one property",
    bundlePack: "Bundle Pack",
    bundlePackDesc: "For serious property hunters",
    premiumPack: "Premium Pack",
    premiumPackDesc: "For real estate professionals",
    mostPopular: "Most Popular",
    bestValue: "Best Value",
    includes: "Includes",
    getStarted: "Get Started",
    footerText: "Making property decisions safer in Indonesia",
  },
  id: {
    home: "Beranda",
    about: "Tentang",
    pricing: "Harga",
    heroTitle: "Temukan Rumah Impian Tanpa Mimpi Buruk Banjir",
    heroSubtitle: "Buat keputusan properti lebih cerdas dengan analisis risiko banjir terlengkap di Indonesia. Ketahui sebelum membeli atau menyewa.",
    inputPlaceholder: "Tempel link properti atau masukkan alamat",
    analyzeButton: "Analisis Risiko Banjir",
    addToList: "Tambah ke Daftar",
    howItWorks: "Cara Kerja",
    step1Title: "Masukkan Alamat",
    step1Desc: "Tempel link properti atau ketik alamat yang ingin dicek",
    step2Title: "Kami Analisis Data",
    step2Desc: "Sistem kami memproses data banjir, elevasi, dan catatan historis",
    step3Title: "Dapatkan Skor Risiko",
    step3Desc: "Terima penilaian risiko banjir komprehensif secara instan",
    riskScore: "Skor Risiko",
    riskLevel: "Tingkat Risiko",
    high: "TINGGI",
    medium: "SEDANG",
    low: "RENDAH",
    whyThisScore: "Mengapa skor ini?",
    nearRiver: "Dekat sungai atau badan air",
    lowElevation: "Area dengan elevasi rendah",
    floodHistory: "Riwayat banjir tercatat sebelumnya",
    viewDetailedReport: "Lihat Laporan Detail",
    checkAnotherLocation: "Cek Lokasi Lain",
    paywallTitle: "Tinjau Permintaan Anda",
    paywallText: "Tambahkan beberapa alamat dan bayar sekali untuk semua analisis",
    paywallLimitTitle: "Batas Gratis Tercapai",
    paywallLimitText: "Anda telah menggunakan analisis gratis. Beli paket untuk terus mengecek risiko banjir.",
    payAndContinue: "Bayar & Analisis Semua",
    back: "Kembali",
    yourRequests: "Permintaan Anda",
    addMoreAddresses: "Tambah Alamat Lagi",
    proceedToPayment: "Lanjut ke Pembayaran",
    freeCheck: "GRATIS",
    total: "Total",
    remove: "Hapus",
    emptyCart: "Belum ada alamat ditambahkan",
    firstCheckFree: "Cek pertama gratis!",
    pricingTitle: "Harga Sederhana & Transparan",
    pricingSubtitle: "Pilih paket yang cocok untuk Anda. Analisis pertama selalu gratis.",
    perAnalysis: "per analisis",
    singleCheck: "Cek Satuan",
    singleCheckDesc: "Cocok untuk mengecek satu properti",
    bundlePack: "Paket Bundle",
    bundlePackDesc: "Untuk pencari properti serius",
    premiumPack: "Paket Premium",
    premiumPackDesc: "Untuk profesional properti",
    mostPopular: "Paling Populer",
    bestValue: "Nilai Terbaik",
    includes: "Termasuk",
    getStarted: "Mulai Sekarang",
    footerText: "Membuat keputusan properti lebih aman di Indonesia",
  },
};

interface LanguageContextType {
  language: Language;
  setLanguage: (lang: Language) => void;
  t: Translations;
}

const LanguageContext = createContext<LanguageContextType | undefined>(undefined);

export function LanguageProvider({ children }: { children: ReactNode }) {
  const [language, setLanguage] = useState<Language>("en");
  
  return (
    <LanguageContext.Provider value={{ language, setLanguage, t: translations[language] }}>
      {children}
    </LanguageContext.Provider>
  );
}

export function useLanguage() {
  const context = useContext(LanguageContext);
  if (!context) {
    throw new Error("useLanguage must be used within a LanguageProvider");
  }
  return context;
}
