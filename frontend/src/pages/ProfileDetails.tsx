import { useContext, useMemo, useRef, useState } from 'react'
import Layout from '../components/Layout'
import Spinner from '../components/Spinner'
import { NameContext } from '../contexts/NameContext'
import { api } from '../services/api'

export default function ProfileDetails() {
  const { profile, setWallets } = useContext(NameContext)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [selectedFile, setSelectedFile] = useState<File>()
  const [fileHash, setFileHash] = useState('')
  const [busy, setBusy] = useState(false)
  const [status, setStatus] = useState<string|undefined>()

  const containers = useMemo(() => profile?.containers ?? [], [profile])
  const inscriptions = useMemo(() => profile?.inscriptions ?? [], [profile])
  const inscribedIds = useMemo(() => new Set<number>(inscriptions.map((i:any)=>i.container_id)), [inscriptions])

  if (!profile) return <Spinner />

  const onFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return
    setSelectedFile(file)
    const buf = await file.arrayBuffer()
    const hashBuf = await crypto.subtle.digest('SHA-256', buf)
    const hex = Array.from(new Uint8Array(hashBuf)).map(b=>b.toString(16).padStart(2,'0')).join('')
    setFileHash(hex)
  }

  const onUpload = async () => {
    if (!selectedFile) return
    setBusy(true)
    try {
      const res = await api.saveContainer(profile.name, selectedFile.name, fileHash)
      setStatus(`File signed — token: ${res}`)
      // refresh profiles to pull containers
      const list = await api.getProfiles()
      const me = list.find(p=>p.name===profile.name)
      if (me) setWallets(me.wallets as any)
      if (fileInputRef.current) fileInputRef.current.value = ''
      setSelectedFile(undefined); setFileHash('')
    } catch (e:any) {
      setStatus(`Upload failed: ${e?.message ?? String(e)}`)
    } finally {
      setBusy(false)
    }
  }

  const handleInscribe = async (containerID: number) => {
    setBusy(true)
    setStatus(undefined)
    try {
      const txid = await api.saveInscription(profile.name, containerID)
      setStatus(`Inscribed — TXID: ${txid}`)
    } catch (e:any) {
      setStatus(`Inscription failed: ${e?.message ?? String(e)}`)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Layout title={`Profile: ${profile.name}`}>
      <div className="max-w-3xl mx-auto mt-12 space-y-6">
        {status && <div className="px-4 py-2 rounded bg-slate-800 text-slate-100">{status}</div>}

        <h2 className="text-2xl font-bold">Files</h2>
        <div className="flex items-center space-x-2 mt-4">
          <input ref={fileInputRef} type="file" onChange={onFileChange} className="px-3 py-2 bg-slate-800 rounded border border-slate-700" />
          <button onClick={onUpload} disabled={!selectedFile||busy} className="px-4 py-2 bg-sky-600 text-white rounded disabled:opacity-50">{busy? 'Uploading…':'Upload & Sign'}</button>
        </div>
        {containers.length===0? <p className="text-slate-400">No containers yet.</p> : (
          <ul className="space-y-2 mt-4">
            {containers.map((ct: any) => (
              <li key={ct.id} className="p-3 bg-slate-800 rounded flex items-center justify-between">
                <div>
                  <p><strong>Filename:</strong> {ct.filename}</p>
                  <p><strong>Hash:</strong> {ct.filehash}</p>
                </div>
                <button onClick={()=>handleInscribe(ct.id)} disabled={busy||inscribedIds.has(ct.id)} className="px-3 py-1 bg-sky-600 text-white rounded disabled:opacity-50">{inscribedIds.has(ct.id)? 'Done':'Inscribe'}</button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </Layout>
  )
}
