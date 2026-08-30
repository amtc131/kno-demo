import { BarberSection } from '@/components/barber-demo/BarberSection'
import { useBusiness } from '@/domain/business/BusinessContext'
import { formatMoney } from '@/domain/business/format'

/**
 * Productos que vende el negocio.
 *
 * Mientras no haya catálogo real, la sección se queda en "Próximamente": es
 * preferible a mostrar productos inventados como si el negocio los vendiera. En
 * cuanto `products` traiga datos, la cuadrícula aparece sola.
 */
export function Products() {
  const { products } = useBusiness()

  return (
    <BarberSection
      id="barberia-productos"
      eyebrow="Tienda"
      title="Productos"
      subtitle={
        products.length > 0
          ? 'Lo que usamos en la silla, disponible para llevar.'
          : 'Estamos preparando el catálogo de productos del negocio.'
      }
    >
      {products.length === 0 ? (
        <div className="barber-card flex flex-col items-start gap-3 border-dashed p-8 sm:flex-row sm:items-center sm:gap-5">
          <span
            aria-hidden="true"
            className="flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-xl bg-[color:var(--bs-surface-2)] text-2xl"
          >
            🧴
          </span>
          <div className="min-w-0">
            <p className="barber-display text-lg">Próximamente</p>
            <p className="mt-1.5 text-sm leading-relaxed text-[color:var(--bs-text-soft)]">
              Aquí aparecerán los productos que el negocio ponga a la venta.
            </p>
          </div>
        </div>
      ) : (
        <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {products.map((product) => (
            <li key={product.id}>
              <article className="barber-card flex h-full flex-col p-5 transition duration-200 hover:border-[color:var(--brand-soft)]">
                <span
                  aria-hidden="true"
                  className="flex h-14 w-14 items-center justify-center rounded-xl bg-[color:var(--bs-surface-2)] text-2xl"
                >
                  {product.icon}
                </span>

                <h3 className="mt-5 text-base font-bold tracking-tight">{product.name}</h3>
                <p className="mt-2 flex-1 text-sm leading-relaxed text-[color:var(--bs-text-soft)]">
                  {product.description}
                </p>

                <p className="mt-5 border-t border-[color:var(--bs-line)] pt-4 text-lg font-extrabold tabular-nums text-[color:var(--brand-primary)]">
                  {formatMoney(product.price)}
                </p>
              </article>
            </li>
          ))}
        </ul>
      )}
    </BarberSection>
  )
}
