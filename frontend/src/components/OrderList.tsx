import { useState, type ReactNode } from "react"
import { Icon } from "./Icons"

type Props = {
  ids: string[]
  onMove: (from: number, to: number) => void
  render: (index: number) => ReactNode
  onRemove?: (index: number) => void
}

export function OrderList({ ids, onMove, render, onRemove }: Props) {
  const [drag, setDrag] = useState<{ id: string, over: string }>()
  return <ol className="ordered">
    {ids.map((id, i) => <li key={id} className={drag?.over === id ? "over" : ""}
      draggable={ids.length > 1}
      onDragStart={e => {
        e.dataTransfer.effectAllowed = "move"
        e.dataTransfer.setData("text/plain", id)
        setDrag({ id, over: id })
      }}
      onDragOver={e => {
        if (!drag) return
        e.preventDefault()
        if (drag.over !== id) setDrag({ ...drag, over: id })
      }}
      onDragEnd={() => setDrag(undefined)}
      onDrop={e => {
        if (!drag) return
        e.preventDefault()
        const from = ids.indexOf(drag.id)
        if (from >= 0 && from !== i) onMove(from, i)
        setDrag(undefined)
      }}>
      {ids.length > 1 && <Icon name="grip"/>}
      <span className="number">{i + 1}</span>
      <div className="grow">{render(i)}</div>
      {ids.length > 1 && <>
        <button className="plain" title="Move up" aria-label="Move up" disabled={!i} onClick={() => onMove(i, i-1)}><Icon name="up"/></button>
        <button className="plain" title="Move down" aria-label="Move down" disabled={i === ids.length-1} onClick={() => onMove(i, i+1)}><Icon name="down"/></button>
      </>}
      {onRemove && <button className="plain danger" title="Remove job" aria-label="Remove job" onClick={() => onRemove(i)}><Icon name="close"/></button>}
    </li>)}
  </ol>
}
