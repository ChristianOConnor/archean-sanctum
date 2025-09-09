import React from 'react';

export default function Button({ children, onClick, variant = 'primary', className = '', type = 'button' }: { children: React.ReactNode; onClick?: () => void; variant?: 'primary'|'secondary'; className?: string; type?: 'button'|'submit' }) {
  const base = "px-6 py-4 rounded-2xl font-semibold text-sm transition-all duration-200 border button-press";
  const styles = {
    primary: "bg-gradient-to-r from-blue-600 to-indigo-600 border-blue-500/50 text-white shadow-lg shadow-blue-500/25 hover:from-blue-500 hover:to-indigo-500 hover:shadow-blue-400/30 glow-border",
    secondary: "glass-effect border-white/20 text-slate-200 shadow-lg shadow-black/25 hover:border-white/30 hover:text-white"
  }[variant];
  return (<button type={type} onClick={onClick} className={`${base} ${styles} ${className}`}>{children}</button>);
}