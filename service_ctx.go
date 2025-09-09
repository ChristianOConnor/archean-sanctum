package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"archean-sanctum/ent"
	"archean-sanctum/ent/container"
	entuser "archean-sanctum/ent/user"
	"archean-sanctum/ent/wallet"

	"github.com/btcsuite/btcd/btcec/v2"
)

// nextNumberedWalletLabel returns "Wallet 1", "Wallet 2", ... for the given user,
// picking the first number that isn't already used as a label.
func nextNumberedWalletLabel(ctx context.Context, wc *ent.WalletClient, userID int) (string, error) {
	for i := 1; i <= 9999; i++ {
		candidate := fmt.Sprintf("Wallet %d", i)
		exists, err := wc.Query().
			Where(wallet.HasUserWith(entuser.IDEQ(userID)), wallet.LabelEQ(candidate)).
			Exist(ctx)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("no available wallet label")
}

// ListProfilesCtx returns profiles with active wallets, containers, inscriptions.
func (a *App) ListProfilesCtx(ctx context.Context) ([]ProfileDTO, error) {
	users, err := a.client.User.Query().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}

	out := make([]ProfileDTO, 0, len(users))
	for _, u := range users {
		// wallets
		ws, err := u.QueryWallets().Where(wallet.Active(true)).All(ctx)
		if err != nil {
			return nil, fmt.Errorf("query wallets: %w", err)
		}
		wdtos := make([]WalletDTO, 0, len(ws))
		for _, w := range ws {
			wdtos = append(wdtos, WalletDTO{Label: w.Label, Address: w.Address, IsTestnet: w.Testnet})
		}

		// containers
		cs, err := u.QueryContainers().All(ctx)
		if err != nil {
			return nil, fmt.Errorf("query containers: %w", err)
		}
		cdto := make([]ContainerDTO, 0, len(cs))
		for _, ct := range cs {
			cdto = append(cdto, ContainerDTO{ID: ct.ID, Filename: ct.Filename, Filehash: ct.Filehash})
		}

		// inscriptions (many-to-many)
		ins, err := u.QueryInscriptions().All(ctx)
		if err != nil {
			return nil, fmt.Errorf("query inscriptions: %w", err)
		}
		idtos := make([]InscriptionDTO, 0, len(ins))
		for _, ie := range ins {
			cts, err := ie.QueryContainers().All(ctx)
			if err != nil {
				return nil, fmt.Errorf("loading containers for inscription %d: %w", ie.ID, err)
			}
			containerIDs := make([]int, 0, len(cts))
			for _, c := range cts {
				containerIDs = append(containerIDs, c.ID)
			}
			idtos = append(idtos, InscriptionDTO{
				ID:           ie.ID,
				Txid:         ie.Txid,
				Funded:       ie.Funded,
				Spent:        ie.Spent,
				Group:        ie.Group,
				GroupHash:    ie.GroupHash,
				ContainerIDs: containerIDs,
			})
		}

		var age *int
		if v := u.Age; v != 0 {
			age = &v
		}
		out = append(out, ProfileDTO{
			Name:         u.Name,
			Age:          age,
			IsTestnet:    u.Testnet,
			Wallets:      wdtos,
			Containers:   cdto,
			Inscriptions: idtos,
		})
	}
	return out, nil
}

func (a *App) ListWalletsCtx(ctx context.Context, profileName string) ([]WalletDTO, error) {
	userEnt, err := a.client.User.Query().Where(entuser.NameEQ(profileName)).Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("finding profile %q: %w", profileName, err)
	}
	ws, err := userEnt.QueryWallets().Where(wallet.Active(true)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query wallets: %w", err)
	}
	out := make([]WalletDTO, 0, len(ws))
	for _, w := range ws {
		out = append(out, WalletDTO{Label: w.Label, Address: w.Address, IsTestnet: w.Testnet})
	}
	return out, nil
}

func (a *App) SaveProfileCtx(ctx context.Context, name string, isTestnet bool) error {
	exists, err := a.client.User.Query().Where(entuser.NameEQ(name)).Exist(ctx)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	tx, err := a.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
			panic(r)
		}
	}()

	userEnt, err := tx.User.Create().
		SetName(name).
		SetTestnet(isTestnet).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	// Numbered, per-profile labeling (Wallet 1, Wallet 2, …)
	label, err := nextNumberedWalletLabel(ctx, tx.Wallet, userEnt.ID)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	addr, hexKey, err := generateTaprootAddressAndKey(isTestnet)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	if _, err := tx.Wallet.Create().
		SetLabel(label).
		SetAddress(addr).
		SetPrivateKey(hexKey).
		SetTestnet(isTestnet).
		SetActive(true).
		SetUser(userEnt).
		Save(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (a *App) SaveWalletCtx(ctx context.Context, profile, label string, isTestnet bool) (string, error) {
	addr, hexKey, err := generateTaprootAddressAndKey(isTestnet)
	if err != nil {
		return "", err
	}
	userEnt, err := a.client.User.Query().Where(entuser.NameEQ(profile)).Only(ctx)
	if err != nil {
		return "", fmt.Errorf("finding profile: %w", err)
	}
	if strings.TrimSpace(label) == "" {
		// Auto-pick next "Wallet N"
		if label, err = nextNumberedWalletLabel(ctx, a.client.Wallet, userEnt.ID); err != nil {
			return "", err
		}
	}
	if exists, err := a.client.Wallet.Query().
		Where(wallet.HasUserWith(entuser.NameEQ(profile)), wallet.LabelEQ(label)).
		Exist(ctx); err != nil {
		return "", err
	} else if exists {
		return "", fmt.Errorf("wallet label %q already exists for user %q", label, profile)
	}
	if _, err := a.client.Wallet.Create().
		SetLabel(label).
		SetAddress(addr).
		SetPrivateKey(hexKey).
		SetTestnet(isTestnet).
		SetActive(false).
		SetUserID(userEnt.ID).
		Save(ctx); err != nil {
		return "", fmt.Errorf("saving wallet: %w", err)
	}
	return addr, nil
}

func (a *App) SaveContainerCtx(ctx context.Context, profileName, filename, filehash string) (string, error) {
	userEnt, err := a.client.User.Query().Where(entuser.NameEQ(profileName)).Only(ctx)
	if err != nil {
		return "", fmt.Errorf("profile %q not found: %w", profileName, err)
	}
	if _, err := a.client.Container.Create().
		SetFilename(filename).
		SetFilehash(filehash).
		SetUser(userEnt).
		Save(ctx); err != nil {
		return "", fmt.Errorf("creating container record: %w", err)
	}
	return filehash, nil
}

// Single-container inscription (group=false)
func (a *App) SaveInscriptionCtx(ctx context.Context, profileName string, containerID int) (string, error) {
	userEnt, err := a.client.User.Query().Where(entuser.NameEQ(profileName)).Only(ctx)
	if err != nil {
		return "", fmt.Errorf("profile %q not found: %w", profileName, err)
	}
	cont, err := a.client.Container.Query().Where(container.IDEQ(containerID)).Only(ctx)
	if err != nil {
		return "", fmt.Errorf("container %d not found: %w", containerID, err)
	}
	isTestnet := userEnt.Testnet

	// tapscript priv + addr for the (single) filehash
	tapPriv, err := btcec.NewPrivateKey()
	if err != nil {
		return "", fmt.Errorf("gen tapscript priv: %w", err)
	}
	tapPrivHex := hex.EncodeToString(tapPriv.Serialize())
	tapAddr, err := generateTapscriptAddress(tapPrivHex, cont.Filehash, isTestnet)
	if err != nil {
		return "", err
	}
	// deposit key/addr
	depAddr, depPrivHex, err := generateTaprootAddressAndKey(isTestnet)
	if err != nil {
		return "", err
	}

	// Create inscription and attach the single container
	ins, err := a.client.Inscription.Create().
		SetUser(userEnt).
		SetTapscriptPrivateKey(tapPrivHex).
		SetTapscriptAddress(tapAddr).
		SetDepositPrivateKey(depPrivHex).
		SetDepositAddress(depAddr).
		SetGroup(false).
		AddContainerIDs(cont.ID).
		Save(ctx)
	if err != nil {
		return "", fmt.Errorf("creating inscription: %w", err)
	}
	return ins.TapscriptAddress, nil
}

// Group inscription (group=true) using byte-concat hash:
// 1) collect each container's 32-byte filehash (hex)
// 2) sort the hex strings (order-independent)
// 3) hex-decode each to raw 32 bytes and concatenate
// 4) groupHashHex = sha256(concat) as hex
func (a *App) SaveGroupInscriptionCtx(ctx context.Context, profileName string, containerIDs []int) (string, error) {
	if len(containerIDs) == 0 {
		return "", fmt.Errorf("no containers selected")
	}

	// Load user
	userEnt, err := a.client.User.Query().Where(entuser.NameEQ(profileName)).Only(ctx)
	if err != nil {
		return "", fmt.Errorf("profile %q not found: %w", profileName, err)
	}

	// Load containers & ensure they belong to the user
	cts, err := a.client.Container.Query().Where(container.IDIn(containerIDs...)).All(ctx)
	if err != nil {
		return "", fmt.Errorf("load containers: %w", err)
	}
	if len(cts) != len(containerIDs) {
		return "", fmt.Errorf("some containers not found")
	}
	for _, c := range cts {
		owner, err := c.QueryUser().Only(ctx)
		if err != nil || owner.ID != userEnt.ID {
			return "", fmt.Errorf("container %d does not belong to user %q", c.ID, profileName)
		}
	}

	// Collect 64-hex hashes and sort for determinism
	hexes := make([]string, 0, len(cts))
	for _, c := range cts {
		if len(c.Filehash) != 64 {
			return "", fmt.Errorf("filehash for container %d must be 64 hex chars", c.ID)
		}
		hexes = append(hexes, c.Filehash)
	}
	sort.Strings(hexes)

	// Decode to raw bytes and concatenate
	concat := make([]byte, 0, 32*len(hexes))
	for _, h := range hexes {
		b, err := hex.DecodeString(h)
		if err != nil {
			return "", fmt.Errorf("decode filehash %q: %w", h, err)
		}
		if len(b) != 32 {
			return "", fmt.Errorf("filehash must decode to 32 bytes (got %d)", len(b))
		}
		concat = append(concat, b...)
	}

	// sha256(concat) -> groupHashHex
	sum := sha256.Sum256(concat)
	groupHashHex := hex.EncodeToString(sum[:]) // 64-hex (32 bytes)

	// tapscript key/address for the group hash (revealed on spend)
	tapPriv, err := btcec.NewPrivateKey()
	if err != nil {
		return "", fmt.Errorf("gen tapscript priv: %w", err)
	}
	tapPrivHex := hex.EncodeToString(tapPriv.Serialize())
	tapAddr, err := generateTapscriptAddress(tapPrivHex, groupHashHex, userEnt.Testnet)
	if err != nil {
		return "", err
	}

	// deposit key/address (key-path P2TR)
	depAddr, depPrivHex, err := generateTaprootAddressAndKey(userEnt.Testnet)
	if err != nil {
		return "", err
	}

	// Create group inscription and attach all containers
	ins, err := a.client.Inscription.Create().
		SetUser(userEnt).
		SetTapscriptPrivateKey(tapPrivHex).
		SetTapscriptAddress(tapAddr).
		SetDepositPrivateKey(depPrivHex).
		SetDepositAddress(depAddr).
		SetGroup(true).
		SetGroupHash(groupHashHex).
		AddContainerIDs(containerIDs...).
		Save(ctx)
	if err != nil {
		return "", fmt.Errorf("creating group inscription: %w", err)
	}
	return ins.TapscriptAddress, nil
}

func (a *App) FundInscriptionCtx(ctx context.Context, inscriptionID int) (string, error) {
	ins, err := a.client.Inscription.Get(ctx, inscriptionID)
	if err != nil {
		return "", fmt.Errorf("inscription not found: %w", err)
	}
	userEnt, err := ins.QueryUser().Only(ctx)
	if err != nil {
		return "", fmt.Errorf("inscription has no user: %w", err)
	}

	// serialize by user
	mu := a.getLock(userEnt.Name)
	mu.Lock()
	defer mu.Unlock()

	fromW, err := userEnt.QueryWallets().
		Where(wallet.Active(true), wallet.Testnet(userEnt.Testnet)).First(ctx)
	if err != nil {
		if fromW, err = userEnt.QueryWallets().
			Where(wallet.Testnet(userEnt.Testnet)).First(ctx); err != nil {
			return "", fmt.Errorf("no user wallet on correct network: %w", err)
		}
	}

	newAddr, newHexKey, err := generateTaprootAddressAndKey(userEnt.Testnet)
	if err != nil {
		return "", err
	}
	const amount = int64(2500)

	txid, err := buildAndBroadcastTaprootTx(fromW.PrivateKey, fromW.Address, ins.TapscriptAddress, newAddr, amount, userEnt.Testnet)
	if err != nil {
		return "", err
	}

	tx, err := a.client.Tx(ctx)
	if err != nil {
		return "", fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if r := recover(); r != nil {
			_ = tx.Rollback()
			panic(r)
		}
	}()

	if _, err := tx.Inscription.UpdateOneID(inscriptionID).
		SetTxid(txid).SetFunded(true).SetFundTxid(txid).Save(ctx); err != nil {
		_ = tx.Rollback()
		return "", fmt.Errorf("update inscription txid: %w", err)
	}

	// New active wallet gets the next “Wallet N”
	label, err := nextNumberedWalletLabel(ctx, tx.Wallet, userEnt.ID)
	if err != nil {
		_ = tx.Rollback()
		return "", err
	}

	if _, err := tx.Wallet.Create().
		SetLabel(label).
		SetAddress(newAddr).
		SetPrivateKey(newHexKey).
		SetTestnet(userEnt.Testnet).
		SetActive(true).
		SetUser(userEnt).
		Save(ctx); err != nil {
		_ = tx.Rollback()
		return "", fmt.Errorf("create rotated wallet: %w", err)
	}

	if _, err := tx.Wallet.UpdateOneID(fromW.ID).SetActive(false).Save(ctx); err != nil {
		_ = tx.Rollback()
		return "", fmt.Errorf("deactivate old wallet: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit rotation: %w", err)
	}
	return txid, nil
}

func (a *App) SpendInscriptionCtx(ctx context.Context, inscriptionID int) (string, error) {
	ins, err := a.client.Inscription.Get(ctx, inscriptionID)
	if err != nil {
		return "", fmt.Errorf("inscription not found: %w", err)
	}
	userEnt, err := ins.QueryUser().Only(ctx)
	if err != nil {
		return "", fmt.Errorf("load user: %w", err)
	}

	// Determine which hash to reveal in the tapscript spend:
	// single → container filehash; group → group_hash
	var filehashHex string
	if ins.Group {
		if ins.GroupHash == "" {
			return "", fmt.Errorf("group inscription missing group hash")
		}
		filehashHex = ins.GroupHash
	} else {
		cts, err := ins.QueryContainers().All(ctx)
		if err != nil || len(cts) != 1 {
			return "", fmt.Errorf("single inscription should have exactly one container")
		}
		filehashHex = cts[0].Filehash
	}

	txid, err := buildAndBroadcastTapscriptSpend(
		ins.TapscriptPrivateKey,
		filehashHex,
		ins.TapscriptAddress,
		ins.DepositAddress,
		userEnt.Testnet,
	)
	if err != nil {
		return "", err
	}
	if _, err := a.client.Inscription.UpdateOneID(inscriptionID).
		SetTxid(txid).SetSpent(true).SetSpendTxid(txid).Save(ctx); err != nil {
		return "", fmt.Errorf("update inscription txid: %w", err)
	}
	return txid, nil
}

// ExportProfileInscriptionsCSVCtx returns a CSV string of all inscriptions for a profile.
// Columns: type,single_or_group_count,fund_txid,spend_txid,hash,tapscript_address,deposit_address
func (a *App) ExportProfileInscriptionsCSVCtx(ctx context.Context, profileName string) (string, error) {
	userEnt, err := a.client.User.Query().Where(entuser.NameEQ(profileName)).Only(ctx)
	if err != nil {
		return "", fmt.Errorf("profile %q not found: %w", profileName, err)
	}
	ins, err := userEnt.QueryInscriptions().All(ctx)
	if err != nil {
		return "", fmt.Errorf("query inscriptions: %w", err)
	}
	// Build CSV in-memory
	// header
	var b strings.Builder
	b.WriteString("type,count,fund_txid,spend_txid,hash,tapscript_address,deposit_address\n")
	for _, ie := range ins {
		// Determine count & hash
		count := 0
		var hash string
		if ie.Group {
			hash = ie.GroupHash
			cts, _ := ie.QueryContainers().All(ctx)
			count = len(cts)
		} else {
			cts, _ := ie.QueryContainers().All(ctx)
			count = len(cts)
			if count == 1 {
				hash = cts[0].Filehash
			}
		}
		typ := "single"
		if ie.Group {
			typ = "group"
		}
		// CSV row
		fmt.Fprintf(&b, "%s,%d,%s,%s,%s,%s,%s\n",
			typ,
			count,
			ie.FundTxid,
			ie.SpendTxid,
			hash,
			ie.TapscriptAddress,
			ie.DepositAddress,
		)
	}
	return b.String(), nil
}

func (a *App) SplitWalletCtx(ctx context.Context, profileName, fromLabel string) (SplitResult, error) {
	userEnt, err := a.client.User.Query().Where(entuser.NameEQ(profileName)).Only(ctx)
	if err != nil {
		return SplitResult{}, fmt.Errorf("profile %q not found: %w", profileName, err)
	}
	fromW, err := userEnt.QueryWallets().Where(wallet.LabelEQ(fromLabel)).Only(ctx)
	if err != nil {
		return SplitResult{}, fmt.Errorf("wallet %q not found for user %q: %w", fromLabel, profileName, err)
	}
	userEnt, err = fromW.QueryUser().Only(ctx)
	if err != nil {
		return SplitResult{}, fmt.Errorf("loading owner of wallet %q: %w", fromLabel, err)
	}
	newAddr, hexKey, err := generateTaprootAddressAndKey(fromW.Testnet)
	if err != nil {
		return SplitResult{}, err
	}
	// Use next “Wallet N”
	splitLabel, err := nextNumberedWalletLabel(ctx, a.client.Wallet, userEnt.ID)
	if err != nil {
		return SplitResult{}, err
	}
	if _, err := a.client.Wallet.Create().
		SetLabel(splitLabel).
		SetAddress(newAddr).
		SetPrivateKey(hexKey).
		SetTestnet(fromW.Testnet).
		SetUserID(userEnt.ID).
		Save(ctx); err != nil {
		return SplitResult{}, fmt.Errorf("saving new wallet: %w", err)
	}
	return SplitResult{NewAddress: newAddr, Txid: ""}, nil
}
