"use client";

import { useLanguage } from "@/lib/language-context";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { CreditCard, Shield } from "lucide-react";

interface PaywallModalProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onPayClick?: () => void;
  onBackClick?: () => void;
}

export function PaywallModal({ open, onOpenChange, onPayClick, onBackClick }: PaywallModalProps) {
  const { t } = useLanguage();

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader className="text-center">
          <div className="mx-auto w-16 h-16 rounded-2xl bg-secondary flex items-center justify-center mb-4">
            <Shield className="w-8 h-8 text-foreground" />
          </div>
          <DialogTitle className="text-xl font-semibold text-foreground">
            {t.paywallTitle}
          </DialogTitle>
          <DialogDescription className="text-muted-foreground mt-2">
            {t.paywallText}
          </DialogDescription>
        </DialogHeader>

        {/* Price Display */}
        <div className="bg-secondary rounded-xl p-6 my-4">
          <div className="text-center">
            <span className="text-4xl font-bold text-foreground">Rp25.000</span>
            <span className="text-muted-foreground ml-2">/ analysis</span>
          </div>
          <ul className="mt-4 space-y-2 text-sm text-muted-foreground">
            <li className="flex items-center gap-2">
              <span className="w-1.5 h-1.5 bg-risk-low rounded-full" />
              Complete flood risk analysis
            </li>
            <li className="flex items-center gap-2">
              <span className="w-1.5 h-1.5 bg-risk-low rounded-full" />
              Detailed report download
            </li>
            <li className="flex items-center gap-2">
              <span className="w-1.5 h-1.5 bg-risk-low rounded-full" />
              Historical flood data
            </li>
          </ul>
        </div>

        <DialogFooter className="flex flex-col gap-3 sm:flex-col">
          <Button 
            onClick={onPayClick} 
            className="w-full h-12 gap-2"
          >
            <CreditCard className="w-5 h-5" />
            {t.payAndContinue}
          </Button>
          <Button 
            variant="outline" 
            onClick={onBackClick || (() => onOpenChange(false))}
            className="w-full h-12"
          >
            {t.back}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
