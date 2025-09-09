
# Archean Sanctum

This allows app allows you to put the hash of a file into a Bitcoin ordinal/inscription transaction. A Bitcoin ordinal transaction is a transaction that uses bitcoin's tapscript functionality to embed a hexidecimal string into the bitcoin transaction. In this case the hexidecimal string is a sha256 hash of a file or the sum of a group of sha256 file hashes.  

**Disclaimer: You must keep your original file!**

**Important:** The hash alone does not prove anything unless you still have the original file. If you lose the file, you cannot prove what the hash represents. Always securely back up your original files. This tool does not upload or store your files—only their hashes are recorded on the blockchain.

The purpose of creating this inscription is to provide a permanent, timestamped record of a file's existence and potentially its authorship. For example, if you write code, a song, or make a video and want to prove you made it on or before a certain date, you can use this app to create an ordinal of the file's hash. The hash's existence in a Bitcoin block timestamps it in a theoretically unalterable way. Once a block is accepted by the network and has at least 6 confirmations, it should be permanent and universally witnessed and timestamped by the Bitcoin network. Therefore, you can state with confidence that you created the media in its hashed form at or before the time of the block in which it was accepted.

**Warning:** This tool is for informational and experimental purposes only. It does not guarantee legal proof of authorship or ownership. Use at your own risk.

**Bitcoin Risk Disclaimer:** Bitcoin transactions are irreversible. If you misuse this wallet, send funds to the wrong address, lose access to your machine/profile data directory, or encounter undiscovered bugs, you may permanently lose your bitcoin.

**Use only small amounts.** This application was not audited and is not intended for storing significant value. Treat it like a utility for timestamping content, not a secure custody solution. Always keep backups of:
	- Your original files (the ones you hashed)
	- Any exported keys or recovery material (if/when key export is supported)
	- Your profile data directory if you rely on it across machines

Never fund the same address twice after it has been used (a new one will appear after spending). Always verify the active address in the UI before sending funds.

To start using this wallet, fund the wallet assigned to your profile. After each spend, a new address is generated, so always check the wallet screen for the current address before sending funds.

Creating the ordinal is a two-step process:
	1. Fund the ordinal/inscription account.
	2. Spend from that inscription account, which reveals the tapscript (containing the hash) and records it on the blockchain.
	3. You can fund and use all of these functionalities after you select your profile in this app.

## Features
- Multi-profile support (mainnet/testnet)
- Bitcoin wallet management
- Container and inscription management
- Modern, responsive UI (React + Tailwind)
- Pure Go SQLite backend (no CGO required)
- Cross-platform: Windows, macOS, Linux

## Project Structure

```
├── app.go                # Main Go app logic (Wails entrypoint)
├── ent/                  # ent ORM models, schema, and generated code
├── internal/storage/     # Data directory helpers
├── frontend/             # React app (Vite, Tailwind)
│   ├── src/              # React source code
│   ├── public/           # Static assets
│   └── package.json      # Frontend dependencies
├── wails.json            # Wails project config
├── go.mod, go.sum        # Go dependencies
└── ...
```

---

## Getting Started

### Prerequisites
- Go 1.21+ (https://golang.org/dl/)
- Node.js 18+ and npm (https://nodejs.org/)
- Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)

### Backend (Go/Wails)

1. Install Go dependencies:
	```powershell
	go mod tidy
	```
2. Run the app in development mode:
	```powershell
	wails dev
	```
	This will also build and launch the frontend in hot-reload mode.

### Frontend (React/Vite)

1. Install dependencies:
	```powershell
	cd frontend
	npm install
	```
2. (Optional) Run frontend only:
	```powershell
	npm run dev
	```

## Building for Production

1. Build the app:
	```powershell
	wails build
	```
2. The output binary will be in `build/bin/` (platform-specific).

## Troubleshooting
- If you see SQLite driver errors, ensure you are using the correct DSN and have no old CGO-based driver imports.
- For frontend dependency errors, run `npm install` in the `frontend/` directory.

## Release of Liability
THIS SOFTWARE IS PROVIDED "AS IS" WITHOUT ANY WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE, TITLE, AND NON-INFRINGEMENT. YOU ASSUME ALL RESPONSIBILITY AND RISK FOR YOUR USE OF THE SOFTWARE.

IN NO EVENT SHALL THE AUTHOR OR COPYRIGHT HOLDER BE LIABLE FOR ANY CLAIM, DAMAGES, LOSS OF FUNDS (INCLUDING BUT NOT LIMITED TO BITCOIN OR OTHER DIGITAL ASSETS), LOSS OF DATA, LOSS OF GOODWILL, BUSINESS INTERRUPTION, OR ANY OTHER LOSS OR DAMAGE, WHETHER IN AN ACTION OF CONTRACT, TORT, OR OTHERWISE, ARISING FROM, OUT OF, OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR INABILITY TO USE THE SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGES.

DO NOT USE THIS SOFTWARE FOR HIGH-VALUE TRANSACTIONS. VERIFY ALL OUTPUTS INDEPENDENTLY.

By using this software you acknowledge and agree to this allocation of risk.

## License (Proprietary)
Copyright (c) 2025 Christian O'Connor. All rights reserved.

This software is proprietary and confidential. No license or rights are granted to use, copy, modify, distribute, sublicense, or create derivative works from this code except by prior written permission of the copyright holder.

Third-party dependencies listed in the "Third-Party Notices" section remain under their own permissive licenses; their inclusion does not grant any rights to this codebase as a whole.

## Credits
- [Wails](https://wails.io/)
- [ent ORM](https://entgo.io/)
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)
- [React](https://react.dev/), [Vite](https://vitejs.dev/), [Tailwind CSS](https://tailwindcss.com/)

### Third-Party Notices
Third-party components are licensed under permissive licenses (MIT, BSD/ISC, Apache 2.0).

| Component / Package (Representative) | License            
|-------------------------------------|--------------------|
| entgo.io/ent                        | Apache-2.0         |
| github.com/wailsapp/wails/v2        | MIT                |
| modernc.org/sqlite                  | BSD-3-Clause       |
| github.com/btcsuite/btcd + modules  | ISC / MIT hybrid   |
| React (react, react-dom)            | MIT                |
| react-router-dom                    | MIT                |
| Vite                                | MIT                |
| Tailwind CSS                        | MIT                |
| lucide-react                        | ISC                |
| postcss                             | MIT                |
| autoprefixer                        | MIT                |
| @vitejs/plugin-react                | MIT                |
