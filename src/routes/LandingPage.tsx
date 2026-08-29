import { FloatingWhatsApp } from '@/components/FloatingWhatsApp'
import { Footer } from '@/components/Footer'
import { Header } from '@/components/Header'
import { AIDemo } from '@/sections/AIDemo'
import { BarberDemo } from '@/sections/BarberDemo'
import { Capabilities, WorkflowSection } from '@/sections/Capabilities'
import { Comparison } from '@/sections/Comparison'
import { Contact } from '@/sections/Contact'
import { DemoCta } from '@/sections/DemoCta'
import { FAQ } from '@/sections/FAQ'
import { ServicesSection } from '@/sections/Features'
import { Hero } from '@/sections/Hero'
import { BuiltWithBusinesses, PilotProgram } from '@/sections/Pilot'
import { NoTechNeeded } from '@/sections/NoTechNeeded'
import { Pricing } from '@/sections/Pricing'
import { ProblemSection } from '@/sections/ProblemSection'
import { WhatsAppDemo } from '@/sections/WhatsAppDemo'

export default function LandingPage() {
  return (
    <>
      <a
        href="#contenido"
        className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-[70] focus:rounded-lg focus:bg-brand-500 focus:px-4 focus:py-2 focus:text-sm focus:font-semibold focus:text-surface"
      >
        Ir al contenido
      </a>

      <Header />

      <main id="contenido">
        <Hero />
        <Capabilities />
        <ProblemSection />
        <WorkflowSection />
        <DemoCta />
        <WhatsAppDemo />
        <AIDemo />
        <BarberDemo />
        <BuiltWithBusinesses />
        <ServicesSection />
        <Pricing />
        <Comparison />
        <PilotProgram />
        <NoTechNeeded />
        <FAQ />
        <Contact />
      </main>

      <Footer />
      <FloatingWhatsApp />
    </>
  )
}
