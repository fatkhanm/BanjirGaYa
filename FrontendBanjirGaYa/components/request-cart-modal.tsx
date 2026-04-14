"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useLanguage } from "@/lib/language-context";
import { useRequests, PRICE_PER_ANALYSIS } from "@/lib/request-context";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { QRISPaymentModal } from "@/components/qris-payment-modal";
import { MapPin, X, Plus, Gift } from "lucide-react";

interface RequestCartModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

export function RequestCartModal({ open, onOpenChange }: RequestCartModalProps) {
  const { t, language } = useLanguage();
  const { requests, freeRemaining, addRequest, removeRequest, getTotalPrice } = useRequests();
  const router = useRouter();
  const [newAddress, setNewAddress] = useState("");

  const handleAddAddress = () => {
    if (newAddress.trim()) {
      addRequest(newAddress.trim());
      setNewAddress("");
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "Enter") {
      handleAddAddress();
    }
  };

  const [showQRIS, setShowQRIS] = useState(false);

  const totalPrice = getTotalPrice();
  // How many of the current cart items are free vs paid.
  const freeInCart = Math.min(freeRemaining, requests.length);
  const paidInCart = Math.max(0, requests.length - freeRemaining);

  /**
   * Analyze only the free addresses (first freeRemaining items).
   * Used when there are also paid items and the user doesn't want to pay yet.
   */
  const handleAnalyzeFree = () => {
    const freeAddresses = requests.slice(0, freeRemaining).map((r) => r.address);
    if (freeAddresses.length === 0) return;
    onOpenChange(false);
    if (freeAddresses.length === 1) {
      router.push(`/result?address=${encodeURIComponent(freeAddresses[0])}`);
    } else {
      router.push(`/result?addresses=${encodeURIComponent(freeAddresses.join("|"))}`);
    }
  };

  /**
   * Analyze all — available only when all items are free.
   */
  const handleAnalyzeAll = () => {
    if (requests.length === 0) return;
    const addressList = requests.map((r) => r.address).join("|");
    onOpenChange(false);
    router.push(`/result?addresses=${encodeURIComponent(addressList)}`);
  };

  /**
   * Pay & Analyze All — closes the cart modal and opens the QRIS payment modal.
   */
  const handlePay = () => {
    onOpenChange(false);
    setShowQRIS(true);
  };

  /**
   * Called when QRIS payment is confirmed.
   * Navigates to result with all addresses (free + paid).
   * TODO: Only proceed after backend confirms payment.
   */
  const handlePaymentConfirmed = () => {
    if (requests.length === 0) return;
    const addressList = requests.map((r) => r.address).join("|");
    setShowQRIS(false);
    onOpenChange(false);
    router.push(`/result?addresses=${encodeURIComponent(addressList)}`);
  };

  const formatPrice = (price: number) =>
    new Intl.NumberFormat("id-ID").format(price);

  return (
    <>
    <QRISPaymentModal
      open={showQRIS}
      onOpenChange={setShowQRIS}
      amount={totalPrice}
      paidAddressCount={paidInCart}
      onPaymentConfirmed={handlePaymentConfirmed}
    />
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle className="text-xl font-semibold text-foreground">
            {t.yourRequests}
          </DialogTitle>
          <DialogDescription className="text-muted-foreground">
            {t.paywallText}
          </DialogDescription>
        </DialogHeader>

        {/* Address List */}
        <div className="space-y-3 my-4 max-h-64 overflow-y-auto">
          {requests.length === 0 ? (
            <div className="text-center py-8 text-muted-foreground">
              <MapPin className="w-12 h-12 mx-auto mb-3 opacity-30" />
              <p>{t.emptyCart}</p>
            </div>
          ) : (
            requests.map((request, index) => (
              <div
                key={request.id}
                className="flex items-center justify-between p-3 bg-secondary/50 rounded-xl border border-border"
              >
                <div className="flex items-center gap-3 flex-1 min-w-0">
                  <div className="w-8 h-8 rounded-lg bg-primary/10 flex items-center justify-center flex-shrink-0">
                    <MapPin className="w-4 h-4 text-primary" />
                  </div>
                  <div className="flex-1 min-w-0">
                    <p className="text-sm font-medium text-foreground truncate">
                      {request.address}
                    </p>
                    <p className="text-xs text-muted-foreground">
                      {index < freeRemaining ? (
                        <span className="text-primary font-medium flex items-center gap-1">
                          <Gift className="w-3 h-3" />
                          {t.freeCheck}
                        </span>
                      ) : (
                        `Rp${formatPrice(PRICE_PER_ANALYSIS)}`
                      )}
                    </p>
                  </div>
                </div>
                <Button
                  variant="ghost"
                  size="icon"
                  onClick={() => removeRequest(request.id)}
                  className="h-8 w-8 text-muted-foreground hover:text-destructive flex-shrink-0"
                >
                  <X className="w-4 h-4" />
                </Button>
              </div>
            ))
          )}
        </div>

        {/* Add More Addresses */}
        <div className="flex gap-2">
          <Input
            type="text"
            placeholder={t.inputPlaceholder}
            value={newAddress}
            onChange={(e) => setNewAddress(e.target.value)}
            onKeyDown={handleKeyDown}
            className="flex-1"
          />
          <Button
            variant="outline"
            onClick={handleAddAddress}
            disabled={!newAddress.trim()}
            className="gap-2"
          >
            <Plus className="w-4 h-4" />
            {language === "en" ? "Add" : "Tambah"}
          </Button>
        </div>

        {/* Summary */}
        {requests.length > 0 && (
          <div className="bg-secondary rounded-xl p-4 mt-4 space-y-1">
            {freeInCart > 0 && (
              <div className="flex items-center justify-between text-sm">
                <span className="text-primary">
                  {freeInCart} {language === "en" ? "free" : "gratis"}
                </span>
                <span className="text-primary font-medium">Rp0</span>
              </div>
            )}
            {paidInCart > 0 && (
              <div className="flex items-center justify-between text-sm">
                <span className="text-muted-foreground">
                  {paidInCart} {language === "en" ? "paid" : "berbayar"}
                </span>
                <span className="text-foreground font-medium">
                  Rp{formatPrice(paidInCart * PRICE_PER_ANALYSIS)}
                </span>
              </div>
            )}
            <div className="flex items-center justify-between pt-1 border-t border-border">
              <span className="text-muted-foreground font-medium">{t.total}</span>
              <span className="text-2xl font-bold text-foreground">
                Rp{formatPrice(totalPrice)}
              </span>
            </div>
          </div>
        )}

        <DialogFooter className="flex flex-col gap-3 sm:flex-col mt-4">
          <Button
            type="button"
            onClick={totalPrice === 0 ? handleAnalyzeAll : handlePay}
            disabled={requests.length === 0}
            className="w-full h-12 gap-2 disabled:bg-muted disabled:text-muted-foreground disabled:opacity-60 disabled:cursor-not-allowed"
          >
            {t.analyzeButton}
          </Button>
          {freeInCart > 0 && paidInCart > 0 && (
            <Button
              variant="outline"
              onClick={handleAnalyzeFree}
              className="w-full h-12"
            >
              {language === "en"
                ? `Analyze ${freeInCart} Free Address${freeInCart > 1 ? "es" : ""} Only`
                : `Analisis ${freeInCart} Alamat Gratis Saja`}
            </Button>
          )}
          <Button
            variant="outline"
            onClick={() => onOpenChange(false)}
            className="w-full h-12"
          >
            {t.back}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
    </>
  );
}
