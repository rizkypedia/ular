import { useEffect, useRef, useState } from "react"
import { createRoot } from "react-dom/client"
import { Events, Window } from "@wailsio/runtime"
import * as service from "../../bindings/example.local/desktop/cmd/desktop/probe"

function Probe() {
  const [tools, setTools] = useState("Checking tools…")
  const [paths, setPaths] = useState<string[]>([])
  const [status, setStatus] = useState("Ready")
  const [running, setRunning] = useState(false)
  const [closing, setClosing] = useState(false)
  const active = useRef(false)

  async function start(path: string) {
    if (active.current || !path) return
    active.current = true
    setStatus("Starting…")
    try {
      const file = await service.Start(path)
      if (active.current) {
        setRunning(true)
        setStatus("Decoding " + file)
      }
    } catch (e) {
      active.current = false
      setStatus(String(e))
    }
  }

  useEffect(() => {
    const drop = Events.On("paths", e => { if (!active.current) setPaths(e.data) })
    const close = Events.On("confirm-close", () => setClosing(true))
    const finished = Events.On("finished", e => {
      active.current = false
      setRunning(false)
      setStatus(e.data)
    })
    service.Tools().then(setTools).catch(e => setTools(String(e)))
    service.InitialPaths().then((args: string[]) => {
      if (args?.[0] === "--decode" && args[1]) {
        setPaths(args.slice(1))
        start(args[1])
      }
    }).catch(e => setStatus(String(e)))
    return () => { drop(); close(); finished() }
  }, [])

  async function select(directory: boolean) {
    try {
      const selected = await service.Select(directory)
      if (selected?.length) setPaths(selected)
    } catch (e) { setStatus(String(e)) }
  }
  async function cancel(quit: boolean) {
    try {
      await service.Cancel()
      if (quit) await Window.Close()
    } catch (e) { setStatus(String(e)) }
  }
  return <main>
    <h1>Ular desktop check</h1>
    <pre>{tools}</pre>
    <button disabled={running} onClick={() => select(false)}>Choose files</button>
    <button disabled={running} onClick={() => select(true)}>Choose folders</button>
    <section data-file-drop-target>
      Drop files or folders here
      <pre>{paths.join("\n")}</pre>
    </section>
    <p>Decode up to 30 seconds from the first selection. For a folder, use its first supported video. No files are written.</p>
    <button disabled={running || !paths.length || closing} onClick={() => start(paths[0])}>Start decode</button>
    <button disabled={!running} onClick={() => cancel(false)}>Cancel</button>
    <p role="status">{status}</p>
    {closing && <div role="alertdialog">Cancel work and close?
      <button onClick={() => cancel(true)}>Close</button>
      <button onClick={() => setClosing(false)}>Keep running</button>
    </div>}
  </main>
}
createRoot(document.getElementById("root")!).render(<Probe />)
