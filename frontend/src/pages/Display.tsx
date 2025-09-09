import { useContext, useEffect, useMemo, useRef, useState } from 'react'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import { NameContext, Wallet, Context } from '../contexts/NameContext'
import { api } from '../services/api'
import Spinner from '../components/Spinner'
import Layout from '../components/Layout'
import Card from '../components/Card'

// Profile dashboard with Files, Inscriptions, Wallets tabs + Group Inscription

export default function Display() {
  const { profile, wallets, setWallets, setWallet, setProfile } = useContext<Context>(NameContext)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [activeTab, setActiveTab] = useState<'Files' | 'Inscriptions' | 'Wallets'>('Files')
  const [status, setStatus] = useState<string | null>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [selectedFile, setSelectedFile] = useState<File | undefined>(undefined)
  const [fileHash, setFileHash] = useState('')
  const navigate = useNavigate()

  // Group inscription UI state
  const [groupMode, setGroupMode] = useState(false)
  const [selected, setSelected] = useState<Set<number>>(new Set())

  // Auto-dismiss transient status banner after 4 seconds
  useEffect(() => {
    if (!status) return
    const t = setTimeout(() => setStatus(null), 4000)
    return () => clearTimeout(t)
  }, [status])

  // Load wallets on mount/profile-name change (avoid resetting profile to prevent loops)
  useEffect(() => {
    if (!profile) return
    setError(null)
    setLoading(true)
    api
      .getWallets(profile.name)
      .then((walletList) => {
        setWallets(
          walletList.map((wdto) => ({
            label: wdto.label,
            address: wdto.address,
            isTestnet: wdto.isTestnet,
          }))
        )
      })
      .catch((err) => {
        console.error('initial load failed:', err)
        setError('Unable to load data.')
      })
      .finally(() => setLoading(false))
  }, [profile?.name, setWallets])

  const profileWallets = wallets
  const containers = useMemo(() => profile?.containers ?? [], [profile])
  const inscriptions = useMemo(() => profile?.inscriptions ?? [], [profile])

  // Build "already inscribed" set from many-to-many (array of container_ids)
  const inscribedIds = useMemo(() => {
    const ids: number[] = []
    for (const ins of (inscriptions as any[])) {
      if (Array.isArray((ins as any).container_ids)) {
        ids.push(...(ins as any).container_ids)
      } else if (typeof (ins as any).container_id === 'number') {
        // fallback for legacy data shape
        ids.push((ins as any).container_id)
      }
    }
    return new Set<number>(ids)
  }, [inscriptions])

  const onFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return
    setSelectedFile(file)
    const buf = await file.arrayBuffer()
    const hashBuf = await crypto.subtle.digest('SHA-256', buf)
    const hex = Array.from(new Uint8Array(hashBuf))
      .map((b) => b.toString(16).padStart(2, '0'))
      .join('')
    setFileHash(hex)
  }

  const refreshProfile = async () => {
    if (!profile) return
    const [walletList, profiles] = await Promise.all([
      api.getWallets(profile.name),
      api.getProfiles(),
    ])
    setWallets(
      walletList.map((wdto) => ({
        label: wdto.label,
        address: wdto.address,
        isTestnet: wdto.isTestnet,
      }))
    )
    const me = profiles.find((p) => p.name === profile.name)
    // Only update if the object actually changed to prevent re-renders that could loop
    if (me && JSON.stringify(me) !== JSON.stringify(profile)) {
      setProfile(me)
    }
  }

  const handleUpload = async () => {
    if (!profile || !selectedFile || !fileHash) return
    setLoading(true)
    setStatus(null)
    try {
      await api.saveContainer(profile.name, selectedFile.name, fileHash)
      setStatus(`Uploaded and signed "${selectedFile.name}"`)
      await refreshProfile()
      // reset file selection
      if (fileInputRef.current) fileInputRef.current.value = ''
      setSelectedFile(undefined)
      setFileHash('')
    } catch (err: any) {
      setStatus(`Upload failed: ${err?.message ?? String(err)}`)
    } finally {
      setLoading(false)
    }
  }

  const handleInscribe = async (containerID: number, filename: string) => {
    if (!profile) return
    setLoading(true)
    setStatus(null)
    try {
      const addr = await api.saveInscription(profile.name, containerID)
      setStatus(`Inscribed "${filename}" — TapAddr: ${addr}`)
      await refreshProfile()
    } catch (err: any) {
      setStatus(`Inscription failed: ${err?.message ?? String(err)}`)
    } finally {
      setLoading(false)
    }
  }

  const handleFund = async (inscriptionID: number) => {
    setLoading(true)
    setStatus(null)
    try {
      const txid = await api.fundInscription(inscriptionID)
      setStatus(`Funded. TXID: ${txid}`)
      await refreshProfile()
    } catch (err: any) {
      setStatus(`Fund failed: ${err?.message ?? String(err)}`)
    } finally {
      setLoading(false)
    }
  }

  const handleSpend = async (inscriptionID: number) => {
    setLoading(true)
    setStatus(null)
    try {
      const txid = await api.spendInscription(inscriptionID)
      setStatus(`Spent. TXID: ${txid}`)
      await refreshProfile()
    } catch (err: any) {
      setStatus(`Spend failed: ${err?.message ?? String(err)}`)
    } finally {
      setLoading(false)
    }
  }

  const handleLoadData = (w: Wallet) => {
    setWallet(w)
    navigate('/details')
  }

  const selectedWallet = useMemo(() => profileWallets[0], [profileWallets])

  // ---- Group selection helpers ----
  const toggleGroupMode = () => {
    setGroupMode((v) => {
      if (!v) setSelected(new Set()) // entering group mode -> clear
      return !v
    })
  }

  const toggleSelect = (id: number) => {
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  const clearSelection = () => setSelected(new Set())

  const handleCreateGroup = async () => {
    if (!profile || selected.size === 0) return
    setLoading(true)
    setStatus(null)
    try {
      const addrOrTx = await api.saveGroupInscription(profile.name, Array.from(selected))
      setStatus(`Created group inscription for ${selected.size} file(s). ${addrOrTx ? `Ref: ${addrOrTx}` : ''}`)
      await refreshProfile()
      clearSelection()
      setGroupMode(false)
    } catch (err: any) {
      setStatus(`Group inscription failed: ${err?.message ?? String(err)}`)
    } finally {
      setLoading(false)
    }
  }

  if (!profile) return <Navigate to="/" replace />
  if (loading && !status && activeTab !== 'Wallets') return <Spinner />
  if (error) return <div className="text-red-400 text-center mt-8">{error}</div>

  return (
    <Layout title={profile.name} showSettings network={profile.isTestnet ? 'testnet' : 'mainnet'}>
      <div className="mt-6 space-y-6">
        <button
          onClick={() => {
            setProfile(null)
            setWallets([])
            setWallet(undefined)
            navigate('/')
          }}
          className="button-press glass-effect border border-white/20 rounded-2xl px-4 py-3 hover:border-white/30 transition-all duration-200 flex items-center space-x-2"
        >
          <span>←</span>
          <span className="font-medium">Back</span>
        </button>

        {status && (
          <div className="status-banner">
            <p className="text-sm font-medium text-blue-300">{status}</p>
          </div>
        )}

        <nav className="glass-effect rounded-2xl p-1 border border-white/10">
          <div className="flex space-x-1">
            {(['Files', 'Inscriptions', 'Wallets'] as const).map((tab) => (
              <button
                key={tab}
                onClick={() => setActiveTab(tab)}
                className={`flex-1 px-4 py-3 rounded-xl font-semibold text-sm transition-all duration-200 ${
                  activeTab === tab
                    ? 'tab-active text-white'
                    : 'text-slate-400 hover:text-slate-200 hover:bg-white/5'
                }`}
              >
                {tab}
              </button>
            ))}
          </div>
        </nav>

        {activeTab === 'Files' && (
          <div className="space-y-6">
            <div className="flex items-center justify-between">
              <h2 className="text-xl font-bold text-white">Files</h2>
              <div className="flex items-center gap-2">
                <button
                  onClick={toggleGroupMode}
                  className={`button-press px-4 py-2 rounded-xl border font-medium text-sm transition-all duration-200 ${
                    groupMode
                      ? 'bg-amber-600/20 border-amber-500/50 text-amber-300'
                      : 'glass-effect border-white/20 text-slate-200 hover:border-white/30'
                  }`}
                >
                  {groupMode ? 'Cancel Group' : 'Group Select'}
                </button>
                {groupMode && (
                  <>
                    <button
                      onClick={clearSelection}
                      className="button-press px-4 py-2 rounded-xl glass-effect border border-white/20 hover:border-white/30 font-medium text-sm"
                    >
                      Clear ({selected.size})
                    </button>
                    <button
                      onClick={handleCreateGroup}
                      disabled={selected.size === 0 || loading}
                      className={`button-press px-4 py-2 rounded-xl font-medium text-sm transition-all duration-200 ${
                        selected.size === 0 || loading
                          ? 'bg-slate-700/50 border-slate-600/50 text-slate-500 cursor-not-allowed'
                          : 'bg-emerald-600/20 border-emerald-500/50 text-emerald-300 hover:bg-emerald-600/30'
                      }`}
                    >
                      Create Group ({selected.size})
                    </button>
                  </>
                )}
              </div>
            </div>

            <Card>
              <div className="space-y-4">
                <h3 className="font-semibold text-white">Upload File</h3>
                <div className="flex flex-col space-y-3">
                  <input
                    ref={fileInputRef}
                    type="file"
                    onChange={onFileChange}
                    className="input-field file:mr-4 file:py-2 file:px-4 file:rounded-xl file:border-0 file:text-sm file:font-medium file:bg-blue-600/20 file:text-blue-300 hover:file:bg-blue-600/30"
                  />
                  <button
                    onClick={handleUpload}
                    disabled={!selectedFile || loading}
                    className="button-press bg-gradient-to-r from-blue-600 to-indigo-600 border border-blue-500/50 rounded-2xl px-6 py-3 text-white font-semibold hover:from-blue-500 hover:to-indigo-500 transition-all duration-200 disabled:opacity-50 disabled:cursor-not-allowed glow-border"
                  >
                    {loading ? 'Uploading…' : 'Upload & Sign'}
                  </button>
                </div>
              </div>
            </Card>

            {containers.length === 0 ? (
              <Card>
                <div className="text-center py-8">
                  <p className="text-slate-400">No files uploaded yet</p>
                  <p className="text-slate-500 text-sm mt-1">Upload your first file above</p>
                </div>
              </Card>
            ) : (
              <div className="space-y-3">
                {containers.map((ct: any) => {
                  const alreadyInscribed = inscribedIds.has(ct.id)
                  const selectedForGroup = groupMode && selected.has(ct.id)
                  const disableInscribe = loading || alreadyInscribed || selectedForGroup

                  return (
                    <Card key={ct.id} className="hover:glow-border">
                      <div className="flex items-center justify-between">
                        <div className="flex items-center gap-3 flex-1">
                          {groupMode && (
                            <input
                              type="checkbox"
                              checked={selectedForGroup}
                              onChange={() => toggleSelect(ct.id)}
                              disabled={alreadyInscribed}
                              className="w-5 h-5 rounded-lg border-2 border-white/20 bg-slate-900/50 text-blue-500 focus:ring-blue-500/50 focus:ring-2"
                              title={alreadyInscribed ? 'Already inscribed' : 'Select for group'}
                            />
                          )}
                          <div className="flex-1">
                            <p className="font-semibold text-white">{ct.filename}</p>
                            <p className="text-xs text-slate-400 font-mono break-all">
                              {ct.filehash.substring(0, 16)}...
                            </p>
                            {alreadyInscribed && (
                              <span className="inline-block mt-2 text-xs px-2 py-1 rounded-full bg-green-900/30 border border-green-500/50 text-green-300">
                                Inscribed
                              </span>
                            )}
                          </div>
                        </div>

                        <button
                          onClick={() => handleInscribe(ct.id, ct.filename)}
                          disabled={disableInscribe}
                          className={`button-press px-4 py-2 rounded-xl font-medium text-sm transition-all duration-200 ${
                            disableInscribe 
                              ? 'bg-slate-700/50 border-slate-600/50 text-slate-500 cursor-not-allowed' 
                              : 'bg-gradient-to-r from-blue-600 to-indigo-600 border border-blue-500/50 text-white hover:from-blue-500 hover:to-indigo-500 glow-border'
                          }`}
                        >
                          {alreadyInscribed ? 'Inscribed' : loading ? 'Inscribing…' : 'Inscribe'}
                        </button>
                      </div>
                    </Card>
                  )
                })}
              </div>
            )}
          </div>
        )}

        {activeTab === 'Inscriptions' && (
          <div className="space-y-6">
            <div className="flex items-center justify-between">
              <h2 className="text-xl font-bold text-white">Inscriptions</h2>
              <button
                onClick={async () => {
                  if (!profile) return
                  try {
                    const res = await api.exportInscriptionsCSV(profile.name)
                    if (res.mode === 'saved') {
                      setStatus(`Saved CSV to: ${res.path}`)
                      return
                    }
                    const blob = new Blob([res.csv], { type: 'text/csv;charset=utf-8;' })
                    const url = URL.createObjectURL(blob)
                    const a = document.createElement('a')
                    a.href = url
                    a.download = `${profile.name}-inscriptions.csv`
                    a.click()
                    URL.revokeObjectURL(url)
                  } catch (e: any) {
                    setStatus(`Export failed: ${e?.message ?? String(e)}`)
                  }
                }}
                className="button-press glass-effect border border-white/20 rounded-xl px-4 py-2 hover:border-white/30 font-medium text-sm"
              >
                Export CSV
              </button>
            </div>
            
            {inscriptions.length > 0 ? (
              <div className="space-y-3">
                {(inscriptions as any[]).map((ins: any, i: number) => {
                  const isGroup = Array.isArray(ins.container_ids) && ins.container_ids.length > 1
                  return (
                    <Card key={i} className="hover:glow-border">
                      <div className="space-y-4">
                        <div className="flex items-start justify-between">
                          <div className="flex-1">
                            <div className="flex items-center gap-2 mb-2">
                              <h3 className="font-semibold text-white">
                                {isGroup ? 'Group Inscription' : 'Inscription'}
                              </h3>
                              {isGroup && (
                                <span className="px-2 py-1 text-xs rounded-full bg-indigo-900/30 border border-indigo-500/50 text-indigo-300 font-medium">
                                  Group · {ins.container_ids.length}
                                </span>
                              )}
                            </div>
                            {isGroup ? (
                              <p className="text-sm text-slate-300 mb-1">
                                <span className="font-medium">Container IDs:</span> {(ins.container_ids as number[]).join(', ')}
                              </p>
                            ) : (
                              typeof ins.container_id === 'number' && (
                                <p className="text-sm text-slate-300 mb-1">
                                  <span className="font-medium">Container ID:</span> {ins.container_id}
                                </p>
                              )
                            )}
                            {ins.txid && (
                              <p className="text-sm text-slate-400 font-mono break-all mb-2">
                                <span className="font-medium">TXID:</span> {ins.txid.substring(0, 16)}...
                              </p>
                            )}
                            <div className="flex items-center gap-2">
                              <span className={`px-2 py-1 text-xs rounded-full font-medium ${
                                ins.spent 
                                  ? 'bg-green-900/30 border border-green-500/50 text-green-300' 
                                  : ins.funded 
                                    ? 'bg-amber-900/30 border border-amber-500/50 text-amber-300'
                                    : 'bg-slate-800/50 border border-slate-600/50 text-slate-400'
                              }`}>
                                {ins.spent ? 'Spent' : ins.funded ? 'Funded' : 'New'}
                              </span>
                            </div>
                          </div>
                        </div>
                        <div className="flex space-x-2">
                          <button
                            onClick={() => handleFund(ins.id)}
                            disabled={ins.funded || ins.spent}
                            className={`button-press flex-1 px-4 py-2 rounded-xl font-medium text-sm transition-all duration-200 ${
                              ins.funded || ins.spent 
                                ? 'bg-amber-900/20 border border-amber-700/50 text-amber-600 cursor-not-allowed' 
                                : 'bg-amber-600/20 border border-amber-500/50 text-amber-300 hover:bg-amber-600/30'
                            }`}
                          >
                            {ins.funded || ins.spent ? 'Funded' : 'Fund 1k sats'}
                          </button>
                          <button
                            onClick={() => handleSpend(ins.id)}
                            disabled={!ins.funded || ins.spent}
                            className={`button-press flex-1 px-4 py-2 rounded-xl font-medium text-sm transition-all duration-200 ${
                              (!ins.funded || ins.spent) 
                                ? 'bg-emerald-900/20 border border-emerald-700/50 text-emerald-600 cursor-not-allowed' 
                                : 'bg-emerald-600/20 border border-emerald-500/50 text-emerald-300 hover:bg-emerald-600/30'
                            }`}
                          >
                            {ins.spent ? 'Spent' : 'Spend → Deposit'}
                          </button>
                        </div>
                      </div>
                    </Card>
                  )
                })}
              </div>
            ) : (
              <Card>
                <div className="text-center py-8">
                  <p className="text-slate-400">No inscriptions yet</p>
                  <p className="text-slate-500 text-sm mt-1">Upload and inscribe files to get started</p>
                </div>
              </Card>
            )}
          </div>
        )}

        {activeTab === 'Wallets' && (
          <div className="space-y-6">
            <h2 className="text-xl font-bold text-white">Wallet</h2>
            {!selectedWallet ? (
              <Card>
                <div className="text-center py-8">
                  <p className="text-slate-400">No wallet for this profile</p>
                </div>
              </Card>
            ) : (
              <Card className="hover:glow-border">
                <div className="space-y-4">
                  <div className="flex items-center justify-between">
                    <h3 className="font-bold text-lg text-white">{selectedWallet.label}</h3>
                    <span className={`px-3 py-1 text-xs font-medium rounded-full ${
                      selectedWallet.isTestnet 
                        ? 'bg-emerald-900/30 border border-emerald-500/50 text-emerald-300' 
                        : 'bg-blue-900/30 border border-blue-500/50 text-blue-300'
                    }`}>
                      {selectedWallet.isTestnet ? 'Testnet' : 'Mainnet'}
                    </span>
                  </div>
                  <div className="glass-effect rounded-xl p-4 border border-white/10">
                    <p className="text-xs text-slate-400 mb-1 font-medium">Address</p>
                    <p className="font-mono text-sm text-slate-200 break-all">{selectedWallet.address}</p>
                  </div>
                  <button
                    onClick={() => handleLoadData(selectedWallet)}
                    className="w-full button-press bg-gradient-to-r from-blue-600 to-indigo-600 border border-blue-500/50 rounded-2xl px-6 py-4 text-white font-semibold hover:from-blue-500 hover:to-indigo-500 transition-all duration-200 glow-border"
                  >
                    View Details
                  </button>
                </div>
              </Card>
            )}
          </div>
        )}
      </div>
    </Layout>
  )
}
