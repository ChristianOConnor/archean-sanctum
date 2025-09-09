// frontend/src/services/api.ts — unified Wails/Web adapter (updated)

import type { ProfileDTO, WalletDTO, SplitWalletResult } from '../types/dto'
export { getAddressInfo, getAddressTxs } from './mempool'

type WailsApp = {
  SplitWallet(profile: string, from: string): Promise<{ new_address: string; txid: string }>
  ListProfilesJSON(): Promise<string>
  ListWalletsJSON(profile: string): Promise<string>
  SaveProfile(name: string, isTestnet: boolean): Promise<void>
  SaveWallet(profile: string, label: string, isTestnet: boolean): Promise<string>
  SaveContainer(profile: string, filename: string, filehash: string): Promise<string>
  SaveInscription(profile: string, containerID: number): Promise<string>
  SaveGroupInscription(profile: string, containerIDs: number[]): Promise<string>
  FundInscription(inscriptionID: number): Promise<string>
  SpendInscription(inscriptionID: number): Promise<string>
  ExportProfileInscriptionsCSV?(profileName: string): Promise<string>
  SaveProfileInscriptionsCSV?(profileName: string): Promise<string>
}

const isWails = !!(window as any)?.go?.main?.App
const W: WailsApp | undefined = (window as any)?.go?.main?.App

const RAW_BASE = (import.meta as any)?.env?.VITE_API_BASE_URL || '/api'
const WEB_BASE = String(RAW_BASE).replace(/\/+$/, '') // trim trailing slashes

async function jsonFetch<T>(path: string, opts: RequestInit = {}): Promise<T> {
  const url = `${WEB_BASE}${path}`
  const method = (opts.method || 'GET').toUpperCase()
  const headers = new Headers(opts.headers || {})
  // Only set JSON content-type when sending a body
  if (method !== 'GET' && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  const r = await fetch(url, { ...opts, headers })
  const contentType = r.headers.get('content-type') || ''
  if (!r.ok) {
    let msg = `${r.status} ${r.statusText}`
    try {
      if (contentType.includes('application/json')) {
        const body = await r.json()
        if (body?.error) msg = body.error
      } else {
        msg = await r.text()
      }
    } catch {}
    throw new Error(msg)
  }
  return (contentType.includes('application/json') ? r.json() : (r.text() as any)) as Promise<T>
}

export const api = {
  // ----- Profiles & Wallets -----
  async getProfiles(): Promise<ProfileDTO[]> {
    if (isWails) {
      const s = await W!.ListProfilesJSON()
      return (JSON.parse(s) as ProfileDTO[]) ?? []
    }
    return jsonFetch<ProfileDTO[]>('/profiles')
  },

  async getWallets(profileName: string): Promise<WalletDTO[]> {
    if (isWails) {
      const s = await W!.ListWalletsJSON(profileName)
      return (JSON.parse(s) as WalletDTO[]) ?? []
    }
    return jsonFetch<WalletDTO[]>(
      `/profiles/${encodeURIComponent(profileName)}/wallets`
    )
  },

  async saveProfile(name: string, isTestnet: boolean): Promise<void> {
    if (isWails) return W!.SaveProfile(name, isTestnet)
    await jsonFetch('/profiles', {
      method: 'POST',
      body: JSON.stringify({ name, isTestnet }),
    })
  },

  // Not implemented by your web main.go; keep Wails path only.
  async saveWallet(profileName: string, label: string, isTestnet: boolean) {
    if (isWails) {
      const address = await W!.SaveWallet(profileName, label, isTestnet)
      return { label, address, isTestnet }
    }
    return jsonFetch<{ label: string; address: string; isTestnet: boolean }>(
      `/profiles/${encodeURIComponent(profileName)}/wallets`,
      { method: 'POST', body: JSON.stringify({ label, isTestnet }) }
    )
  },

  // ----- Containers & Inscriptions -----
  async saveContainer(profileName: string, filename: string, filehash: string) {
    if (isWails) return W!.SaveContainer(profileName, filename, filehash)
    // matches POST /api/containers with { profileName, filename, filehash }
    const r = await jsonFetch<{ token: string }>('/containers', {
      method: 'POST',
      body: JSON.stringify({ profileName, filename, filehash }),
    })
    return r.token
  },

  async saveInscription(profileName: string, containerID: number) {
    if (isWails) return W!.SaveInscription(profileName, containerID)
    // matches POST /api/inscriptions with { profileName, containerID }
    const r = await jsonFetch<{ tapscriptAddress: string }>('/inscriptions', {
      method: 'POST',
      body: JSON.stringify({ profileName, containerID }),
    })
    return r.tapscriptAddress
  },

  async saveGroupInscription(profileName: string, containerIDs: number[]) {
    if (isWails) return (W!.SaveGroupInscription as any)(profileName, containerIDs)
    // matches POST /api/inscriptions/group with { profileName, containerIDs }
    const r = await jsonFetch<{ tapscriptAddress: string }>(
      '/inscriptions/group',
      {
        method: 'POST',
        body: JSON.stringify({ profileName, containerIDs }),
      }
    )
    return r.tapscriptAddress
  },

  async fundInscription(inscriptionID: number) {
    if (isWails) return W!.FundInscription(inscriptionID)
    // web returns { txid }
    const r = await jsonFetch<{ txid: string }>(
      `/inscriptions/${inscriptionID}/fund`,
      { method: 'POST' }
    )
    return r.txid
  },

  async spendInscription(inscriptionID: number) {
    if (isWails) return W!.SpendInscription(inscriptionID)
    // web returns { txid }
    const r = await jsonFetch<{ txid: string }>(
      `/inscriptions/${inscriptionID}/spend`,
      { method: 'POST' }
    )
    return r.txid
  },

  async exportInscriptionsCSV(profileName: string) {
    if (isWails) {
      const anyWin: any = window
      const saver = anyWin?.go?.main?.App?.SaveProfileInscriptionsCSV
      if (typeof saver === 'function') {
        const path = await saver(profileName)
        if (path) return { mode: 'saved' as const, path }
      }
      const exporter = anyWin?.go?.main?.App?.ExportProfileInscriptionsCSV
      if (typeof exporter !== 'function') throw new Error('Export not available')
      const csv = await exporter(profileName)
      return { mode: 'inline' as const, csv }
    }
    // GET /api/profiles/:name/inscriptions.csv
    const r = await fetch(
      `${WEB_BASE}/profiles/${encodeURIComponent(profileName)}/inscriptions.csv`,
      { credentials: 'same-origin' }
    )
    if (!r.ok) throw new Error(`CSV ${r.status}`)
    const csv = await r.text()
    return { mode: 'inline' as const, csv }
  },

  async splitWallet(profileName: string, fromWalletLabel: string): Promise<SplitWalletResult> {
    if (isWails) {
      const res = await W!.SplitWallet(profileName, fromWalletLabel)
      return { new_address: res.new_address, txid: res.txid }
    }
    return jsonFetch<SplitWalletResult>('/wallets/split', {
      method: 'POST',
      body: JSON.stringify({ profileName, fromWalletLabel }),
    })
  },
}

export const splitWallet = api.splitWallet
