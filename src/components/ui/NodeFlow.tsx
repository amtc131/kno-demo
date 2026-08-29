import { Fragment } from 'react'
import { cn } from '@/lib/cn'

export interface FlowNode {
  icon: string
  label: string
  caption?: string
  /** Resalta el nodo donde ocurre la automatización. */
  highlight?: boolean
}

/** Conector con línea punteada animada entre dos nodos. */
function Connector({
  direction,
  className,
}: {
  direction: 'vertical' | 'horizontal'
  className?: string
}) {
  const vertical = direction === 'vertical'

  return (
    <span
      aria-hidden="true"
      className={cn(
        'flex items-center justify-center',
        vertical ? 'h-7 w-full' : 'w-8 flex-shrink-0',
        className,
      )}
    >
      <svg
        viewBox={vertical ? '0 0 2 28' : '0 0 32 2'}
        preserveAspectRatio="none"
        className={cn('text-line-strong', vertical ? 'h-7 w-0.5' : 'h-0.5 w-8')}
      >
        <line
          x1={vertical ? 1 : 0}
          y1={vertical ? 0 : 1}
          x2={vertical ? 1 : 32}
          y2={vertical ? 28 : 1}
          stroke="currentColor"
          strokeWidth="2"
          strokeDasharray="4 4"
          className="animate-flow-dash"
        />
      </svg>
    </span>
  )
}

function Node({ node }: { node: FlowNode }) {
  return (
    <div
      className={cn(
        'flex w-full items-center gap-3 rounded-xl border bg-surface-panel px-3.5 py-3 shadow-soft transition duration-200',
        node.highlight
          ? 'border-accent-200 ring-1 ring-accent-200'
          : 'border-line hover:border-line-strong',
      )}
    >
      <span
        aria-hidden="true"
        className={cn(
          'flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-lg text-base',
          node.highlight ? 'bg-accent-50' : 'bg-surface-sunken',
        )}
      >
        {node.icon}
      </span>
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-bold tracking-tight">{node.label}</span>
        {node.caption && (
          <span className="block truncate text-xs text-ink-muted">{node.caption}</span>
        )}
      </span>
      {node.highlight && (
        <span
          aria-hidden="true"
          className="h-2 w-2 flex-shrink-0 animate-pulse-node rounded-full bg-accent-500"
        />
      )}
    </div>
  )
}

interface NodeFlowProps {
  nodes: FlowNode[]
  /** 'vertical' apila siempre; 'auto' pasa a fila en pantallas grandes. */
  layout?: 'vertical' | 'auto'
  className?: string
}

/**
 * Representación visual de un flujo de automatización.
 * Es decorativa: no hay ningún motor de workflows detrás.
 */
export function NodeFlow({ nodes, layout = 'vertical', className }: NodeFlowProps) {
  const auto = layout === 'auto'

  return (
    <div className={cn('flex flex-col', auto && 'lg:flex-row lg:items-center', className)}>
      {nodes.map((node, index) => (
        <Fragment key={`${index}-${node.label}`}>
          <div className={cn('w-full', auto && 'lg:min-w-0 lg:flex-1')}>
            <Node node={node} />
          </div>

          {index < nodes.length - 1 && (
            <>
              <Connector direction="vertical" className={auto ? 'lg:hidden' : undefined} />
              {auto && <Connector direction="horizontal" className="hidden lg:flex" />}
            </>
          )}
        </Fragment>
      ))}
    </div>
  )
}
