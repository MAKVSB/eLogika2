# eLogika2 Updater

An automatic updater for eLogika2 application.

## Configuration

Edit `config.json` to configure the updater:

```json
{
  "github": {
    "owner": "VSB-SPELL",
    "repo": "eLogika2",
    "apiKey": ""
  },
  "service": {
    "name": "eLogika2"
  },
  "paths": {
    "rootFolder": "D:/elogika/2025",
    "versionFile": "D:/eLogika/2025/current/version.txt",
    "installPath": "D:/eLogika/2025/versions",
    "currentSymlink": "D:/elogika/2025/current",
    "publicAssets": "D:/elogika/2025/assets_front",
    "assetsBack": "D:/elogika/2025/assets_back"
  }
}
```

## Building

### Standard Build

```bash
GOOS=windows GOARCH=amd64 go build -o updater.exe
```

## Windows Defender Exclusions

Windows Defender may flag unsigned executables. To prevent this, add exclusions on the target Windows Server:

### PowerShell (Run as Administrator)

```powershell
# Add folder exclusion
Add-MpPreference -ExclusionPath "D:\elogika2"

# Add process exclusion
Add-MpPreference -ExclusionProcess "updater.exe"
```

### Command Prompt (Run as Administrator)

```cmd
# Using Windows Defender command-line tool
powershell -Command "Add-MpPreference -ExclusionPath 'D:\elogika2'"
powershell -Command "Add-MpPreference -ExclusionProcess 'updater.exe'"
```

### Windows Security GUI

1. Open Windows Security
2. Go to Virus & threat protection
3. Click "Manage settings" under Virus & threat protection settings
4. Scroll to Exclusions and click "Add or remove exclusions"
5. Add folder: `D:\elogika2`
6. Add process: `updater.exe`

## Usage

Simply run `updater.exe` on the Windows Server. The updater will:

1. Load configuration from `config.json`
2. Check for self-updates and restart if needed
3. Check for application updates and download them if available

## Self-Update Behavior

- If the updater is not found in GitHub releases, it continues with the current version (development mode)
- If a new version is found, it downloads and uses the Windows rename trick for safe self-update
- The old executable is kept as `.old` for backup
