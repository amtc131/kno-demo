import { PhotoPlaceholder } from '@/components/PhotoPlaceholder'
import { gallery } from '@/data/barberDemoData'

export function Gallery() {
  return (
    <section id="barberia-galeria" className="scroll-mt-20 bg-surface-panel">
      <div className="mx-auto w-full max-w-5xl px-4 py-12 sm:px-6 sm:py-16">
        <header>
          <h2 className="text-2xl font-extrabold tracking-tight sm:text-3xl">Nuestro trabajo</h2>
          <p className="mt-2 text-ink-soft">
            Algunos cortes recientes. Aquí irían las fotos reales del negocio.
          </p>
        </header>

        <div className="mt-8 grid grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-4">
          {gallery.map((photo) => (
            <PhotoPlaceholder
              key={photo.label}
              label={photo.label}
              from={photo.from}
              to={photo.to}
              icon={photo.icon}
              className="aspect-square w-full transition duration-300 hover:-translate-y-1 hover:shadow-lift"
            />
          ))}
        </div>
      </div>
    </section>
  )
}
