import { useState } from "react";
import { Navbar } from "../components/layout/Navbar";
import { HeroSection } from "../components/landing/HeroSection";
import { HeroComparisonCards } from "../components/landing/HeroComparisonCards";
import { ManifestoSection } from "../components/landing/ManifestoSection";
import { MiniReplayModal } from "../components/landing/MiniReplayModal";
import { TrustStrip } from "../components/landing/TrustStrip";
import { EngineFlowSection } from "../components/landing/EngineFlowSection";
import { HowItWorksSection } from "../components/landing/HowItWorksSection";
import { HubBentoSection } from "../components/landing/HubBentoSection";
import { BundleMarqueeSection } from "../components/landing/BundleMarqueeSection";
import { MegaCounterSection } from "../components/landing/MegaCounterSection";
import { PowerOfPrecisionSection } from "../components/landing/PowerOfPrecisionSection";
import { PrecisionWidgets } from "../components/landing/PrecisionWidgets";
import { CapabilitiesBentoSection } from "../components/landing/CapabilitiesBentoSection";
import { FaqSection } from "../components/landing/FaqSection";
import { FooterSection } from "../components/landing/FooterSection";

interface LandingPageProps {
  onNavigate: (path: string) => void;
}

export function LandingPage({ onNavigate }: LandingPageProps) {
  const [previewOpen, setPreviewOpen] = useState(false);

  return (
    <div className="min-h-screen bg-[#050507] text-white">
      <Navbar onNavigate={onNavigate} />
      <HeroSection onNavigate={onNavigate} rightSlot={<HeroComparisonCards />} />
      <ManifestoSection
        onOpenPreview={() => setPreviewOpen(true)}
        modal={
          <MiniReplayModal
            open={previewOpen}
            onClose={() => setPreviewOpen(false)}
            onLaunchStudio={() => {
              setPreviewOpen(false);
              onNavigate("/studio?bundle=oom-kill-pandas-etl&step=42");
            }}
          />
        }
      />
      <TrustStrip />
      <EngineFlowSection />
      <HowItWorksSection onNavigate={onNavigate} />
      <HubBentoSection />
      <BundleMarqueeSection
        onSelectBundle={(id, crashStep) => onNavigate(`/studio?bundle=${encodeURIComponent(id)}&step=${crashStep}`)}
      />
      <MegaCounterSection />
      <PowerOfPrecisionSection widgetsSlot={<PrecisionWidgets />} />
      <CapabilitiesBentoSection />
      <FaqSection />
      <FooterSection onNavigate={onNavigate} />
    </div>
  );
}
