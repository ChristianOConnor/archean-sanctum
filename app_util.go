package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcec/v2/schnorr"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

// generateTaprootAddressAndKey creates a new private key and Taproot address
// for either mainnet or testnet, returning the Bech32m address and hex private key.
func generateTaprootAddressAndKey(isTestnet bool) (string, string, error) {
	privKey, err := btcec.NewPrivateKey()
	if err != nil {
		return "", "", fmt.Errorf("generate privkey: %w", err)
	}
	tapKey := txscript.ComputeTaprootKeyNoScript(privKey.PubKey())
	xOnly := schnorr.SerializePubKey(tapKey)

	params := &chaincfg.MainNetParams
	if isTestnet {
		params = &chaincfg.TestNet3Params
	}
	addr, err := btcutil.NewAddressTaproot(xOnly, params)
	if err != nil {
		return "", "", fmt.Errorf("create taproot address: %w", err)
	}
	hexKey := hex.EncodeToString(privKey.Serialize())
	return addr.String(), hexKey, nil
}

// deriveInscriptionSecret deterministically derives a 32-byte preimage and its SHA-256
// from the internal private key and the filehash bytes.
func deriveInscriptionSecret(internalPriv32 []byte, filehash32 []byte) (preimage [32]byte, hash [32]byte) {
	h := sha256.New()
	h.Write([]byte("archean-sanctum/tapscript-secret/v1:"))
	h.Write(internalPriv32)
	h.Write(filehash32)
	sum := h.Sum(nil) // 32 bytes
	copy(preimage[:], sum)
	hash = sha256.Sum256(preimage[:])
	return preimage, hash
}

// generateTapscriptAddress commits to a single-leaf tapscript that reveals the Ordinals
// envelope, enforces SHA256(preimage), and then REQUIRES a Schnorr signature with the
// x-only *internal* pubkey. Script:
//
//	OP_FALSE OP_IF
//	  "ord"
//	  0x01
//	  "application/octet-stream"
//	  OP_0
//	  <32-byte filehash>
//	OP_ENDIF
//	OP_SHA256 <32-byte secret_hash> OP_EQUALVERIFY
//	<xonly-internal-pubkey> OP_CHECKSIG
//
// The preimage is derived deterministically from (internal key, filehash).
func generateTapscriptAddress(internalPrivHex string, filehashHex string, isTestnet bool) (string, error) {
	privBytes, err := hex.DecodeString(internalPrivHex)
	if err != nil {
		return "", fmt.Errorf("decode privkey: %w", err)
	}
	privKey, _ := btcec.PrivKeyFromBytes(privBytes)
	xOnlyInternal := schnorr.SerializePubKey(privKey.PubKey()) // 32 bytes

	fhBytes, err := hex.DecodeString(filehashHex)
	if err != nil {
		return "", fmt.Errorf("decode filehash hex: %w", err)
	}
	if len(fhBytes) != 32 {
		return "", fmt.Errorf("filehash must be 32 bytes (64 hex chars)")
	}
	// Derive preimage+hash used by the guard:
	preimage, secretHash := deriveInscriptionSecret(privBytes, fhBytes)
	_ = preimage // used at spend time; address commit only uses secretHash

	contentType := []byte("application/octet-stream")
	script, err := txscript.NewScriptBuilder().
		AddOp(txscript.OP_FALSE).
		AddOp(txscript.OP_IF).
		AddData([]byte("ord")).
		AddData([]byte{0x01}). // tag = 1 => content type
		AddData(contentType).
		AddOp(txscript.OP_0).
		AddData(fhBytes).
		AddOp(txscript.OP_ENDIF).
		AddOp(txscript.OP_SHA256).
		AddData(secretHash[:]).
		AddOp(txscript.OP_EQUALVERIFY).
		AddData(xOnlyInternal).
		AddOp(txscript.OP_CHECKSIG).
		Script()
	if err != nil {
		return "", fmt.Errorf("build inscription script: %w", err)
	}

	leaf := txscript.NewBaseTapLeaf(script)
	tree := txscript.AssembleTaprootScriptTree(leaf)
	th := tree.RootNode.TapHash()
	tapKey := txscript.ComputeTaprootOutputKey(privKey.PubKey(), th[:])
	xOnly := schnorr.SerializePubKey(tapKey)

	params := &chaincfg.MainNetParams
	if isTestnet {
		params = &chaincfg.TestNet3Params
	}
	addr, err := btcutil.NewAddressTaproot(xOnly, params)
	if err != nil {
		return "", fmt.Errorf("create taproot (tapscript) address: %w", err)
	}
	return addr.String(), nil
}

// buildAndBroadcastTapscriptSpend spends a single-leaf tapscript output containing an Ordinals
// inscription envelope and a SHA-256 preimage guard, and REQUIRES a Schnorr signature.
// Witness per input:  [ <sig>, <preimage>, <script>, <control-block> ].
func buildAndBroadcastTapscriptSpend(
	internalPrivHex string,
	filehashHex string,
	tapscriptAddr string,
	destAddr string,
	isTestnet bool,
) (string, error) {
	// Decode keys/params
	privBytes, err := hex.DecodeString(internalPrivHex)
	if err != nil {
		return "", fmt.Errorf("decode privkey: %w", err)
	}
	privKey, _ := btcec.PrivKeyFromBytes(privBytes)
	xOnlyInternal := schnorr.SerializePubKey(privKey.PubKey())

	params := &chaincfg.MainNetParams
	if isTestnet {
		params = &chaincfg.TestNet3Params
	}

	// Decode addresses
	srcAddr, err := btcutil.DecodeAddress(tapscriptAddr, params)
	if err != nil {
		return "", fmt.Errorf("decode tapscript addr: %w", err)
	}
	srcPkScript, err := txscript.PayToAddrScript(srcAddr)
	if err != nil {
		return "", fmt.Errorf("source pkscript: %w", err)
	}

	dst, err := btcutil.DecodeAddress(destAddr, params)
	if err != nil {
		return "", fmt.Errorf("decode dest addr: %w", err)
	}
	dstPkScript, err := txscript.PayToAddrScript(dst)
	if err != nil {
		return "", fmt.Errorf("dest pkscript: %w", err)
	}

	// Fetch UTXOs at tapscriptAddr
	utxoURL := fmt.Sprintf("%s/address/%s/utxo", mempoolBaseURL(isTestnet), tapscriptAddr)
	resp, err := http.Get(utxoURL)
	if err != nil {
		return "", fmt.Errorf("fetch utxos: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("utxo http %d: %s", resp.StatusCode, string(body))
	}
	var utxos []mempoolUTXO
	if err := json.NewDecoder(resp.Body).Decode(&utxos); err != nil {
		return "", fmt.Errorf("decode utxos: %w", err)
	}
	if len(utxos) == 0 {
		return "", fmt.Errorf("no UTXOs to spend")
	}

	// Fee estimate (script-path input is larger; be conservative).
	feeRate, err := fetchHighPriorityFeeRate(isTestnet)
	if err != nil {
		// Fallbacks
		feeRate = 15
		if isTestnet {
			feeRate = 2
		}
	}
	totalIn := int64(0)
	for _, u := range utxos {
		totalIn += u.Value
	}
	// Rough: overhead ~10, ~160 vB per script-path input, ~43 vB per output.
	vbytes := int64(10 + len(utxos)*160 + 43)
	fee := feeRate * vbytes
	amountOut := totalIn - fee
	const dust int64 = 546
	if amountOut <= dust {
		return "", fmt.Errorf("balance too small to spend after fees: %d", amountOut)
	}

	// Rebuild the exact same script leaf and control block.
	fhBytes, err := hex.DecodeString(filehashHex)
	if err != nil {
		return "", fmt.Errorf("decode filehash hex: %w", err)
	}
	if len(fhBytes) != 32 {
		return "", fmt.Errorf("filehash must be 32 bytes (64 hex chars)")
	}
	preimage, secretHash := deriveInscriptionSecret(privBytes, fhBytes)

	contentType := []byte("application/octet-stream")
	script, err := txscript.NewScriptBuilder().
		AddOp(txscript.OP_FALSE).
		AddOp(txscript.OP_IF).
		AddData([]byte("ord")).
		AddData([]byte{0x01}).
		AddData(contentType).
		AddOp(txscript.OP_0).
		AddData(fhBytes).
		AddOp(txscript.OP_ENDIF).
		AddOp(txscript.OP_SHA256).
		AddData(secretHash[:]).
		AddOp(txscript.OP_EQUALVERIFY).
		AddData(xOnlyInternal).
		AddOp(txscript.OP_CHECKSIG).
		Script()
	if err != nil {
		return "", fmt.Errorf("build inscription script: %w", err)
	}

	leaf := txscript.NewBaseTapLeaf(script)
	tree := txscript.AssembleTaprootScriptTree(leaf)
	ctrl := tree.LeafMerkleProofs[0].ToControlBlock(privKey.PubKey())
	ctrlBytes, err := ctrl.ToBytes()
	if err != nil {
		return "", fmt.Errorf("control block bytes: %w", err)
	}

	// Build tx (sweep all inputs to dest)
	tx := wire.NewMsgTx(wire.TxVersion)
	for _, u := range utxos {
		h, err := chainhashFromString(u.TxID)
		if err != nil {
			return "", fmt.Errorf("parse txid: %w", err)
		}
		op := wire.OutPoint{Hash: h, Index: u.Vout}
		tx.AddTxIn(wire.NewTxIn(&op, nil, nil))
	}
	tx.AddTxOut(wire.NewTxOut(amountOut, dstPkScript))

	// Prepare prevout fetcher for sighash (all inputs spend the same P2TR script).
	prevs := make(map[wire.OutPoint]*wire.TxOut)
	for _, u := range utxos {
		h, _ := chainhashFromString(u.TxID)
		prevs[wire.OutPoint{Hash: h, Index: u.Vout}] = wire.NewTxOut(u.Value, srcPkScript)
	}
	fetcher := txscript.NewMultiPrevOutFetcher(prevs)
	sigHashes := txscript.NewTxSigHashes(tx, fetcher)

	// Witness per input: [ <sig>, <preimage>, <script>, <control> ].
	pre := preimage[:] // []byte
	for i := range tx.TxIn {
		// Produce a BIP-342 (tapscript/script-path) signature with SIGHASH_DEFAULT.
		// NOTE: This uses the internal key held by the app, matching <xonly> in the script.
		sig, err := txscript.RawTxInTapscriptSignature(
			tx, sigHashes, i, utxos[i].Value, srcPkScript, leaf, txscript.SigHashDefault, privKey,
		)
		if err != nil {
			return "", fmt.Errorf("tapscript signature (input %d): %w", i, err)
		}
		tx.TxIn[i].Witness = wire.TxWitness{sig, pre, script, ctrlBytes}
	}

	// Serialize and broadcast
	var buf bytes.Buffer
	if err := tx.Serialize(&buf); err != nil {
		return "", fmt.Errorf("serialize tx: %w", err)
	}
	rawHex := hex.EncodeToString(buf.Bytes())
	postURL := fmt.Sprintf("%s/tx", mempoolBaseURL(isTestnet))
	httpResp, err := http.Post(postURL, "text/plain", bytes.NewBufferString(rawHex))
	if err != nil {
		return "", fmt.Errorf("broadcast: %w", err)
	}
	defer httpResp.Body.Close()
	respBody, _ := io.ReadAll(httpResp.Body)
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return "", fmt.Errorf("broadcast http %d: %s", httpResp.StatusCode, string(respBody))
	}
	return string(bytes.TrimSpace(respBody)), nil
}

type mempoolUTXO struct {
	TxID  string `json:"txid"`
	Vout  uint32 `json:"vout"`
	Value int64  `json:"value"`
}

func mempoolBaseURL(isTestnet bool) string {
	if isTestnet {
		return "https://mempool.space/testnet/api"
	}
	return "https://mempool.space/api"
}

// fetchHighPriorityFeeRate fetches the current high-priority (fastest) fee rate (sat/vB)
// from mempool.space. Falls back to an error if the call fails; callers should supply defaults.
func fetchHighPriorityFeeRate(isTestnet bool) (int64, error) {
	type feeResp struct {
		FastestFee  int `json:"fastestFee"`
		HalfHourFee int `json:"halfHourFee"`
		HourFee     int `json:"hourFee"`
		EconomyFee  int `json:"economyFee"`
		MinimumFee  int `json:"minimumFee"`
	}
	url := fmt.Sprintf("%s/v1/fees/recommended", mempoolBaseURL(isTestnet))
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 0, fmt.Errorf("fetch fees: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("fees http %d: %s", resp.StatusCode, string(body))
	}
	var fr feeResp
	if err := json.NewDecoder(resp.Body).Decode(&fr); err != nil {
		return 0, fmt.Errorf("decode fees: %w", err)
	}
	// Ensure a sane minimum of 1 sat/vB
	if fr.FastestFee <= 0 {
		return 0, fmt.Errorf("invalid fastest fee: %d", fr.FastestFee)
	}
	return int64(fr.FastestFee), nil
}

// estimateVBytes provides a rough vByte estimate for a key-spend P2TR tx.
func estimateVBytes(numInputs, numOutputs int) int64 {
	// Rough constants: overhead~10, taproot key-spend input~58, p2tr/p2wpkh output ~31-43.
	return int64(10 + numInputs*58 + numOutputs*43)
}

// buildAndBroadcastTaprootTx constructs, signs and broadcasts a P2TR key-spend tx.
// changeAddr may be empty to omit change (not recommended). Returns txid.
func buildAndBroadcastTaprootTx(
	internalPrivHex string,
	senderAddr string,
	destAddr string,
	changeAddr string,
	amountSat int64,
	isTestnet bool,
) (string, error) {
	if amountSat <= 0 {
		return "", fmt.Errorf("amount must be > 0")
	}

	// Parse keys/addresses
	privBytes, err := hex.DecodeString(internalPrivHex)
	if err != nil {
		return "", fmt.Errorf("decode privkey: %w", err)
	}
	privKey, _ := btcec.PrivKeyFromBytes(privBytes)

	params := &chaincfg.MainNetParams
	if isTestnet {
		params = &chaincfg.TestNet3Params
	}
	sender, err := btcutil.DecodeAddress(senderAddr, params)
	if err != nil {
		return "", fmt.Errorf("decode sender address: %w", err)
	}
	recipient, err := btcutil.DecodeAddress(destAddr, params)
	if err != nil {
		return "", fmt.Errorf("decode recipient address: %w", err)
	}
	var change btcutil.Address
	if changeAddr != "" {
		change, err = btcutil.DecodeAddress(changeAddr, params)
		if err != nil {
			return "", fmt.Errorf("decode change address: %w", err)
		}
	}

	senderPkScript, err := txscript.PayToAddrScript(sender)
	if err != nil {
		return "", fmt.Errorf("sender pkscript: %w", err)
	}
	recipientPkScript, err := txscript.PayToAddrScript(recipient)
	if err != nil {
		return "", fmt.Errorf("recipient pkscript: %w", err)
	}
	var changePkScript []byte
	if change != nil {
		changePkScript, err = txscript.PayToAddrScript(change)
		if err != nil {
			return "", fmt.Errorf("change pkscript: %w", err)
		}
	}

	// 1) Fetch UTXOs from mempool.space
	utxoURL := fmt.Sprintf("%s/address/%s/utxo", mempoolBaseURL(isTestnet), senderAddr)
	resp, err := http.Get(utxoURL)
	if err != nil {
		return "", fmt.Errorf("fetch utxos: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("utxo http %d: %s", resp.StatusCode, string(body))
	}
	var utxos []mempoolUTXO
	if err := json.NewDecoder(resp.Body).Decode(&utxos); err != nil {
		return "", fmt.Errorf("decode utxos: %w", err)
	}
	if len(utxos) == 0 {
		return "", fmt.Errorf("no UTXOs for sender")
	}

	// 2) Simple selection: accumulate until enough for amount + fee.
	feeRate, err := fetchHighPriorityFeeRate(isTestnet)
	if err != nil {
		feeRate = 15
		if isTestnet {
			feeRate = 2
		}
	}
	const dust int64 = 546

	var selected []mempoolUTXO
	var totalIn int64
	for _, u := range utxos {
		selected = append(selected, u)
		totalIn += u.Value
		// Estimate with 2 outputs (dest + change)
		vbytes := estimateVBytes(len(selected), 2)
		need := amountSat + feeRate*vbytes
		if totalIn >= need {
			break
		}
	}
	if totalIn == 0 || totalIn < amountSat {
		return "", fmt.Errorf("insufficient funds: %d < %d", totalIn, amountSat)
	}

	// Build outputs with tentative fee estimate and change
	vbytes := estimateVBytes(len(selected), 2)
	fee := feeRate * vbytes
	changeAmt := totalIn - amountSat - fee
	outCount := 2
	if changePkScript == nil || changeAmt < dust {
		outCount = 1
		vbytes = estimateVBytes(len(selected), outCount)
		fee = feeRate * vbytes
		changeAmt = totalIn - amountSat - fee
		if changeAmt < 0 {
			return "", fmt.Errorf("insufficient for fee: %d < %d", totalIn, amountSat+fee)
		}
	}

	// 3) Construct transaction
	tx := wire.NewMsgTx(wire.TxVersion)
	for _, u := range selected {
		hash, err := chainhashFromString(u.TxID)
		if err != nil {
			return "", fmt.Errorf("parse txid: %w", err)
		}
		outPoint := wire.OutPoint{Hash: hash, Index: u.Vout}
		txIn := wire.NewTxIn(&outPoint, nil, nil)
		tx.AddTxIn(txIn)
	}
	// Recipient output
	tx.AddTxOut(wire.NewTxOut(amountSat, recipientPkScript))
	// Change output if any
	if outCount == 2 && changeAmt >= dust && changePkScript != nil {
		tx.AddTxOut(wire.NewTxOut(changeAmt, changePkScript))
	}

	// 4) Sign inputs (Taproot key spend, BIP-86)
	prevs := make(map[wire.OutPoint]*wire.TxOut)
	for _, u := range selected {
		hash, _ := chainhashFromString(u.TxID)
		op := wire.OutPoint{Hash: hash, Index: u.Vout}
		prevs[op] = wire.NewTxOut(u.Value, senderPkScript)
	}
	fetcher := txscript.NewMultiPrevOutFetcher(prevs)
	sigHashes := txscript.NewTxSigHashes(tx, fetcher)

	for i := range tx.TxIn {
		witness, err := txscript.TaprootWitnessSignature(
			tx, sigHashes, i, selected[i].Value, senderPkScript, txscript.SigHashDefault, privKey,
		)
		if err != nil {
			return "", fmt.Errorf("sign input %d: %w", i, err)
		}
		tx.TxIn[i].Witness = witness
	}

	// 5) Serialize and broadcast
	var buf bytes.Buffer
	if err := tx.Serialize(&buf); err != nil {
		return "", fmt.Errorf("serialize tx: %w", err)
	}
	rawHex := hex.EncodeToString(buf.Bytes())

	postURL := fmt.Sprintf("%s/tx", mempoolBaseURL(isTestnet))
	httpResp, err := http.Post(postURL, "text/plain", bytes.NewBufferString(rawHex))
	if err != nil {
		return "", fmt.Errorf("broadcast: %w", err)
	}
	defer httpResp.Body.Close()
	body, _ := io.ReadAll(httpResp.Body)
	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		return "", fmt.Errorf("broadcast http %d: %s", httpResp.StatusCode, string(body))
	}
	txid := string(bytes.TrimSpace(body))
	return txid, nil
}

// chainhashFromString parses a big-endian hex txid to chainhash.Hash
func chainhashFromString(txid string) (chainhash.Hash, error) {
	h, err := chainhash.NewHashFromStr(txid)
	if err != nil {
		return chainhash.Hash{}, err
	}
	return *h, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}
