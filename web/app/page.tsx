import { Capabilities } from "@/features/landing/components/capabilities";
import { FinalCta } from "@/features/landing/components/final-cta";
import { Footer } from "@/features/landing/components/footer";
import { Hero } from "@/features/landing/components/hero";
import { HowItWorks } from "@/features/landing/components/how-it-works";
import { Nav } from "@/features/landing/components/nav";
import { Pricing } from "@/features/landing/components/pricing";
import { Security } from "@/features/landing/components/security";

// Лендинг статичный: страница только собирает секции, данных ниоткуда не берёт.
export default function HomePage() {
  return (
    <>
      <Nav />
      <main>
        <Hero />
        <HowItWorks />
        <Capabilities />
        <Security />
        <Pricing />
        <FinalCta />
      </main>
      <Footer />
    </>
  );
}
