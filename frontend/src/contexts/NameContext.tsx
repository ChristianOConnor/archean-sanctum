import React, { createContext, useState, ReactNode } from 'react';
import type { ProfileDTO } from '../types/dto';

export interface Wallet {
  label:       string
  address:     string
  isTestnet?:  boolean
}


export interface Context {
  // now a list of full ProfileDTOs
  profiles: ProfileDTO[];
  setProfiles: (profiles: ProfileDTO[]) => void;
  // the currently-selected profile (or null)
  profile: ProfileDTO | null;
  setProfile: (profile: ProfileDTO | null) => void;
  // wallets for the current profile
  wallets: Wallet[];
  setWallets: (ws: Wallet[]) => void;
  wallet?: Wallet
  setWallet: (w: Wallet|undefined) => void
}

export const NameContext = createContext<Context>({
  profiles: [],
  setProfiles: () => {},
  profile: null,
  setProfile: () => {},
  wallets: [],
  setWallets: () => {},
  wallet: undefined,
  setWallet: () => {},
})

export const NameProvider: React.FC<{ children: ReactNode }> = ({ children }) => {
  const [profiles, setProfiles] = useState<ProfileDTO[]>([]);
  const [profile, setProfile] = useState<ProfileDTO | null>(null);
  const [wallets, setWallets] = useState<Wallet[]>([]);
  const [wallet, setWallet] = useState<Wallet | undefined>(undefined);

  return (
    <NameContext.Provider
      value={{
        profiles,
        setProfiles,
        profile,
        setProfile,
        wallets,
        setWallets,
        wallet,
        setWallet,
      }}
    >
      {children}
    </NameContext.Provider>
  );
};
