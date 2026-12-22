# Installs idle-terminal on Windows:
#   irm https://pages.euiyun.com/idle-terminal/install.ps1 | iex
# $env:IDLE_INSTALL_DIR changes the folder (default: %LOCALAPPDATA%\Programs\idle-terminal).
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue' # the progress bar makes downloads very slow in Windows PowerShell
  $base = if ($env:IDLE_BASE_URL) { $env:IDLE_BASE_URL } else { 'https://github.com/geniuskey/idle-terminal/releases/latest/download' }
  $dir = if ($env:IDLE_INSTALL_DIR) { $env:IDLE_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\idle-terminal' }
  $cpu = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
  $arch = switch ($cpu) { 'AMD64' { 'amd64' } 'ARM64' { 'arm64' } default { throw "idle-terminal: no build for $cpu" } }
  $file = "idle-terminal-windows-$arch.zip"

  $tmp = Join-Path ([IO.Path]::GetTempPath()) ('idle-terminal-' + [Guid]::NewGuid())
  New-Item -ItemType Directory $tmp | Out-Null
  try {
    Write-Host "Downloading $file"
    Invoke-WebRequest "$base/$file" -OutFile "$tmp\$file" -UseBasicParsing
    Invoke-WebRequest "$base/checksums.txt" -OutFile "$tmp\checksums.txt" -UseBasicParsing
    $want = Get-Content "$tmp\checksums.txt" | ForEach-Object { $h, $n = $_ -split '\s+'; if ($n -eq $file) { $h } }
    if (-not $want -or (Get-FileHash "$tmp\$file" -Algorithm SHA256).Hash -ne $want) {
      throw 'idle-terminal: checksum mismatch, nothing was installed'
    }
    Expand-Archive "$tmp\$file" "$tmp\out"
    New-Item -ItemType Directory $dir -Force | Out-Null
    Copy-Item "$tmp\out\idle-terminal.exe" $dir -Force
  } finally {
    Remove-Item $tmp -Recurse -Force
  }

  # Add the folder to the user's PATH. The raw value is read so entries like %USERPROFILE%\bin stay as they are.
  $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
  $path = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
  if (($path -split ';') -notcontains $dir) {
    $key.SetValue('Path', (($path.TrimEnd(';'), $dir | Where-Object { $_ }) -join ';'), 'ExpandString')
    # Setting any variable this way tells running programs that the environment changed.
    [Environment]::SetEnvironmentVariable('IDLE_TERMINAL_TMP', '1', 'User')
    [Environment]::SetEnvironmentVariable('IDLE_TERMINAL_TMP', $null, 'User')
  }
  $key.Close()
  if (($env:Path -split ';') -notcontains $dir) { $env:Path += ";$dir" }

  Write-Host "Installed $dir\idle-terminal.exe"
  Write-Host ''
  Write-Host 'Start it:  idle-terminal'
}
