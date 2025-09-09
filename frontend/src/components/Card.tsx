import React, { ReactNode } from 'react';

export default function Card({ children, onClick, className = '' }: { children: ReactNode; onClick?: () => void; className?: string }) {
  const base = "glass-effect rounded-2xl p-5 shadow-2xl transition-all duration-300 border border-white/10";
  const interact = onClick ? "cursor-pointer card-hover button-press" : '';
  return <div onClick={onClick} className={`${base} ${interact} ${className}`}>{children}</div>;
}