"use client";

import Link from "next/link";
import { useLanguage } from "@/lib/language-context";
import { Droplets, Mail, MapPin } from "lucide-react";

export function Footer() {
  const { t, language } = useLanguage();

  const links = {
    en: {
      product: "Product",
      howItWorks: "How It Works",
      pricing: "Pricing",
      api: "API Access",
      company: "Company",
      about: "About Us",
      contact: "Contact",
      careers: "Careers",
      resources: "Resources",
      blog: "Blog",
      faq: "FAQ",
      support: "Support",
    },
    id: {
      product: "Produk",
      howItWorks: "Cara Kerja",
      pricing: "Harga",
      api: "Akses API",
      company: "Perusahaan",
      about: "Tentang Kami",
      contact: "Kontak",
      careers: "Karir",
      resources: "Sumber Daya",
      blog: "Blog",
      faq: "FAQ",
      support: "Dukungan",
    },
  };

  const l = links[language];

  return (
    <footer className="bg-card border-t border-border">
      <div className="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
        <div className="grid grid-cols-2 md:grid-cols-4 gap-8 lg:gap-12">
          {/* Brand */}
          <div className="col-span-2 md:col-span-1">
            <div className="flex items-center gap-2 mb-4">
              <div className="w-10 h-10 bg-primary rounded-xl flex items-center justify-center">
                <Droplets className="w-5 h-5 text-primary-foreground" />
              </div>
              <span className="font-bold text-lg text-foreground">BanjirGaYa.id</span>
            </div>
            <p className="text-sm text-muted-foreground leading-relaxed mb-4">
              {t.footerText}
            </p>
            <div className="flex items-center gap-2 text-sm text-muted-foreground">
              <MapPin className="w-4 h-4" />
              <span>Jakarta, Indonesia</span>
            </div>
          </div>

          {/* Product Links */}
          <div>
            <h4 className="font-semibold text-foreground mb-4">{l.product}</h4>
            <ul className="space-y-3">
              <li>
                <Link href="#how-it-works" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  {l.howItWorks}
                </Link>
              </li>
              <li>
                <Link href="#pricing" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  {l.pricing}
                </Link>
              </li>
              <li>
                <Link href="#" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  {l.api}
                </Link>
              </li>
            </ul>
          </div>

          {/* Company Links */}
          <div>
            <h4 className="font-semibold text-foreground mb-4">{l.company}</h4>
            <ul className="space-y-3">
              <li>
                <Link href="#" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  {l.about}
                </Link>
              </li>
              <li>
                <Link href="#" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  {l.contact}
                </Link>
              </li>
              <li>
                <Link href="#" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  {l.careers}
                </Link>
              </li>
            </ul>
          </div>

          {/* Resources Links */}
          <div>
            <h4 className="font-semibold text-foreground mb-4">{l.resources}</h4>
            <ul className="space-y-3">
              <li>
                <Link href="#" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  {l.blog}
                </Link>
              </li>
              <li>
                <Link href="#" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  {l.faq}
                </Link>
              </li>
              <li>
                <Link href="#" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
                  {l.support}
                </Link>
              </li>
            </ul>
          </div>
        </div>

        {/* Bottom Bar */}
        <div className="mt-12 pt-8 border-t border-border flex flex-col sm:flex-row items-center justify-between gap-4">
          <p className="text-sm text-muted-foreground">
            © {new Date().getFullYear()} BanjirGaYa.id. {language === "en" ? "All rights reserved." : "Hak cipta dilindungi."}
          </p>
          <div className="flex items-center gap-4">
            <Link href="#" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
              {language === "en" ? "Privacy Policy" : "Kebijakan Privasi"}
            </Link>
            <Link href="#" className="text-sm text-muted-foreground hover:text-foreground transition-colors">
              {language === "en" ? "Terms of Service" : "Syarat Layanan"}
            </Link>
          </div>
        </div>
      </div>
    </footer>
  );
}
