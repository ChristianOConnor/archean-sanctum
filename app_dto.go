package main

// WalletDTO extends the generated DTO for convenience.
type WalletDTO struct {
	Label     string `json:"label"`
	Address   string `json:"address"`
	IsTestnet bool   `json:"isTestnet,omitempty"`
}

// ProfileDTO is a data transfer object for Profile.
type ProfileDTO struct {
	Name         string           `json:"name"`
	Age          *int             `json:"age,omitempty"`
	IsTestnet    bool             `json:"isTestnet,omitempty"`
	Wallets      []WalletDTO      `json:"wallets"`
	Containers   []ContainerDTO   `json:"containers"`
	Inscriptions []InscriptionDTO `json:"inscriptions"`
}

// ContainerDTO maps Container entity to JSON.
type ContainerDTO struct {
	ID       int    `json:"id"`
	Filename string `json:"filename"`
	Filehash string `json:"filehash"`
}

// SplitResult is returned by SplitWallet.
type SplitResult struct {
	NewAddress string `json:"new_address"`
	Txid       string `json:"txid"`
}

// InscriptionDTO maps Inscription entity to JSON.
// Supports single or group inscriptions.
type InscriptionDTO struct {
	ID           int    `json:"id"`
	Txid         string `json:"txid"`
	Funded       bool   `json:"funded"`
	Spent        bool   `json:"spent"`
	Group        bool   `json:"group"`
	GroupHash    string `json:"group_hash,omitempty"`
	ContainerIDs []int  `json:"container_ids"`
}
