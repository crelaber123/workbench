#Requires -Version 5.1
<#
.SYNOPSIS
  Workbench — Windows 一键安装（用户态；预编译包）
.DESCRIPTION
  安装到 %LOCALAPPDATA%\Workbench，注册登录自启任务计划，可选启动桌面壳。
#>
[CmdletBinding()]
param(
  [string]$MysqlUser = $(if ($env:MYSQL_USER) { $env:MYSQL_USER } else { 'workbench' }),
  [string]$MysqlPassword = $(if ($env:MYSQL_PASSWORD) { $env:MYSQL_PASSWORD } else { '' }),
  [string]$MysqlDatabase = $(if ($env:MYSQL_DATABASE) { $env:MYSQL_DATABASE } else { 'workbench' }),
  [string]$MysqlHost = $(if ($env:MYSQL_HOST) { $env:MYSQL_HOST } else { '127.0.0.1' }),
  [string]$MysqlPort = $(if ($env:MYSQL_PORT) { $env:MYSQL_PORT } else { '3306' }),
  [string]$MysqlRootPassword = $(if ($env:MYSQL_ROOT_PASSWORD) { $env:MYSQL_ROOT_PASSWORD } else { '' }),
  [switch]$SkipDeps,
  [switch]$Uninstall,
  [switch]$Help
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$Script:TotalSteps = 10
$Script:Step = 0
$Script:PackageRoot = $PSScriptRoot
$Script:InstallPrefix = Join-Path $env:LOCALAPPDATA 'Workbench'
$Script:ConfigDir = Join-Path $env:USERPROFILE '.workbench'
$Script:LogDir = Join-Path $Script:InstallPrefix 'logs'
$Script:TaskName = 'WorkbenchServer'
$Script:HealthUrl = 'http://127.0.0.1:7520/health'
$Script:Domain = 'http://127.0.0.1:7520'

function Write-StepBegin([string]$Message) {
  $Script:Step++
  Write-Host ""
  Write-Host ("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━") -ForegroundColor Cyan
  Write-Host ("[步骤 {0}/{1}] {2}" -f $Script:Step, $Script:TotalSteps, $Message) -ForegroundColor Cyan
  Write-Host ("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━") -ForegroundColor Cyan
}

function Write-Ok([string]$Message) { Write-Host ("  ✔ {0}" -f $Message) -ForegroundColor Green }
function Write-Detail([string]$Message) { Write-Host ("  · {0}" -f $Message) -ForegroundColor Gray }
function Write-ProgressLine([string]$Message) { Write-Host ("  → {0}" -f $Message) -ForegroundColor Cyan }
function Write-WarnLine([string]$Message) { Write-Host ("  ⚠ {0}" -f $Message) -ForegroundColor Yellow }
function Die([string]$Message) {
  Write-Host ("  ✘ {0}" -f $Message) -ForegroundColor Red
  exit 1
}

function Show-Help {
  @"
Workbench Windows 一键安装脚本

用法:
  .\install.ps1
  .\install.ps1 -MysqlRootPassword 'secret'
  .\install.ps1 -SkipDeps
  .\install.ps1 -Uninstall

选项:
  -MysqlUser / -MysqlPassword / -MysqlDatabase
  -MysqlHost / -MysqlPort / -MysqlRootPassword
  -SkipDeps     跳过 MySQL / WebView2 依赖安装
  -Uninstall    执行卸载
  -Help         显示帮助
"@ | Write-Host
}

function Get-RandHex([int]$Bytes = 16) {
  $buf = New-Object byte[] $Bytes
  [System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($buf)
  return ([BitConverter]::ToString($buf) -replace '-', '').ToLowerInvariant()
}

function Test-MysqlClient {
  return [bool](Get-Command mysql -ErrorAction SilentlyContinue)
}

function Invoke-MysqlRoot {
  param(
    [string[]]$Arguments = @(),
    [Parameter(ValueFromPipeline = $true)][string]$InputSql = $null
  )
  begin {
    $chunks = New-Object System.Collections.Generic.List[string]
  }
  process {
    if ($null -ne $InputSql -and $InputSql -ne '') { $chunks.Add($InputSql) }
  }
  end {
    $mysqlArgs = @('-h', $MysqlHost, '-P', $MysqlPort, '-u', 'root', '--protocol=tcp')
    if ($MysqlRootPassword) {
      $mysqlArgs += "-p$MysqlRootPassword"
    }
    $mysqlArgs += $Arguments
    if ($chunks.Count -gt 0) {
      ($chunks -join "`n") | & mysql @mysqlArgs
    } else {
      & mysql @mysqlArgs
    }
    if ($LASTEXITCODE -ne 0) {
      throw "mysql 命令失败 (exit $LASTEXITCODE)"
    }
  }
}

function Test-MysqlRootConnect {
  try {
    Invoke-MysqlRoot -Arguments @('-e', 'SELECT 1') | Out-Null
    return $true
  } catch {
    return $false
  }
}

function Install-MysqlViaWinget {
  if (-not (Get-Command winget -ErrorAction SilentlyContinue)) {
    return $false
  }
  Write-ProgressLine "通过 winget 安装 MySQL..."
  & winget install --id Oracle.MySQL -e --accept-package-agreements --accept-source-agreements
  return $LASTEXITCODE -eq 0
}

function Install-MysqlViaChoco {
  if (-not (Get-Command choco -ErrorAction SilentlyContinue)) {
    return $false
  }
  Write-ProgressLine "通过 Chocolatey 安装 MySQL..."
  & choco install mysql -y
  return $LASTEXITCODE -eq 0
}

function Refresh-PathFromMachine {
  $machine = [Environment]::GetEnvironmentVariable('Path', 'Machine')
  $user = [Environment]::GetEnvironmentVariable('Path', 'User')
  $env:Path = "$machine;$user"
}

function Ensure-Mysql {
  Write-StepBegin "安装 / 检测 MySQL"
  if ($SkipDeps) {
    Write-Detail "已指定 -SkipDeps，跳过依赖安装"
  }

  if (-not (Test-MysqlClient)) {
    Refresh-PathFromMachine
  }

  if (Test-MysqlClient -and (Test-MysqlRootConnect)) {
    Write-Ok "MySQL 已可连接"
    return
  }

  if ($SkipDeps) {
    Die "无法连接 MySQL。请安装 MySQL 8 后重试，或提供 -MysqlRootPassword"
  }

  $installed = $false
  if (Install-MysqlViaWinget) { $installed = $true }
  elseif (Install-MysqlViaChoco) { $installed = $true }
  else {
    Die "未能安装 MySQL（需要 winget 或 Chocolatey）。请手动安装 MySQL 8 后使用 -SkipDeps 重试"
  }

  if ($installed) {
    Write-Ok "MySQL 安装命令已执行"
    Refresh-PathFromMachine
  }

  # 常见安装路径补 PATH
  $candidates = @(
    'C:\Program Files\MySQL\MySQL Server 8.4\bin',
    'C:\Program Files\MySQL\MySQL Server 8.0\bin',
    'C:\Program Files\MySQL\MySQL Server 8.3\bin'
  )
  foreach ($p in $candidates) {
    if (Test-Path (Join-Path $p 'mysql.exe')) {
      $env:Path = "$p;$env:Path"
      break
    }
  }

  Write-ProgressLine "等待 MySQL 就绪..."
  $ok = $false
  for ($i = 0; $i -lt 30; $i++) {
    if (Test-MysqlClient -and (Test-MysqlRootConnect)) {
      $ok = $true
      break
    }
    Start-Sleep -Seconds 2
  }
  if (-not $ok) {
    Die "无法以 root 连接 MySQL。可设置 -MysqlRootPassword 或 -SkipDeps 后自行建库"
  }
  Write-Ok "MySQL root 连接成功"
}

function Test-WebView2 {
  $paths = @(
    "${env:ProgramFiles(x86)}\Microsoft\EdgeWebView\Application",
    "$env:ProgramFiles\Microsoft\EdgeWebView\Application",
    'HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}',
    'HKLM:\SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'
  )
  foreach ($p in $paths) {
    if ($p.StartsWith('HKLM:')) {
      if (Test-Path $p) { return $true }
    } elseif (Test-Path $p) {
      return $true
    }
  }
  return $false
}

function Ensure-WebView2Hint {
  if ($SkipDeps) { return }
  Write-ProgressLine "检查 WebView2 Runtime..."
  if (Test-WebView2) {
    Write-Ok "已检测到 WebView2"
  } else {
    Write-WarnLine "未检测到 WebView2 Runtime；桌面壳可能无法启动"
    Write-Detail "安装: winget install Microsoft.EdgeWebView2Runtime"
    if (Get-Command winget -ErrorAction SilentlyContinue) {
      try {
        & winget install --id Microsoft.EdgeWebView2Runtime -e --accept-package-agreements --accept-source-agreements
        if ($LASTEXITCODE -eq 0) { Write-Ok "已安装 WebView2 Runtime" }
      } catch {
        Write-WarnLine "自动安装 WebView2 失败，请手动安装"
      }
    }
  }
}

function Deploy-Files {
  Write-StepBegin "部署程序文件"
  $srcBin = Join-Path $Script:PackageRoot 'bin'
  $serverSrc = Join-Path $srcBin 'workbench-server.exe'
  if (-not (Test-Path $serverSrc)) {
    Die "缺少 $serverSrc（请在发布包目录内运行 install.ps1）"
  }

  New-Item -ItemType Directory -Force -Path $Script:InstallPrefix, $Script:ConfigDir, $Script:LogDir | Out-Null

  # 清空旧内容但保留 logs
  Get-ChildItem -Force $Script:InstallPrefix | Where-Object { $_.Name -ne 'logs' } | Remove-Item -Recurse -Force -ErrorAction SilentlyContinue

  New-Item -ItemType Directory -Force -Path (Join-Path $Script:InstallPrefix 'bin') | Out-Null
  Copy-Item -Force -Recurse (Join-Path $srcBin '*') (Join-Path $Script:InstallPrefix 'bin')

  foreach ($name in @('static', 'sql')) {
    $src = Join-Path $Script:PackageRoot $name
    if (Test-Path $src) {
      Copy-Item -Force -Recurse $src (Join-Path $Script:InstallPrefix $name)
    }
  }

  $cfgTpl = Join-Path $Script:PackageRoot 'config.prod.yaml'
  if (Test-Path $cfgTpl) {
    Copy-Item -Force $cfgTpl (Join-Path $Script:InstallPrefix 'config.prod.yaml')
  }

  $un = Join-Path $Script:PackageRoot 'uninstall.ps1'
  if (Test-Path $un) {
    Copy-Item -Force $un (Join-Path $Script:InstallPrefix 'uninstall.ps1')
  }

  Write-Ok "已部署到 $($Script:InstallPrefix)"
}

function Setup-Database {
  Write-StepBegin "初始化 MySQL 库与迁移"

  $db = $MysqlDatabase.Replace('`', '``')
  $user = $MysqlUser.Replace("'", "''")
  $pass = $MysqlPassword.Replace("'", "''")

  $sql = @"
CREATE DATABASE IF NOT EXISTS ``$db`` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS '$user'@'localhost' IDENTIFIED BY '$pass';
CREATE USER IF NOT EXISTS '$user'@'%' IDENTIFIED BY '$pass';
ALTER USER '$user'@'localhost' IDENTIFIED BY '$pass';
ALTER USER '$user'@'%' IDENTIFIED BY '$pass';
GRANT ALL PRIVILEGES ON ``$db``.* TO '$user'@'localhost';
GRANT ALL PRIVILEGES ON ``$db``.* TO '$user'@'%';
FLUSH PRIVILEGES;
"@
  Write-ProgressLine "创建数据库与用户..."
  Invoke-MysqlRoot -InputSql $sql
  Write-Ok "数据库 $MysqlDatabase 与用户 $MysqlUser 就绪"

  $sqlDir = Join-Path $Script:InstallPrefix 'sql'
  if (-not (Test-Path $sqlDir)) {
    Write-WarnLine "未找到 $sqlDir，跳过迁移"
    return
  }

  Write-ProgressLine "按文件名顺序执行迁移..."
  Get-ChildItem -Path $sqlDir -Filter '*.sql' | Sort-Object Name | ForEach-Object {
    Write-Detail ("执行: {0}" -f $_.Name)
    $body = Get-Content -Raw -LiteralPath $_.FullName
    Invoke-MysqlRoot -Arguments @($MysqlDatabase) -InputSql $body
  }
  Write-Ok "迁移执行完成"
}

function Get-Dsn {
  return ("{0}:{1}@tcp({2}:{3})/{4}?parseTime=true&charset=utf8mb4&loc=Local" -f `
      $MysqlUser, $MysqlPassword, $MysqlHost, $MysqlPort, $MysqlDatabase)
}

function Write-ConfigFiles {
  param([string]$Token, [string]$JwtSecret)
  Write-StepBegin "写入配置文件与密钥"
  $dsn = Get-Dsn
  $cfgPath = Join-Path $Script:ConfigDir 'config.yaml'
  $tpl = Join-Path $Script:InstallPrefix 'config.prod.yaml'
  if (-not (Test-Path $tpl)) {
    Die "缺少 config.prod.yaml"
  }

  $content = Get-Content -Raw $tpl
  $content = $content -replace '(?m)^  host:.*', '  host: 127.0.0.1'
  $content = $content -replace '(?m)^  dsn:.*', ("  dsn: `"{0}`"" -f $dsn)
  $content = $content -replace '(?m)^  token:.*', ("  token: `"{0}`"" -f $Token)
  $content = $content -replace '(?m)^  jwt_secret:.*', ("  jwt_secret: `"{0}`"" -f $JwtSecret)
  $content = $content -replace 'Cmd\+Shift\+W', 'Ctrl+Shift+W'
  $content = $content -replace 'Cmd\+Shift\+S', 'Ctrl+Shift+S'
  Set-Content -Path $cfgPath -Value $content -Encoding UTF8
  Write-Ok "config.yaml 写入完成"

  $envPath = Join-Path $Script:ConfigDir 'workbench.env'
  @"
# Workbench 环境变量 — 请妥善保管
WORKBENCH_CONFIG=$cfgPath
WORKBENCH_DSN=$dsn
WORKBENCH_TOKEN=$Token
WORKBENCH_JWT_SECRET=$JwtSecret
"@ | Set-Content -Path $envPath -Encoding UTF8
  Write-Ok "workbench.env 写入完成"
}

function Register-AutostartTask {
  Write-StepBegin "注册登录自启（任务计划）"
  $serverExe = Join-Path $Script:InstallPrefix 'bin\workbench-server.exe'
  $cfgPath = Join-Path $Script:ConfigDir 'config.yaml'
  $stdout = Join-Path $Script:LogDir 'server.stdout.log'
  $stderr = Join-Path $Script:LogDir 'server.stderr.log'
  $dsn = Get-Dsn

  # 包装脚本：设置环境变量后启动 server
  $wrapper = Join-Path $Script:InstallPrefix 'bin\run-server.cmd'
  $tokenLine = (Get-Content (Join-Path $Script:ConfigDir 'workbench.env') | Where-Object { $_ -match '^WORKBENCH_TOKEN=' })
  $jwtLine = (Get-Content (Join-Path $Script:ConfigDir 'workbench.env') | Where-Object { $_ -match '^WORKBENCH_JWT_SECRET=' })
  $token = ($tokenLine -split '=', 2)[1]
  $jwt = ($jwtLine -split '=', 2)[1]

  @"
@echo off
set WORKBENCH_CONFIG=$cfgPath
set WORKBENCH_DSN=$dsn
set WORKBENCH_TOKEN=$token
set WORKBENCH_JWT_SECRET=$jwt
cd /d "$($Script:InstallPrefix)"
"$serverExe" >>"$stdout" 2>>"$stderr"
"@ | Set-Content -Path $wrapper -Encoding ASCII

  Unregister-ScheduledTask -TaskName $Script:TaskName -Confirm:$false -ErrorAction SilentlyContinue

  $action = New-ScheduledTaskAction -Execute $wrapper -WorkingDirectory $Script:InstallPrefix
  $trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
  $settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)
  $principal = New-ScheduledTaskPrincipal -UserId $env:USERNAME -LogonType Interactive -RunLevel Limited

  Register-ScheduledTask -TaskName $Script:TaskName -Action $action -Trigger $trigger -Settings $settings -Principal $principal -Force | Out-Null
  Write-Ok "任务计划已注册: $($Script:TaskName)"
}

function Write-DesktopHelper {
  Write-StepBegin "写入桌面启动脚本"
  $shellExe = Join-Path $Script:InstallPrefix 'bin\workbench-shell.exe'
  $helper = Join-Path $Script:InstallPrefix 'bin\start-desktop.cmd'
  if (-not (Test-Path $shellExe)) {
    Write-WarnLine "未找到 workbench-shell.exe，跳过桌面启动脚本"
    return
  }
  $serverExe = Join-Path $Script:InstallPrefix 'bin\workbench-server.exe'
  @"
@echo off
set WORKBENCH_URL=http://127.0.0.1:7520
set WORKBENCH_SERVER_BIN=$serverExe
if exist "%USERPROFILE%\.workbench\workbench.env" (
  for /f "usebackq tokens=1,* delims==" %%A in ("%USERPROFILE%\.workbench\workbench.env") do (
    if not "%%A"=="" if not "%%A"=="#" set "%%A=%%B"
  )
)
start "" "$shellExe"
"@ | Set-Content -Path $helper -Encoding ASCII
  Write-Ok "桌面启动脚本: $helper"
}

function Start-WorkbenchServer {
  Write-StepBegin "启动服务"
  # 若已在跑则跳过
  try {
    $r = Invoke-WebRequest -Uri $Script:HealthUrl -UseBasicParsing -TimeoutSec 2
    if ($r.StatusCode -eq 200) {
      Write-Ok "API 已在运行"
      return
    }
  } catch { }

  Start-ScheduledTask -TaskName $Script:TaskName -ErrorAction SilentlyContinue
  # 任务可能因已有实例失败；直接拉起进程兜底
  $proc = Get-Process -Name 'workbench-server' -ErrorAction SilentlyContinue
  if (-not $proc) {
    $wrapper = Join-Path $Script:InstallPrefix 'bin\run-server.cmd'
    Start-Process -FilePath $wrapper -WorkingDirectory $Script:InstallPrefix -WindowStyle Hidden
  }
  Write-Ok "已请求启动 workbench-server"
}

function Test-InstallHealth {
  Write-StepBegin "健康检查"
  Write-ProgressLine "探测 $($Script:HealthUrl) ..."
  $ok = $false
  for ($i = 0; $i -lt 30; $i++) {
    try {
      $r = Invoke-WebRequest -Uri $Script:HealthUrl -UseBasicParsing -TimeoutSec 2
      if ($r.StatusCode -eq 200) { $ok = $true; break }
    } catch { }
    Start-Sleep -Seconds 2
  }
  if (-not $ok) {
    Write-Host ("  ✘ 健康检查超时") -ForegroundColor Red
    Write-Detail ("排查: Get-Content '{0}' -Tail 50" -f (Join-Path $Script:LogDir 'server.stderr.log'))
    return $false
  }
  Write-Ok "/health: 正常"
  return $true
}

function Save-Credentials([string]$Token) {
  Write-StepBegin "保存安装凭据"
  $cred = Join-Path $Script:ConfigDir 'credentials.txt'
  $shellHint = Join-Path $Script:InstallPrefix 'bin\start-desktop.cmd'
  @"
Workbench 安装凭据摘要
========================
安装时间: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss zzz')

Web 界面:     $($Script:Domain)/
健康检查:     $($Script:Domain)/health
API 前缀:     $($Script:Domain)/api/

X-Workbench-Token: $Token

MySQL:
  host: ${MysqlHost}:${MysqlPort}
  database: $MysqlDatabase
  user: $MysqlUser
  password: $MysqlPassword

配置文件: $(Join-Path $Script:ConfigDir 'config.yaml')
安装目录: $($Script:InstallPrefix)

服务管理:
  Get-ScheduledTask -TaskName $($Script:TaskName)
  Start-ScheduledTask -TaskName $($Script:TaskName)
  $shellHint

卸载:
  $($Script:InstallPrefix)\uninstall.ps1
"@ | Set-Content -Path $cred -Encoding UTF8
  Write-Ok "凭据已保存至 $cred"
}

function Show-Summary([string]$Token) {
  Write-Host ""
  Write-Host "╔══════════════════════════════════════════════════════════════╗" -ForegroundColor Green
  Write-Host "║                  Workbench 安装成功！                         ║" -ForegroundColor Green
  Write-Host "╚══════════════════════════════════════════════════════════════╝" -ForegroundColor Green
  Write-Host ""
  Write-Host ("  Web 界面     {0}/" -f $Script:Domain)
  Write-Host ("  健康检查     {0}/health" -f $Script:Domain)
  Write-Host ("  Token        {0}" -f $Token)
  Write-Host ("  （亦保存在 {0}）" -f (Join-Path $Script:ConfigDir 'credentials.txt')) -ForegroundColor Gray
  Write-Host ""
  Write-Host "  快速测试:"
  Write-Host "    Invoke-WebRequest http://127.0.0.1:7520/health"
  Write-Host ""
  $helper = Join-Path $Script:InstallPrefix 'bin\start-desktop.cmd'
  if (Test-Path $helper) {
    Write-Host "  打开桌面壳:"
    Write-Host ("    {0}" -f $helper)
    Write-Host ""
  }
  Write-Host "安装全部完成，祝使用愉快！" -ForegroundColor Green
  Write-Host ""
}

# --- main ---
if ($Help) { Show-Help; exit 0 }

if ($Uninstall) {
  $u = Join-Path $PSScriptRoot 'uninstall.ps1'
  if (-not (Test-Path $u)) { $u = Join-Path $Script:InstallPrefix 'uninstall.ps1' }
  if (-not (Test-Path $u)) { Die "未找到 uninstall.ps1" }
  & $u
  exit $LASTEXITCODE
}

Write-Host ""
Write-Host "╔══════════════════════════════════════════════════╗" -ForegroundColor Magenta
Write-Host "║         Workbench 一键安装程序 (Windows)         ║" -ForegroundColor Magenta
Write-Host "╚══════════════════════════════════════════════════╝" -ForegroundColor Magenta
Write-Detail "安装目录: $($Script:InstallPrefix)"
Write-Detail "配置目录: $($Script:ConfigDir)"
Write-Detail "日志目录: $($Script:LogDir)"
Write-Detail ("MySQL: {0}@{1}:{2}/{3}" -f $MysqlUser, $MysqlHost, $MysqlPort, $MysqlDatabase)
Write-Host ""

Write-StepBegin "环境预检"
if ($env:PROCESSOR_ARCHITECTURE -notin @('AMD64', 'x86')) {
  Write-WarnLine "当前架构为 $($env:PROCESSOR_ARCHITECTURE)；发布包面向 amd64"
}
Write-Ok "PowerShell $($PSVersionTable.PSVersion)"
Write-Ok "用户态安装，当前用户: $env:USERNAME"
if ([string]::IsNullOrEmpty($MysqlPassword)) {
  $MysqlPassword = Get-RandHex 12
  Write-Detail "已生成 MySQL 业务用户密码"
}

Ensure-Mysql
Ensure-WebView2Hint
Deploy-Files
Setup-Database

Write-ProgressLine "生成安全凭据..."
$token = "wb-$(Get-RandHex 16)"
$jwtSecret = Get-RandHex 32
Write-Ok "凭据生成完成"

Write-ConfigFiles -Token $token -JwtSecret $jwtSecret
Register-AutostartTask
Write-DesktopHelper
Start-WorkbenchServer

if (Test-InstallHealth) {
  Save-Credentials -Token $token
  Show-Summary -Token $token
  $helper = Join-Path $Script:InstallPrefix 'bin\start-desktop.cmd'
  if (Test-Path $helper) {
    Write-ProgressLine "启动桌面壳..."
    Start-Process -FilePath $helper
  }
} else {
  Die "安装验证失败，请查看日志后重试"
}
