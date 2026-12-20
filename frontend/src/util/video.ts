export type Operation = "concat" | "convert"
export type Page = Operation | "batch"

export function filename(path: string) {
  return path.slice(path.lastIndexOf("/") + 1) || path
}

export function duration(seconds: number | null) {
  if (seconds == null) return "—"
  const total = Math.floor(seconds)
  const hours = Math.floor(total / 3600)
  const minutes = Math.floor(total / 60) % 60
  const pad = (n: number) => String(n).padStart(2, "0")
  return (hours ? hours + ":" : "") + pad(minutes) + ":" + pad(total % 60)
}

export function move<T>(list: T[], from: number, to: number) {
  const next = [...list]
  const [item] = next.splice(from, 1)
  next.splice(to, 0, item)
  return next
}
