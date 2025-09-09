// Shared DTO types matching backend JSON

export interface WalletDTO {
  label: string
  address: string
  isTestnet?: boolean
}

export interface ProfileDTO {
  name: string
  age?: number
  isTestnet?: boolean
  wallets: WalletDTO[]
  containers: ContainerDTO[]
  inscriptions: InscriptionDTO[]
}

export interface AddressStats {
  funded_txo_sum: number
  spent_txo_sum: number
}

export interface AddressInfo {
  chain_stats: AddressStats
  mempool_stats: AddressStats
}

export interface Tx {
  txid: string
  fee: number
  status: {
    confirmed: boolean
    block_height?: number
    block_time?: number
  }
  vin: Array<{ prevout: { scriptpubkey_address: string; value: number } }>
  vout: Array<{ scriptpubkey_address: string; value: number }>
}

export interface ContainerDTO {
  id: number
  filename: string
  filehash: string
}

export interface InscriptionDTO {
  id: number
  container_id?: number
  container_ids?: number[]
  txid: string
  funded?: boolean
  spent?: boolean
  group?: boolean
  group_hash?: string
}

export interface SplitWalletResult {
  new_address: string
  txid: string
}
