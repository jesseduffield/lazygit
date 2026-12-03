# Installs the latest release of lazygit into %LOCALAPPDATA%\Programs\lazygit,
# for the current user only. The README tells users to run it with
#
#   powershell -c "irm https://raw.githubusercontent.com/jesseduffield/lazygit/HEAD/install.ps1 | iex"
#
# so it must stay at this path, and every change to it reaches users as soon
# as it is merged.
#
# Everything happens inside one script block. If the download of the script
# was cut short, its closing brace is missing, so PowerShell runs none of it.
# The script block also keeps the functions, variables and preferences of the
# script out of the user's session when they pipe it into iex directly.
#
# Never call exit: under iex, it would close the user's PowerShell window.

& {
    Set-StrictMode -Version 3.0
    $ErrorActionPreference = 'Stop'
    # Invoke-WebRequest is very slow in Windows PowerShell while it shows its
    # progress.
    $ProgressPreference = 'SilentlyContinue'

    $repoUrl = 'https://github.com/jesseduffield/lazygit'

    function Install-Lazygit {
        if ([Environment]::OSVersion.Platform -ne 'Win32NT') {
            throw "This script supports Windows only. On macOS, Linux and FreeBSD, run this command instead:`n`n    curl -fsSL https://raw.githubusercontent.com/jesseduffield/lazygit/HEAD/install.sh | sh"
        }

        $principal = [Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()
        if ($principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
            throw "Don't run this script as administrator. It installs lazygit for the current user only, so run it in a terminal that isn't running as administrator. If you do want to install as administrator, download lazygit from $repoUrl/releases and install it manually."
        }

        $arch = Get-Architecture
        $installDir = Join-Path $env:LOCALAPPDATA 'Programs\lazygit'
        $executable = Join-Path $installDir 'lazygit.exe'

        Write-Host 'Installing the latest release of lazygit...'

        # Download into a temporary folder inside the install folder, so that
        # moving lazygit.exe into place is a rename on the same volume.
        New-Item -ItemType Directory -Force -Path $installDir | Out-Null
        $tmpDir = Join-Path $installDir ".lazygit-install.$([IO.Path]::GetRandomFileName())"
        New-Item -ItemType Directory -Path $tmpDir | Out-Null
        try {
            # The archive names contain the version, so take the name and the
            # version from the checksums of the latest release.
            $checksums = Join-Path $tmpDir 'checksums.txt'
            Get-File "$repoUrl/releases/latest/download/checksums.txt" $checksums
            $pattern = '^([0-9a-f]{64})  (lazygit_([^_]+)_windows_' + [regex]::Escape($arch) + '\.zip)$'
            $match = Select-String -LiteralPath $checksums -Pattern $pattern | Select-Object -First 1
            if (-not $match) {
                throw "The latest release has no archive for windows/$arch."
            }
            $expectedChecksum = $match.Matches[0].Groups[1].Value
            $archive = $match.Matches[0].Groups[2].Value
            $version = $match.Matches[0].Groups[3].Value

            $archivePath = Join-Path $tmpDir $archive
            Get-File "$repoUrl/releases/download/v$version/$archive" $archivePath
            # Don't use Get-FileHash. Windows PowerShell can't load it if the
            # module folders of PowerShell 7 are in $env:PSModulePath. This is
            # the case in a Command Prompt or Git Bash that was started from
            # PowerShell 7. BitConverter returns uppercase hex digits with a
            # dash between the bytes, so compare case-insensitively.
            $hash = [Security.Cryptography.SHA256]::Create().ComputeHash([IO.File]::ReadAllBytes($archivePath))
            $actualChecksum = [BitConverter]::ToString($hash) -replace '-'
            if ($actualChecksum -ine $expectedChecksum) {
                throw "The checksum of $archive doesn't match the one in checksums.txt."
            }

            # Expand-Archive would show a progress bar, because it is a
            # function of a script module, and those don't see the
            # $ProgressPreference of our script block.
            Add-Type -AssemblyName System.IO.Compression.FileSystem
            [IO.Compression.ZipFile]::ExtractToDirectory($archivePath, $tmpDir)
            Install-Executable (Join-Path $tmpDir 'lazygit.exe') $executable
        } finally {
            Remove-Item -LiteralPath $tmpDir -Recurse -Force -ErrorAction Ignore
            # If a fresh install failed, don't leave an empty folder behind.
            if (-not (Get-ChildItem -LiteralPath $installDir -Force)) {
                Remove-Item -LiteralPath $installDir
            }
        }

        Write-Host "Installed lazygit $version into $installDir."
        Add-ToPath $installDir
        Write-OtherCopiesWarning $executable
    }

    function Get-Architecture {
        # $env:PROCESSOR_ARCHITECTURE describes the PowerShell process, not
        # Windows. For example, x64 PowerShell on ARM64 Windows says AMD64, and
        # 32-bit PowerShell says x86. The registry has the architecture of
        # Windows itself.
        $key = 'HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager\Environment'
        $machine = (Get-ItemProperty -LiteralPath $key).PROCESSOR_ARCHITECTURE
        switch ($machine) {
            'AMD64' { return 'x86_64' }
            'ARM64' { return 'arm64' }
            'x86' { return '32-bit' }
        }
        throw "There is no lazygit release for the $machine architecture."
    }

    function Get-File([string]$url, [string]$path) {
        try {
            Invoke-WebRequest -Uri $url -OutFile $path -UseBasicParsing
        } catch {
            throw "Couldn't download $url. $($_.Exception.Message)"
        }
    }

    # Windows doesn't let us replace or delete the executable of a running
    # process, but it does let us rename it. So we move it out of the way
    # first, and delete it if it isn't running. Otherwise lazygit deletes it
    # the next time it starts, because its name starts with .lazygit-old- (see
    # cleanUpAfterUpdate in pkg/updates/install.go).
    function Install-Executable([string]$source, [string]$target) {
        if (-not (Test-Path -LiteralPath $target)) {
            Move-Item -LiteralPath $source -Destination $target
            return
        }

        $old = Join-Path (Split-Path $target) ".lazygit-old-$([DateTime]::UtcNow.Ticks)"
        Move-Item -LiteralPath $target -Destination $old
        try {
            Move-Item -LiteralPath $source -Destination $target
        } catch {
            Move-Item -LiteralPath $old -Destination $target
            throw
        }
        Remove-Item -LiteralPath $old -ErrorAction Ignore
    }

    function Add-ToPath([string]$dir) {
        if (Test-PathEntry $env:Path $dir) {
            return
        }

        $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
        try {
            # Read the user's PATH with variables such as %USERPROFILE%
            # unexpanded, so that they stay variables when we write it back.
            $userPath = $key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
            $machinePath = [Environment]::GetEnvironmentVariable('Path', 'Machine')
            if (-not (Test-PathEntry $userPath $dir) -and -not (Test-PathEntry $machinePath $dir)) {
                Write-Host
                Write-Host "$dir is not on your PATH."
                if (-not (Confirm-AddToPath)) {
                    Write-Host 'To add it, search the Start menu for "Edit environment variables for your account", and add it to Path.'
                    Write-Host 'Then open a new terminal.'
                    return
                }

                $kind = 'ExpandString'
                if ($key.GetValueNames() -contains 'Path') {
                    $kind = $key.GetValueKind('Path')
                }
                $key.SetValue('Path', (Join-PathEntry $userPath $dir), $kind)
                Send-EnvironmentChange
                Write-Host 'Added it to your PATH. Open a new terminal to use lazygit.'
            } else {
                Write-Host
                Write-Host "$dir is on your PATH, but not in this terminal. Open a new terminal to use lazygit."
            }
        } finally {
            $key.Dispose()
        }
    }

    # Returns whether the PATH value has an entry for dir. It compares the
    # entries the way Windows does: case-insensitively, with variables
    # expanded, and with or without a trailing backslash.
    function Test-PathEntry([string]$pathValue, [string]$dir) {
        foreach ($entry in $pathValue -split ';') {
            if ([Environment]::ExpandEnvironmentVariables($entry).TrimEnd('\') -ieq $dir.TrimEnd('\')) {
                return $true
            }
        }
        return $false
    }

    function Join-PathEntry([string]$pathValue, [string]$dir) {
        if ($pathValue -and -not $pathValue.EndsWith(';')) {
            $pathValue += ';'
        }
        return $pathValue + $dir
    }

    # Writes the question with Write-Host, because PromptForChoice and
    # Read-Host don't write theirs to stdout if it is redirected. This is the
    # case in Git Bash without a pseudo console, for example.
    function Confirm-AddToPath {
        Write-Host -NoNewline 'Add it to your PATH? [Y/n] '
        try {
            $answer = Read-Host
        } catch {
            # The session is non-interactive.
            $answer = $null
        }
        if ($null -eq $answer) {
            # Nobody answered, so end the line of the question.
            Write-Host
            return $false
        }
        return $answer.Trim() -in '', 'y', 'yes'
    }

    # Tells running programs that the environment has changed. Explorer then
    # gives the new PATH to the terminals that it starts. .NET sends this
    # notification whenever it changes one of the user's variables, so set a
    # variable and delete it again. Deleting takes [NullString]::Value,
    # because PowerShell passes $null to .NET as an empty string.
    function Send-EnvironmentChange {
        [Environment]::SetEnvironmentVariable('LAZYGIT_INSTALL_DUMMY', '1', 'User')
        [Environment]::SetEnvironmentVariable('LAZYGIT_INSTALL_DUMMY', [NullString]::Value, 'User')
    }

    function Write-OtherCopiesWarning([string]$installed) {
        $all = @(Get-Command lazygit -All -CommandType Application -ErrorAction Ignore | ForEach-Object Source)
        $others = @($all | Where-Object { $_ -ine $installed })
        if (-not $others) {
            return
        }

        Write-Host
        Write-Host 'Warning: there are other copies of lazygit on your PATH:'
        Write-Host
        foreach ($other in $others) {
            Write-Host "    $other"
        }
        Write-Host
        Write-Host 'If you installed them with a package manager, uninstall them there.'
        if ($all[0] -ine $installed) {
            Write-Host "Until then, typing lazygit runs $($all[0]), not the copy that was just installed."
        }
    }

    try {
        Install-Lazygit
    } catch {
        Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
    }
}
