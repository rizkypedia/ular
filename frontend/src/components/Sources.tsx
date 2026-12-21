import { useEffect, useRef, useState } from "react"
import { Events } from "@wailsio/runtime"
import * as api from "../../bindings/UlarCli/internal/desktop/service"
import type { Edit, Preview, Selection } from "../../bindings/UlarCli/internal/desktop/models"
import { filename, move, type Operation, type Page } from "../util/video"
import { Confirmation } from "./Confirmation"
import { Icon, VideoArtwork } from "./Icons"
import { OrderList } from "./OrderList"

type Draft = {
  operation: Operation
  preview: Preview
  edits: Edit[]
  excluded: number[]
  approved: string[]
  allowDuration: boolean
  dirty: boolean
}

type Props = {
  page: Page
  running: boolean
  onQueued: () => void
}

export function Sources({ page, running, onQueued }: Props) {
  const [draft, setDraft] = useState<Draft>()
  const [busy, setBusy] = useState("")
  const [error, setError] = useState("")
  const [replacement, setReplacement] = useState<Selection>()
  const locked = useRef(false)
  const concat = page === "concat"
  const visible = draft?.operation === page ? draft : undefined

  async function perform(label: string, action: () => Promise<void>) {
    if (locked.current) return
    locked.current = true
    setBusy(label)
    setError("")
    try { await action() }
    catch (e) { setError(String(e)) }
    finally { locked.current = false; setBusy("") }
  }

  async function inspect(selection: Selection) {
    if (!selection.Paths?.length || page === "batch") return
    const preview = await api.Preview(page, selection.Paths)
    const edits = (preview.Jobs ?? []).map((j, Index) => ({ Index, Inputs: j.Inputs, Output: null }))
    setDraft({ operation: page, preview, edits, excluded: [], approved: [], allowDuration: false, dirty: false })
  }

  useEffect(() => {
    if (page === "batch") return
    const off = Events.On("selection", e => {
      if (!e.data.Paths?.length || locked.current || replacement) return
      if (draft) setReplacement(e.data)
      else void perform("Inspecting videos…", () => inspect(e.data))
    })
    const fail = Events.On("selection-error", e => setError(String(e.data)))
    return () => { off(); fail() }
  }, [page, draft, replacement])


  function pick(folders: boolean) {
    void perform("Choosing sources…", async () => {
      const selection = await api.Select(folders)
      if (!selection.Paths?.length) return
      if (draft) setReplacement(selection)
      else await inspect(selection)
    })
  }

  function edit(index: number, patch: Partial<Edit>) {
    if (!visible) return
    const edits = visible.edits.map((e, i) => i === index ? { ...e, ...patch } : e)
    setDraft({ ...visible, edits, approved: [], dirty: true })
    setError("")
  }

  function review(value: Draft) {
    void perform("Checking changes…", async () => {
      const preview = await api.Revise(value.preview.ID, value.edits)
      const edits = value.edits.map((e, i) => {
        const path = preview.Jobs?.[i].MoviePath
        return path && e.Output !== null ? { ...e, Output: filename(path) } : e
      })
      setDraft({ ...value, preview, edits, dirty: false, approved: [] })
    })
  }

  const jobs = visible?.preview.Jobs ?? []
  const included = jobs.map((_, i) => i).filter(i => !visible?.excluded.includes(i))
  const conflictRows = included.filter(i => jobs[i].NeedsOverwrite)
  const conflicts = conflictRows.map(i => jobs[i].MoviePath)
  const approved = visible?.approved ?? []
  const unresolved = conflicts.filter(path => !approved.includes(path))
  const invalid = included.some(i => jobs[i].ValidationError)
  const blocked = !included.length || invalid || unresolved.length > 0

  function enqueue(value: Draft) {
    void perform("Adding to queue…", async () => {
      await api.Enqueue(value.preview.ID, included, approved, value.allowDuration)
      setDraft(undefined)
      onQueued()
    })
  }

  function clear() {
    setDraft(undefined)
    setError("")
  }

  if (page === "batch") return null
  return <>
    <h1>{concat ? "Concatenate videos" : "Convert videos"}</h1>
    <p className="subtitle">{concat ? "Join ordered parts into one MP4 per folder." : "Create a separate H.264 MP4 for each video."}</p>
    {error && <p role="alert">{error}</p>}
    <fieldset disabled={!!busy || !!replacement}>
      <section data-file-drop-target className={"drop" + (visible ? " compact" : "")}>
        {!visible && <VideoArtwork convert={!concat}/>}
        <div>
          <h2>{visible ? "Choose a new selection" : "Drop files or folders here"}</h2>
          {!visible && <p>{concat ? "Select parts from one folder or choose multiple movie folders." : "Choose individual videos or folders of videos."}</p>}
        </div>
        <div className="actions">
          <button className={visible ? "" : "primary"} onClick={() => pick(false)}><Icon name="file"/>Select files</button>
          <button onClick={() => pick(true)}><Icon name="folder"/>Select folders</button>
        </div>
      </section>
      {busy && <p className="busy" role="status">{busy}</p>}
      {!visible && !busy && <div className="formats">
        <h3>Supported formats</h3>
        <p>AVI · WMV · M4V · MP4 · MKV · RMVB · MPEG · ASF</p>
        <p>{concat ? "Parts must share a file extension and compatible video and audio tracks." : "Compatible MP4s are skipped. Missing movie metadata is still created."}</p>
      </div>}
      {visible && <>
        <div className="line heading">
          <h2>{included.length} of {jobs.length} jobs selected</h2>
          <button className="text" onClick={clear}>Clear selection</button>
        </div>
        {!visible.dirty && conflicts.length > 1 && <div className="notice line">
          <span>{conflicts.length} existing movies</span>
          <button className="text" onClick={() => setDraft({ ...visible, approved: [],
            excluded: [...visible.excluded, ...conflictRows] })}>Exclude conflicts</button>
          <label><input type="checkbox" checked={!unresolved.length}
            onChange={e => setDraft({ ...visible, approved: e.target.checked ? conflicts : [] })}/> Replace all</label>
        </div>}
        {jobs.map((j, i) => {
          const entry = visible.edits[i]
          const inputs = entry.Inputs ?? []
          const excluded = visible.excluded.includes(i)
          const title = filename(concat ? j.Directory : inputs[0] || j.Directory)
          const skip = j.Action === "skip"
          const failure = !visible.dirty && j.ValidationError
          const output = entry.Output ?? filename(j.MoviePath)
          return <article key={i} className={excluded ? "excluded" : ""}>
            <div className="line">
              <div className="identity">
                <Icon name={concat ? "folder" : "file"}/>
                <div className="grow">
                  <strong>{title}</strong>
                  <small title={j.Directory}>{j.Directory}</small>
                </div>
              </div>
              {jobs.length > 1 && <label><input type="checkbox" checked={!excluded} aria-label={"Include " + title}
                onChange={() => setDraft({ ...visible, approved: approved.filter(p => p !== j.MoviePath),
                  excluded: excluded ? visible.excluded.filter(x => x !== i) : [...visible.excluded, i] })}/> Include</label>}
            </div>
            {!excluded && <>
              {concat && inputs.length > 0 && <>
                <p className="hint">{inputs.length} parts · Drag to reorder or use the arrows</p>
                <OrderList ids={inputs} onMove={(from, to) => edit(i, { Inputs: move(inputs, from, to) })}
                  render={n => <span title={inputs[n]}>{filename(inputs[n])}</span>}/>
              </>}
              {skip ? <p className="good"><Icon name="check"/>Compatible MP4 · Skip conversion</p> :
                <label className="output">Output name
                  <input type="text" aria-label={"Output name for " + title} value={output} placeholder="Movie.mp4"
                    aria-invalid={!!failure || !output.trim()}
                    onChange={e => edit(i, { Output: e.target.value })}/>
                </label>}
              {failure && <p role="alert">{failure}</p>}
              {!visible.dirty && j.Warnings?.map((w, n) => <p key={n} className="warning"><Icon name="alert"/>{w}</p>)}
              {!visible.dirty && j.NeedsOverwrite && <label className="notice">
                <input type="checkbox" checked={approved.includes(j.MoviePath)}
                  onChange={e => setDraft({ ...visible, approved: e.target.checked
                    ? [...approved, j.MoviePath] : approved.filter(p => p !== j.MoviePath) })}/>
                Replace existing {filename(j.MoviePath)}
              </label>}
            </>}
          </article>
        })}
        <label className="notice">
          <input type="checkbox" checked={visible.allowDuration}
            onChange={e => setDraft({ ...visible, allowDuration: e.target.checked })}/>
          Allow duration mismatch up to 120 seconds
        </label>
        <p className="hint">Differences above 5% still require review unless within one second.</p>
        <footer className="line">
          <small>{visible.dirty ? "Check edited names and order before queuing." :
            invalid ? "Resolve errors or exclude affected jobs." :
            unresolved.length ? "Rename outputs or approve replacement." : "MP4 · H.264"}</small>
          {visible.dirty ? <button className="primary" onClick={() => review(visible)}>Review changes</button> :
            <button className="primary" disabled={blocked} onClick={() => enqueue(visible)}>
              <Icon name="plus"/>{running ? "Add to running batch" : "Add to queue"}
            </button>}
        </footer>
      </>}
    </fieldset>
    {replacement && <Confirmation title="Replace the current selection?" dismiss={() => setReplacement(undefined)}>
      <p>This clears unqueued edits from {draft?.operation === "concat" ? "Concatenate" : "Convert"}. Queued jobs stay unchanged.</p>
      <div className="actions">
        <button autoFocus onClick={() => setReplacement(undefined)}>Keep selection</button>
        <button className="primary" onClick={() => {
          setReplacement(undefined)
          clear()
          void perform("Inspecting videos…", () => inspect(replacement))
        }}>Replace selection</button>
      </div>
    </Confirmation>}
  </>
}
