import { Children, isValidElement, type ReactNode } from 'react'
import ReactMarkdown, { type Components } from 'react-markdown'
import remarkGfm from 'remark-gfm'
import MermaidBlock from './MermaidBlock'

function extractText(node: ReactNode): string {
  return Children.toArray(node)
    .map((child) => {
      if (typeof child === 'string' || typeof child === 'number') return String(child)
      if (isValidElement<{ children?: ReactNode }>(child)) return extractText(child.props.children)
      return ''
    })
    .join('')
}

const components: Components = {
  code({ className, children, ...rest }) {
    const match = /language-(\w+)/.exec(className || '')
    if (match?.[1] === 'mermaid') {
      return <MermaidBlock chart={extractText(children).replace(/\n$/, '')} />
    }
    return (
      <code className={className} {...rest}>
        {children}
      </code>
    )
  },
  pre({ children }) {
    const only = Children.toArray(children)[0]
    if (isValidElement(only) && only.type === MermaidBlock) {
      return only
    }
    if (
      isValidElement<{ className?: string; children?: ReactNode }>(only) &&
      typeof only.props.className === 'string' &&
      only.props.className.includes('language-mermaid')
    ) {
      return <MermaidBlock chart={extractText(only.props.children).replace(/\n$/, '')} />
    }
    return <pre>{children}</pre>
  },
}

type Props = {
  children: string
  className?: string
}

export default function MemoMarkdown({ children, className }: Props) {
  return (
    <div className={className}>
      <ReactMarkdown remarkPlugins={[remarkGfm]} components={components}>
        {children}
      </ReactMarkdown>
    </div>
  )
}
