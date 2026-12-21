import { useState } from "react"
import * as api from "../../bindings/UlarCli/internal/desktop/service"
import type { Item, State } from "../../bindings/UlarCli/internal/desktop/models"
import { duration, filename } from "../util/video"
import { Icon } from "./Icons"
import { OrderList } from "./OrderList"

function Movie({ item }: { item: Item }) {
  return <div className="grow">
    <strong>{item.Filename || filename(item.MoviePath)}</strong>
    <small title={item.Directory}>{item.Directory}</small>
  </div>
}

export function Batch({ state }: { state: State }) {
  const [error, setError] = useState("")
  const [resolving, setResolving] = useState(false)
  const [retrying, setRetrying] = useState(false)
  const { Current: current, Last: last, Active: active } = state
  const pending = state.Pending ?? []
  const history = state.History ?? []
  const awaiting = history.filter(j => j.Approval)
  const finished = history.filter(j => !j.Approval)
  const retried = new Set([...history, ...pending, ...(current ? [current] : [])].map(j => j.RetryOf))
  const canRetry = (j: Item) => j.Status === "failed" && !retried.has(j.ID)

  async function act(action: () => Promise<unknown>) {
    setError("")
    try { await action() }
    catch (e) { setError(String(e)) }
  }

  async function resolve(id: string, decision: "approve" | "reject" | "cancel") {
    setResolving(true)
    await act(() => api.ResolveDuration(id, decision))
    setResolving(false)
  }

  async function retry(id?: string) {
    setRetrying(true)
    await act(async () => {
      if (id) await api.Retry(id)
      else {
        const results = await api.RetryFailed()
        setError(results?.filter(r => r.Error).map(r => "Job " + r.PreviousID + " · " + r.Error).join("\n") ?? "")
      }
    })
    setRetrying(false)
  }

  return <>
    <div className="line">
      <h1>Batch jobs</h1>
      {active ? <button className="danger" disabled={state.Cancelling} onClick={() => act(() => api.CancelBatch())}>
        {state.Cancelling ? "Cancelling…" : "Cancel entire batch"}
      </button> : <button className="primary" disabled={!pending.length} onClick={() => act(() => api.Start())}>
        <Icon name="play"/>Start batch
      </button>}
    </div>
    <p className="subtitle">Jobs run one at a time in the order shown.</p>
    {error && <p role="alert">{error}</p>}
    {current && <article className="running">
      <div className="line">
        <Movie item={current}/>
        <strong className="percent">{current.Percent == null ? "Preparing…" : current.Percent.toFixed(1) + "%"}</strong>
      </div>
      <progress aria-label="Job progress" max={100} value={current.Percent ?? undefined}/>
      <div className="line">
        <div className="stats">
          <div><small>Elapsed</small>{duration(current.ElapsedSeconds)}</div>
          <div><small>ETA</small>{duration(current.ETASeconds)}</div>
          <div><small>Speed</small>{current.Speed == null ? "—" : current.Speed.toFixed(1) + "×"}</div>
        </div>
        <button disabled={state.Cancelling} onClick={() => act(() => api.CancelCurrent(current.ID))}>Cancel current job</button>
      </div>
    </article>}
    {awaiting.length > 0 && <fieldset disabled={state.Cancelling || resolving}>
      <h2 className="heading">Awaiting approval · {awaiting.length}</h2>
      {awaiting.map(j => <article key={j.ID}>
        <Movie item={j}/>
        <p className="warning">{j.Approval}</p>
        {j.Error && <p role="alert">{j.Error}</p>}
        <div className="actions">
          <button className="primary" onClick={() => resolve(j.ID, "approve")}>
            {j.Error ? "Retry approval" : "Approve and save"}
          </button>
          <button className="danger" onClick={() => resolve(j.ID, "reject")}>Reject</button>
          <button onClick={() => resolve(j.ID, "cancel")}>Cancel job</button>
        </div>
      </article>)}
    </fieldset>}
    {pending.length > 0 && <fieldset disabled={state.Cancelling}>
      <h2 className="heading">Pending · {pending.length}</h2>
      <OrderList ids={pending.map(j => j.ID)} render={i => <Movie item={pending[i]}/>}
        onMove={(from,to) => act(() => api.Move(pending[from].ID, to))}
        onRemove={i => act(() => api.Remove(pending[i].ID))}/>
    </fieldset>}
    {!active && !pending.length && !history.length && <section className="empty">
      <Icon name="batch"/>
      <h2>Your queue is empty</h2>
      <p>Add videos from Concatenate or Convert to prepare a batch.</p>
    </section>}
    {last && <section className="summary">
      <h2>Last batch</h2>
      <div className="stats">
        {Object.entries(last).map(([label, count]) => <div key={label}>
          <strong>{count}</strong><small>{label}</small>
        </div>)}
      </div>
    </section>}
    {finished.length > 0 && <>
      <div className="line heading">
        <h2>Session history</h2>
        {history.some(canRetry) && <button disabled={retrying || state.Cancelling} onClick={() => retry()}>
          <Icon name="retry"/>{retrying ? "Checking…" : "Retry all failed jobs"}
        </button>}
      </div>
      {finished.reverse().map(j => <article key={j.ID}>
        <div className="line">
          <Movie item={j}/>
          <span className={"status " + j.Status}>{j.Status}</span>
          {canRetry(j) && <button disabled={retrying || state.Cancelling} onClick={() => retry(j.ID)}>Retry</button>}
        </div>
        {j.Error && <p className={j.Status === "failed" ? "failed" : "hint"}>{j.Error}</p>}
        {j.Warnings?.map((w, i) => <p key={i} className="warning"><Icon name="alert"/>{w}</p>)}
      </article>)}
    </>}
  </>
}
