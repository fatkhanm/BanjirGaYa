"use client";

// TODO: Connect to payment API backend
// - POST /api/v1/payment/create → generate dynamic QRIS code + transaction ID
// - Poll GET /api/v1/payment/:id/status (or receive Midtrans webhook) to confirm payment
// - On payment confirmed → proceed with analysis for paid addresses

import { useState } from "react";
import { useLanguage } from "@/lib/language-context";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { QrCode, CheckCircle2, Clock, Copy, Check } from "lucide-react";

interface QRISPaymentModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  amount: number;
  paidAddressCount: number;
  /** Called when the user confirms payment (simulate for now). */
  onPaymentConfirmed: () => void;
}

export function QRISPaymentModal({
  open,
  onOpenChange,
  amount,
  paidAddressCount,
  onPaymentConfirmed,
}: QRISPaymentModalProps) {
  const { language } = useLanguage();
  const [copied, setCopied] = useState(false);
  const [confirming, setConfirming] = useState(false);

  const formatPrice = (p: number) => new Intl.NumberFormat("id-ID").format(p);

  // Static merchant number — TODO: replace with dynamic QRIS string from backend
  const STATIC_MERCHANT_ID = "00020101021226600014ID.CO.BANJIRG.WWW011893600417011234567890202100303UMI51440014ID.LINKAJA.WWW0215BanjirGaYa.id0303UMI5204799953033605802ID5910BanjirGaYa6013Jakarta Pusat61051234062070703A016304ABCD";

  const handleCopy = async () => {
    await navigator.clipboard.writeText(STATIC_MERCHANT_ID).catch(() => {});
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const handleConfirm = () => {
    setConfirming(true);
    // TODO: Replace this timeout with a real payment status check from the backend.
    // Example: poll GET /api/v1/payment/:transactionId/status until status === "paid"
    setTimeout(() => {
      setConfirming(false);
      onPaymentConfirmed();
    }, 1200);
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle className="text-center text-xl font-semibold">
            {language === "en" ? "Complete Payment" : "Selesaikan Pembayaran"}
          </DialogTitle>
        </DialogHeader>

        {/* Amount */}
        <div className="text-center py-2">
          <p className="text-sm text-muted-foreground mb-1">
            {language === "en"
              ? `${paidAddressCount} paid analysis`
              : `${paidAddressCount} analisis berbayar`}
          </p>
          <p className="text-4xl font-bold text-foreground">
            Rp{formatPrice(amount)}
          </p>
        </div>

        {/* QRIS Visual */}
        <div className="flex flex-col items-center gap-3 bg-white dark:bg-card rounded-2xl border border-border p-4 mx-auto w-full max-w-[240px]">
          {/* QRIS header */}
          <div className="text-center">
            <p className="text-xs font-black tracking-widest text-red-600">QRIS</p>
            <p className="text-[10px] text-muted-foreground">Powered by Bank Indonesia</p>
          </div>

          {/* Static QR placeholder — TODO: render real QR from backend QRIS string */}
          <div className="relative w-40 h-40 bg-white rounded-xl border border-border flex items-center justify-center">
            <QrCode className="w-32 h-32 text-foreground" strokeWidth={1} />
            {/* Merchant watermark */}
            <div className="absolute inset-0 flex items-center justify-center">
              <div className="bg-white/90 dark:bg-card/90 px-1.5 py-0.5 rounded text-center">
                <p className="text-[9px] font-black leading-tight text-primary">BANJIR</p>
                <p className="text-[9px] font-black leading-tight text-primary">GAYA</p>
              </div>
            </div>
          </div>

          <p className="text-xs font-semibold text-foreground">BanjirGaYa.id</p>
          <p className="text-[10px] text-muted-foreground text-center">
            {language === "en" ? "Scan with any mobile banking app" : "Scan dengan aplikasi mobile banking"}
          </p>
        </div>

        {/* Copy QRIS string — TODO: use dynamic QRIS string from backend */}
        <Button
          variant="outline"
          size="sm"
          className="w-full gap-2 text-xs"
          onClick={handleCopy}
        >
          {copied ? (
            <><Check className="w-3.5 h-3.5 text-green-500" /> {language === "en" ? "Copied!" : "Tersalin!"}</>
          ) : (
            <><Copy className="w-3.5 h-3.5" /> {language === "en" ? "Copy QRIS String" : "Salin String QRIS"}</>
          )}
        </Button>

        {/* Instruction */}
        <div className="flex items-start gap-2 text-xs text-muted-foreground bg-secondary/50 rounded-lg p-3">
          <Clock className="w-4 h-4 shrink-0 mt-0.5" />
          <p>
            {language === "en"
              ? "After payment, click the button below. Your analysis will start immediately."
              : "Setelah membayar, klik tombol di bawah. Analisis Anda akan segera dimulai."}
          </p>
        </div>

        {/* Confirm button */}
        <Button
          className="w-full h-12 gap-2"
          onClick={handleConfirm}
          disabled={confirming}
        >
          {confirming ? (
            <>{language === "en" ? "Verifying..." : "Memverifikasi..."}</>
          ) : (
            <>
              <CheckCircle2 className="w-5 h-5" />
              {language === "en" ? "I've Paid — Start Analysis" : "Sudah Bayar — Mulai Analisis"}
            </>
          )}
        </Button>

        <p className="text-center text-[10px] text-muted-foreground">
          {/* TODO: Remove this note when real payment verification is implemented */}
          {language === "en"
            ? "⚠ Static QRIS — payment verification coming soon"
            : "⚠ QRIS statis — verifikasi pembayaran segera hadir"}
        </p>
      </DialogContent>
    </Dialog>
  );
}
