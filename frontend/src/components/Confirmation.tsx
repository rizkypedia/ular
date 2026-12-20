import { useEffect, useRef, type ReactNode } from "react"

type Props = {
  title: string
  dismiss: () => void
  children: ReactNode
}

export function Confirmation({ title, dismiss, children }: Props) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => { ref.current?.showModal() }, [])
  return <dialog ref={ref} aria-label={title} onCancel={e => { e.preventDefault(); dismiss() }}>
    <h2>{title}</h2>
    {children}
  </dialog>
}
