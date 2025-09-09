import type { AddressInfo, Tx } from '../types/dto'

const baseUrl = (isTestnet: boolean) =>
  isTestnet ? 'https://mempool.space/testnet/api' : 'https://mempool.space/api'

export async function getAddressInfo(address: string, isTestnet = false): Promise<AddressInfo> {
  const resp = await fetch(`${baseUrl(isTestnet)}/address/${address}`)
  if (!resp.ok) throw new Error(`Failed to fetch address info: ${resp.status}`)
  return resp.json()
}

export async function getAddressTxs(address: string, isTestnet = false): Promise<Tx[]> {
  const resp = await fetch(`${baseUrl(isTestnet)}/address/${address}/txs`)
  if (!resp.ok) throw new Error(`Failed to fetch address txs: ${resp.status}`)
  return resp.json()
}
