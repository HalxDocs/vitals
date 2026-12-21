# Installation

Vitals can be installed with Go or from a precompiled release archive. This guide focuses on downloading and installing the precompiled binary. The Go method remains available in the [README](README.md).

## Downloading Vitals

Download archives from the [official GitHub Releases page](https://github.com/Inengs/vitals/releases). Choose an archive that matches both your operating system and CPU architecture. GoReleaser currently builds these combinations:

| Operating system | CPU architecture | Release archive | Format |
|---|---|---|---|
| macOS (Darwin) | Intel (amd64) | `vitals_<version>_darwin_amd64.tar.gz` | `.tar.gz` |
| macOS (Darwin) | Apple Silicon (arm64) | `vitals_<version>_darwin_arm64.tar.gz` | `.tar.gz` |
| Linux | AMD64 / x86-64 | `vitals_<version>_linux_amd64.tar.gz` | `.tar.gz` |
| Linux | ARM64 / AArch64 | `vitals_<version>_linux_arm64.tar.gz` | `.tar.gz` |
| Windows | AMD64 / x86-64 | `vitals_<version>_windows_amd64.zip` | `.zip` |
| Windows | ARM64 | `vitals_<version>_windows_arm64.zip` | `.zip` |

Replace `<version>` with the release version shown on the Releases page. The examples below use `0.1.2`. Archives contain `vitals` on macOS and Linux, and `vitals.exe` on Windows. The release also publishes `checksums.txt` in SHA-256 checksum-file format.

## macOS installation

Check your Mac's processor under **Apple menu → About This Mac**. Intel Macs need the `darwin_amd64` archive; Apple Silicon Macs need `darwin_arm64`.

1. Download the matching `.tar.gz` archive and `checksums.txt` from the same release page into Downloads.
2. Open Terminal and move to Downloads:

   ```bash
   cd ~/Downloads
   ```

3. Verify the archive checksum. Use the matching filename:

   ```bash
   grep 'vitals_0.1.2_darwin_arm64.tar.gz$' checksums.txt | shasum -a 256 -c -
   ```

   For an Intel Mac, replace `darwin_arm64` with `darwin_amd64`. A successful check prints `OK`. Stop if it reports a mismatch.
4. Extract the archive and check the executable type:

   ```bash
   tar -xzf vitals_0.1.2_darwin_arm64.tar.gz
   file vitals
   ```

   For an Intel Mac, use the `darwin_amd64` archive name in the `tar` command.
5. Mark it executable and install it:

   ```bash
   chmod +x vitals
   sudo install -m 0755 vitals /usr/local/bin/vitals
   ```

6. Check that it runs:

   ```bash
   vitals help
   vitals list
   ```

### macOS Gatekeeper and trust warning

macOS Gatekeeper checks downloaded software and may initially block Vitals because the release binary is not signed or notarized by Apple. You may see a message such as `zsh: killed`. That message does not automatically mean the binary is malicious, and it does not prove the binary is safe.

Before removing the quarantine attribute, download Vitals only from the official [GitHub Releases page](https://github.com/Inengs/vitals/releases), verify the archive against that release's `checksums.txt` as shown above, and confirm that you chose the correct macOS architecture. Do not bypass the warning for a download from an unknown or untrusted source.

After installing the verified archive, you can remove the quarantine attribute from the installed executable:

```bash
sudo xattr -d com.apple.quarantine /usr/local/bin/vitals
```

This removes the macOS quarantine attribute from that file. It does not sign or notarize Vitals, and it does not independently verify that the executable is safe. Retry with:

```bash
vitals help
```

Do not disable Gatekeeper globally to install Vitals.

## Linux installation

In a terminal, identify the machine architecture:

```bash
uname -m
```

Use `vitals_<version>_linux_amd64.tar.gz` for `x86_64`, or `vitals_<version>_linux_arm64.tar.gz` for `aarch64` or `arm64`. These are the Linux architectures published by this project.

1. Download the matching archive and `checksums.txt` from the [GitHub Releases page](https://github.com/Inengs/vitals/releases) into Downloads.
2. Open a terminal in Downloads and verify the archive. This example uses ARM64; for AMD64, substitute `amd64` in the archive filename:

   ```bash
   cd ~/Downloads
   grep 'vitals_0.1.2_linux_arm64.tar.gz$' checksums.txt | sha256sum -c -
   ```

3. Extract the file, make it executable, and install it:

   ```bash
   tar -xzf vitals_0.1.2_linux_arm64.tar.gz
   chmod +x vitals
   sudo install -m 0755 vitals /usr/local/bin/vitals
   ```

   Replace `arm64` with `amd64` for an AMD64 machine. `sudo install` places the executable in `/usr/local/bin`, a common location for commands available system-wide.
4. Verify the installation:

   ```bash
   vitals help
   vitals list
   ```

## Windows installation

Windows archives contain `vitals.exe`. To check your architecture, open **Settings → System → About** and read **System type**. Choose the AMD64 archive for an x64-based processor or the ARM64 archive for an ARM-based processor.

1. Download the matching `vitals_0.1.2_windows_amd64.zip` or `vitals_0.1.2_windows_arm64.zip` archive and `checksums.txt` from the [GitHub Releases page](https://github.com/Inengs/vitals/releases).
2. Verify the archive checksum in PowerShell from the folder containing the downloads. For AMD64:

   ```powershell
   $line = Select-String -Path .\checksums.txt -Pattern 'vitals_0.1.2_windows_amd64.zip$'
   $expected = ($line.Line -split '\s+')[0]
   $actual = (Get-FileHash .\vitals_0.1.2_windows_amd64.zip -Algorithm SHA256).Hash.ToLower()
   if ($actual -eq $expected) { 'Checksum OK' } else { throw 'Checksum mismatch; do not install this archive.' }
   ```

   For ARM64, replace `amd64` with `arm64` in both filenames.
3. In File Explorer, right-click the ZIP archive and choose **Extract All**. Open the extracted folder and locate `vitals.exe`.
4. You can run it directly in PowerShell by changing to the extracted folder and typing:

   ```powershell
   .\vitals.exe help
   .\vitals.exe list
   ```

5. To run `vitals` from any directory, move `vitals.exe` into a permanent folder such as `%LOCALAPPDATA%\Programs\Vitals`. Create the folder first if needed. Add that folder to your **user PATH**:

   - Search Windows for **Edit environment variables for your account** and open it.
   - Under **User variables**, select `Path`, then choose **Edit**.
   - Choose **New**, enter the full folder path containing `vitals.exe`, and confirm each dialog.
   - Open a new PowerShell window for the updated PATH to take effect.

   This adds a new PATH entry without replacing existing entries. Verify with `vitals help` and `vitals list`.

## Verify the installation

Run these commands in a terminal or PowerShell window:

```text
vitals help
vitals list
```

`vitals help` shows the available commands and options. `vitals list` shows the supported check types. Run them from outside the extraction folder to confirm Vitals is installed somewhere on your PATH.

## Troubleshooting

### macOS

- **`zsh: killed` or a Gatekeeper warning:** Confirm the download came from the official Releases page, verify its checksum, and check the archive architecture. Only then follow the quarantine instructions above. Do not disable Gatekeeper.
- **Incorrect architecture:** Intel uses `darwin_amd64`; Apple Silicon uses `darwin_arm64`. Download and install the matching archive.
- **Permission denied:** Run `chmod +x vitals` before installing. If needed, repeat the `sudo install` command.
- **`vitals: command not found`:** Confirm `/usr/local/bin` is on PATH. Start a new terminal or invoke `/usr/local/bin/vitals help` to check the installed file directly.

### Linux

- **Permission denied:** Run `chmod +x vitals` and install again with `sudo install`.
- **Incorrect architecture:** `x86_64` maps to `amd64`; `aarch64` or `arm64` maps to `arm64`. Download the matching archive.
- **`vitals: command not found`:** Confirm `/usr/local/bin/vitals` exists and `/usr/local/bin` is on PATH. A new shell may be needed to pick up PATH changes.
- **Installation directory or PATH issue:** If `/usr/local/bin` is not on your PATH, use the full path `/usr/local/bin/vitals` or add that directory to PATH using your distribution's shell configuration guidance.

### Windows

- **`vitals` or `vitals.exe` is not recognized:** Open PowerShell in the extracted folder and run the executable directly using the command shown above. To use `vitals` everywhere, add the permanent folder containing the executable to user PATH and open a new PowerShell window.
- **PATH changes do not work:** Check that the PATH entry is the directory containing `vitals.exe`, not the executable itself, and start a new terminal.
- **Incorrect architecture:** Check **Settings → System → About → System type** and download the corresponding `windows_amd64` or `windows_arm64` archive.
- **Windows security warning:** Verify that the archive came from the official release and that its checksum matches. If Windows still blocks it, follow your organization's security guidance; do not bypass warnings for untrusted files.
