import React, { ReactNode } from 'react';
import { Settings as SettingsIcon } from 'lucide-react';
import { useNavigate } from 'react-router-dom';

type Props = {
  children: ReactNode;
  title: string;
  showBack?: boolean;
  showSettings?: boolean;
  network?: 'mainnet' | 'testnet';
}

export default function Layout({ children, title, showSettings = false, network }: Props) {
  const nav = useNavigate();
  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-950 via-slate-900 to-indigo-950 text-white">
      <header className="glass-effect sticky top-0 z-50 flex items-center justify-between p-4 border-b border-white/10">
        <div className="flex items-center space-x-3">
          <h1 className="text-xl font-bold tracking-wide text-glow">{title}</h1>
          {network && (
            <span className={`px-3 py-1 text-xs font-medium rounded-full border ${network === 'testnet' ? 'bg-emerald-900/30 border-emerald-500/50 text-emerald-300' : 'bg-blue-900/30 border-blue-500/50 text-blue-300'}`}>
              {network === 'testnet' ? 'Testnet' : 'Mainnet'}
            </span>
          )}
        </div>
        {showSettings && (
          <button 
            onClick={() => nav('/settings')} 
            className="button-press p-3 rounded-2xl glass-effect border border-white/20 hover:border-blue-500/50 transition-all duration-200"
          >
            <SettingsIcon size={18} />
          </button>
        )}
      </header>
      <main className="p-4 space-y-6 max-w-md mx-auto">{children}</main>
    </div>
  );
}