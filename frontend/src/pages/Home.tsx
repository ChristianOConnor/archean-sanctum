import { useContext, useState, useEffect } from 'react'
import { useNavigate, Navigate } from 'react-router-dom'
import { NameContext } from '../contexts/NameContext'
import type { ProfileDTO } from '../types/dto'
import { api } from '../services/api'
import Spinner from '../components/Spinner'
import { Plus } from 'lucide-react'
import Card from '../components/Card'
import Layout from '../components/Layout'

const Home = () => {
  const { profile, setProfile, profiles, setProfiles } = useContext(NameContext)
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [isTestnet, setIsTestnet] = useState(false)
  const nav = useNavigate()

  useEffect(() => {
    setLoading(true)
    api.getProfiles()
      .then((list: ProfileDTO[]) => setProfiles(list))
      .catch(() => setError('Unable to load profiles.'))
      .finally(() => setLoading(false))
  }, [setProfiles])

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!input) return
    setLoading(true)
    try {
      await api.saveProfile(input, isTestnet)
      // create a brand-new ProfileDTO locally
      const newProfile: ProfileDTO = { name: input, age: undefined, isTestnet, wallets: [], containers: [], inscriptions: [] }
      setProfiles([...profiles, newProfile])
      setProfile(newProfile)
      setInput('')
      nav('/display')
    } catch {
      setError('Failed to create profile')
    } finally {
      setLoading(false)
    }
  }

  if (loading) return <Spinner />
  if (error)
    return (
      <div className="text-red-400 text-center mt-8">
        {error}
      </div>
    )
  if (profile) return <Navigate to="/display" replace />

  return (
    <Layout title="Profile Selection">
      <div className="mt-8 space-y-6">
        <div className="text-center space-y-2">
          <h1 className="text-2xl font-bold text-glow">Bitcoin Wallet</h1>
          <p className="text-slate-400 text-sm">Select or create your profile</p>
        </div>

          {profiles.length > 0 ? (
            <div className="space-y-3">
              {profiles.map((p, i) => (
                <Card
                  key={i}
                  onClick={() => {
                    setProfile(p)
                    nav('/display')
                  }}
                  className="hover:glow-border"
                >
                  <div className="flex items-center justify-between">
                    <div>
                      <h3 className="font-semibold text-lg">{p.name}</h3>
                      <p className="text-slate-400 text-sm">
                        {p.isTestnet ? 'Testnet Profile' : 'Mainnet Profile'}
                      </p>
                    </div>
                    <div className="w-3 h-3 rounded-full bg-gradient-to-r from-blue-500 to-indigo-500"></div>
                  </div>
                </Card>
              ))}
            </div>
          ) : (
            <div className="text-center py-8">
              <p className="text-slate-400">No profiles found</p>
              <p className="text-slate-500 text-sm mt-1">Create your first profile below</p>
            </div>
          )}
        <Card>
          <form onSubmit={handleCreate} className="space-y-2">
            <div className="flex items-center space-x-3">
              <div className="p-2 rounded-xl bg-gradient-to-r from-blue-600/20 to-indigo-600/20 border border-blue-500/30">
                <Plus className="text-blue-400" size={18} />
              </div>
              <h2 className="text-lg font-semibold text-white">Create New Profile</h2>
            </div>
            <input
              type="text"
              placeholder="Profile name"
              value={input}
              onChange={e => setInput(e.target.value)}
              className="w-full input-field"
            />
            <div className="flex items-center space-x-3">
              <input
                id="profile-testnet"
                type="checkbox"
                checked={isTestnet}
                onChange={e => setIsTestnet(e.target.checked)}
                className="w-5 h-5 rounded-lg border-2 border-white/20 bg-slate-900/50 text-blue-500 focus:ring-blue-500/50 focus:ring-2"
              />
              <label htmlFor="profile-testnet" className="text-sm font-medium text-slate-300">Use Testnet</label>
            </div>
            <button
              type="submit"
              disabled={!input}
              className="w-full button-press bg-gradient-to-r from-blue-600 to-indigo-600 border border-blue-500/50 rounded-2xl px-6 py-4 text-white font-semibold hover:from-blue-500 hover:to-indigo-500 transition-all duration-200 disabled:opacity-50 disabled:cursor-not-allowed glow-border"
            >
              Create Profile
            </button>
          </form>
        </Card>
      </div>
    </Layout>
  )
}

export default Home
