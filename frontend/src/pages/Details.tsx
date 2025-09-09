import React, { useContext, useEffect, useState } from 'react'
import { Navigate, Link, useNavigate } from 'react-router-dom'
import { NameContext } from '../contexts/NameContext'
import Card from '../components/Card'
import Layout from '../components/Layout'
import Spinner from '../components/Spinner'
import { getAddressInfo, getAddressTxs } from '../services/api'
import type { AddressInfo, Tx } from '../types/dto'

export default function Details() {
  const { profile, wallet } = useContext(NameContext)
  const nav = useNavigate()
  const [info, setInfo] = useState<AddressInfo | null>(null)
  const [txs, setTxs] = useState<Tx[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!wallet) return
    setLoading(true)
    setError(null)

    Promise.all([
      getAddressInfo(wallet.address, wallet.isTestnet),
      getAddressTxs(wallet.address, wallet.isTestnet),
    ])
      .then(([infoData, txList]) => {
        setInfo(infoData)
        setTxs(txList)
      })
      .catch((err) => {
        console.error(err)
        setError('Failed to load wallet details.')
      })
      .finally(() => setLoading(false))
  }, [wallet])

  if (!profile) return <Navigate to="/" replace />
  if (!wallet) return <Navigate to="/display" replace />
  if (loading) return <Spinner />
  if (error)
    return <div className="text-red-400 text-center mt-8">{error}</div>

  const balanceSat =
    (info!.chain_stats.funded_txo_sum - info!.chain_stats.spent_txo_sum) +
    (info!.mempool_stats.funded_txo_sum - info!.mempool_stats.spent_txo_sum)
  const balanceBtc = (balanceSat / 1e8).toFixed(8)

  return (
    <Layout title={wallet.label}>
      <div className="mt-6 space-y-6">
        <div className="text-center space-y-2">
          <h2 className="text-2xl font-bold text-glow">Wallet Details</h2>
          <p className="text-slate-400 text-sm">Balance and transaction history</p>
        </div>

        <Card>
          <div className="space-y-4">
            <h3 className="font-semibold text-white">Address</h3>
            <div className="glass-effect rounded-xl p-4 border border-white/10">
              <p className="font-mono text-sm text-slate-200 break-all">{wallet.address}</p>
            </div>
          </div>
        </Card>

        <Card>
          <div className="space-y-4">
            <h3 className="font-semibold text-white">Balance</h3>
            <div className="text-center py-6">
              <p className="text-3xl font-bold text-glow">{balanceBtc} BTC</p>
              <p className="text-slate-400 text-sm mt-1">{balanceSat.toLocaleString()} sats</p>
            </div>
          </div>
        </Card>

        <div className="space-y-4">
          <h3 className="text-xl font-bold text-white">Transactions</h3>
        {txs.length === 0 ? (
            <Card>
              <div className="text-center py-8">
                <p className="text-slate-400">No transactions found</p>
                <p className="text-slate-500 text-sm mt-1">This wallet has no transaction history</p>
              </div>
            </Card>
        ) : (
            <div className="space-y-3 max-h-96 overflow-y-auto">
            {txs.map((tx) => (
                <Card key={tx.txid} className="hover:glow-border">
                  <div className="space-y-2">
                    <div className="flex items-center justify-between">
                      <p className="font-mono text-sm text-slate-200">{tx.txid.substring(0, 16)}...</p>
                      <span className={`px-2 py-1 text-xs rounded-full font-medium ${
                        tx.status.confirmed
                          ? 'bg-green-900/30 border border-green-500/50 text-green-300'
                          : 'bg-amber-900/30 border border-amber-500/50 text-amber-300'
                      }`}>
                        {tx.status.confirmed ? 'Confirmed' : 'Pending'}
                      </span>
                    </div>
                    <p className="text-sm text-slate-400">
                      {tx.status.confirmed
                        ? `Block ${tx.status.block_height}`
                        : 'Unconfirmed'}
                    </p>
                  </div>
                </Card>
            ))}
            </div>
        )}
        </div>

        <button
          onClick={() => nav('/display')}
          className="w-full button-press glass-effect border border-white/20 rounded-2xl px-6 py-4 hover:border-white/30 transition-all duration-200 flex items-center justify-center space-x-2"
        >
          <span>←</span>
          <span className="font-medium">Back to Profile</span>
        </button>
      </div>
    </Layout>
  )
}
