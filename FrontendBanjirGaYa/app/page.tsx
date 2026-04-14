import { Header } from "@/components/header";
import { HeroSection } from "@/components/hero-section";
import { IndonesiaMap } from "@/components/indonesia-map";
import { StepsSection } from "@/components/steps-section";
import { Footer } from "@/components/footer";

export default function HomePage() {
  return (
    <div className="min-h-screen bg-background">
      <Header />
      <main>
        <HeroSection />
        <IndonesiaMap />
        <StepsSection />
      </main>
      <Footer />
    </div>
  );
}
