import { useEffect, useRef, useState } from "react"
import { createRoot } from "react-dom/client"
import { Events, Window } from "@wailsio/runtime"
import * as api from "../../bindings/UlarCli/internal/desktop/service"
import type { State } from "../../bindings/UlarCli/internal/desktop/models"
import { filename, type Page } from "../util/video"
import { Icon, Logo } from "./Icons"
import { Batch } from "./Batch"
import { Confirmation } from "./Confirmation"
import { Sources } from "./Sources"

const pages = { concat: "Concatenate", convert: "Convert", batch: "Batch jobs" }

function App() {
  const [state, setState] = useState<State>()
  const [page, setPage] = useState<Page>("concat")
  const [closing, setClosing] = useState(false)
  const [error, setError] = useState("")
  const refreshing = useRef(false)
  const requested = useRef(false)
  const main = useRef<HTMLElement>(null)

  async function refresh() {
    // A single enqueue can notify once per job. Read at most one snapshot
    // at a time and follow up if the queue changed during that request.
    requested.current = true
    if (refreshing.current) return
    refreshing.current = true
    try {
      while (requested.current) {
        requested.current = false
        try { setState(await api.Snapshot()) }
        catch (e) { setError(String(e)) }
      }
    } finally { refreshing.current = false }
  }

  useEffect(() => {
    const off = [Events.On("queue-changed", refresh), Events.On("confirm-close", refresh)]
    window.addEventListener("pageshow", refresh)
    void refresh()
    return () => {
      off.forEach(unsubscribe => unsubscribe())
      window.removeEventListener("pageshow", refresh)
    }
  }, [])

  useEffect(() => { main.current?.scrollTo(0, 0) }, [page])

  async function resolve(confirm: boolean) {
    setClosing(confirm)
    try {
      if (await api.ResolveClose(confirm)) await Window.Close()
      else await refresh()
    } catch (e) { setError(String(e)) }
    finally { setClosing(false) }
  }

  if (!state) return <div className="overlay"><section role="status">{error || "Checking video tools…"}</section></div>
  if (state.StartupError) return <div className="overlay"><section role="alertdialog">
    <h2>Video tools unavailable</h2>
    <p>{state.StartupError}</p>
    <button className="primary" onClick={() => Window.Close().catch(e => setError(String(e)))}>OK</button>
    {error}
  </section></div>

  const current = state.Current
  const count = (state.Pending?.length ?? 0) + (current ? 1 : 0) + (state.History?.filter(j => j.Approval).length ?? 0)
  return <>
    <div className="shell" inert={state.ConfirmClose || closing}>
      <aside>
        <div className="brand"><Logo/>Ular Desktop</div>
        <nav aria-label="Video tools">
          <h3>Video tools</h3>
          {(Object.keys(pages) as Page[]).map(key =>
            <button key={key} aria-current={page === key ? "page" : undefined} onClick={() => setPage(key)}>
              <Icon name={key}/>{pages[key]}
              {key === "batch" && count > 0 && <span className="count">{count}</span>}
            </button>)}
        </nav>
        {current && <button className="mini" onClick={() => setPage("batch")}>
          <small>{current.Percent == null ? "Preparing" : "Processing · " + Math.floor(current.Percent) + "%"}</small>
          <strong>{filename(current.MoviePath)}</strong>
          <progress aria-label="Current job" max={100} value={current.Percent ?? undefined}/>
        </button>}
      </aside>
      <main ref={main}>
        <div className="content">
          {error && <p role="alert">{error}</p>}
          <Sources page={page} running={state.Active} onQueued={() => { void refresh(); setPage("batch") }}/>
          <div hidden={page !== "batch"}><Batch state={state}/></div>
        </div>
      </main>
    </div>
    {(state.ConfirmClose || closing) && <Confirmation title="Close Ular?" dismiss={() => { if (!closing) void resolve(false) }}>
      <p>Unfinished work will stop and outputs awaiting approval will be discarded. Completed movies will be kept.</p>
      <div className="actions">
        <button autoFocus disabled={closing} onClick={() => resolve(false)}>Keep Ular open</button>
        <button className="danger" disabled={closing} onClick={() => resolve(true)}>{closing ? "Cleaning up…" : "Cancel and close"}</button>
      </div>
    </Confirmation>}
  </>
}

createRoot(document.getElementById("root")!).render(<App />)
