import { useCallback, useEffect, useState } from "react";
import { AnimatePresence, motion } from "framer-motion";
import { LandingPage } from "./pages/LandingPage";
import { StudioPage } from "./pages/StudioPage";

function parseLocation() {
  if (typeof window === "undefined") {
    return { pathname: "/", bundle: undefined as string | undefined, step: undefined as number | undefined };
  }
  const url = new URL(window.location.href);
  const stepRaw = url.searchParams.get("step");
  return {
    pathname: url.pathname,
    bundle: url.searchParams.get("bundle") || undefined,
    step: stepRaw ? Number(stepRaw) : undefined,
  };
}

export function App() {
  const [loc, setLoc] = useState(parseLocation);

  useEffect(() => {
    const onPop = () => setLoc(parseLocation());
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, []);

  const navigate = useCallback((path: string) => {
    window.history.pushState({}, "", path);
    setLoc(parseLocation());
    window.scrollTo({ top: 0, behavior: "instant" as ScrollBehavior });
  }, []);

  const isStudio = loc.pathname.startsWith("/studio");

  return (
    <AnimatePresence mode="wait">
      {isStudio ? (
        <motion.div
          key="studio"
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          transition={{ duration: 0.22 }}
        >
          <StudioPage initialBundleId={loc.bundle} initialStep={loc.step} onNavigate={navigate} />
        </motion.div>
      ) : (
        <motion.div
          key="landing"
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          transition={{ duration: 0.22 }}
        >
          <LandingPage onNavigate={navigate} />
        </motion.div>
      )}
    </AnimatePresence>
  );
}

export default App;
